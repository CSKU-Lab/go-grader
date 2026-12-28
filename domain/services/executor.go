package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/CSKU-Lab/go-grader/domain/constants/execution"
	"github.com/CSKU-Lab/go-grader/domain/models"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// gradeGroupConcurrency bounds how many test-case groups grade in parallel.
// Without a cap, grade fanned out unbounded goroutines (groups x test cases),
// each pinning file/output buffers in the heap -> OOMKill. Test-case fan-out
// within a group is separately bounded to the grade sandbox pool size.
const gradeGroupConcurrency = 4

// maxTestCaseOutputBytes bounds how much program output is RETAINED per test
// case in the grade result. The per-exec capture cap (limitedBuffer, 16 MiB)
// stops a single run from OOMing, but a grade aggregates one TestCaseResult per
// test case across every group and then JSON-marshals + publishes the whole
// GradeResult. A runaway printing submission with many test cases would hold
// N x 16 MiB at once -> OOMKill. Grading only needs the compare verdict, so the
// retained output is truncated to a small display size.
const maxTestCaseOutputBytes = 10000

// truncateOutput caps s to maxTestCaseOutputBytes, appending a marker when cut.
func truncateOutput(s string) string {
	if len(s) <= maxTestCaseOutputBytes {
		return s
	}
	return s[:maxTestCaseOutputBytes] + "\n...[output truncated]"
}

type executorService struct {
	isolateService *IsolateService
	runnerService  *RunnerService
	compareService *CompareService
	logger         *zap.SugaredLogger
}

type ExecutorService interface {
	NewExecutor() ExecutorBuilder
}

func NewExecutorService(logger *zap.SugaredLogger, isolateService *IsolateService, runnerService *RunnerService, compareService *CompareService) ExecutorService {
	return &executorService{
		isolateService: isolateService,
		runnerService:  runnerService,
		compareService: compareService,
		logger:         logger,
	}
}

type ExecutorBuilder interface {
	RunnerID(ID string) ExecutorBuilder
	Files(files []models.File) ExecutorBuilder
	Input(input string) ExecutorBuilder
	Limits(limits *models.Limit) ExecutorBuilder
	TestCaseGroups(testCases []models.TestCaseGroup) ExecutorBuilder
	CompareID(ID string) ExecutorBuilder
	Build() (*executor, error)
}

type executor struct {
	logger         *zap.SugaredLogger
	compare        *models.LocalCompare
	runner         *models.LocalRunner
	isolateService *IsolateService

	limits         *models.Limit
	files          []models.File
	testCaseGroups []models.TestCaseGroup
	input          string
}

type executorBuilder struct {
	runnerID       string
	compareID      string
	files          []models.File
	input          string
	limits         *models.Limit
	testcaseGroups []models.TestCaseGroup

	runnerService  *RunnerService
	compareService *CompareService
	logger         *zap.SugaredLogger
	isolateService *IsolateService
}

func (r *executorService) NewExecutor() ExecutorBuilder {
	return &executorBuilder{
		runnerService:  r.runnerService,
		compareService: r.compareService,
		logger:         r.logger,
		isolateService: r.isolateService,
	}
}

func (r *executorBuilder) RunnerID(ID string) ExecutorBuilder {
	r.runnerID = ID
	return r
}

func (r *executorBuilder) Files(files []models.File) ExecutorBuilder {
	r.files = files
	return r
}

func (r *executorBuilder) Input(input string) ExecutorBuilder {
	r.input = input
	return r
}

func (r *executorBuilder) CompareID(compareID string) ExecutorBuilder {
	r.compareID = compareID
	return r
}

func (r *executorBuilder) Limits(limits *models.Limit) ExecutorBuilder {
	r.limits = limits
	return r
}

func (r *executorBuilder) TestCaseGroups(testCaseGroups []models.TestCaseGroup) ExecutorBuilder {
	r.testcaseGroups = testCaseGroups
	return r
}

func (r *executorBuilder) Build() (*executor, error) {
	if r.files == nil {
		return nil, errors.New("files are required")
	}

	exec := &executor{
		logger:         r.logger,
		limits:         r.limits,
		files:          r.files,
		testCaseGroups: r.testcaseGroups,
		input:          r.input,
		isolateService: r.isolateService,
	}

	runner, err := r.runnerService.GetByID(r.runnerID)
	if err != nil {
		return nil, errors.New("runner not found")
	}

	exec.runner = runner

	if r.compareID != "" {
		compare, err := r.compareService.GetByID(r.compareID)
		if err != nil {
			return nil, errors.New("compare not found")
		}
		exec.compare = compare
	}

	return exec, nil
}

// oomOwnLimitRatio: a box OOM-killed with a peak at or above this fraction of
// the task's memory limit hit its own --cg-mem. A kill well below it came from
// the shared cap on all boxes (cg-setup.sh's ISOLATE_CG_MEMORY_MAX) because
// neighbouring boxes used the memory, which is not the program's fault.
const oomOwnLimitRatio = 0.9

// oomStatus classifies an OOM kill in control-group mode.
func oomStatus(metadata *models.Metadata, limits *models.Limit) execution.Status {
	if limits == nil || limits.Memory <= 0 || float64(metadata.Memory) >= oomOwnLimitRatio*float64(limits.Memory) {
		return execution.MEMORY_LIMIT_EXCEEDED
	}
	return execution.GRADER_ERROR
}

// statusFromMetadata translates isolate's machine-readable failure status into
// the status exposed by the grader API. This keeps timeout, memory, runtime,
// and signal failures visible to playground clients instead of collapsing them
// into the generic RUN_FAILED status.
func statusFromMetadata(metadata *models.Metadata, limits *models.Limit) execution.Status {
	if metadata == nil {
		return execution.RUN_FAILED
	}

	// In control-group mode a program over --cg-mem is OOM-killed (status SG);
	// report that as a memory verdict, not a signal error.
	if metadata.OOMKilled {
		return oomStatus(metadata, limits)
	}

	var status execution.Status
	switch metadata.FailedStatus {
	case "TO":
		status = execution.TIME_LIMIT_EXCEEDED
	case "RE":
		status = execution.RUNTIME_ERROR
	case "SG":
		status = execution.SIGNAL_ERROR
	case "XX":
		status = execution.GRADER_ERROR
	default:
		message := strings.ToLower(metadata.FailedMessage)
		switch {
		case strings.Contains(message, "time limit") || strings.Contains(message, "timed out"):
			status = execution.TIME_LIMIT_EXCEEDED
		case strings.Contains(message, "memory"):
			status = execution.MEMORY_LIMIT_EXCEEDED
		case strings.Contains(message, "signal"):
			status = execution.SIGNAL_ERROR
		case strings.Contains(message, "runtime"):
			status = execution.RUNTIME_ERROR
		default:
			status = execution.RUN_FAILED
		}
	}

	if limits != nil && limits.Memory != 0 && metadata.Memory > limits.Memory {
		status = execution.MEMORY_LIMIT_EXCEEDED
	}

	return status
}

func (r *executor) Run(ctx context.Context) (*models.RunResult, error) {
	instance := r.isolateService.NewRunInstance()
	instance.Init(ctx)
	defer func() {
		instance.Cleanup()
	}()

	for _, file := range r.files {
		err := instance.CreateFile(file.Name, file.Content, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", file.Name, err)
		}
	}

	if r.runner.NeedCompile {
		output, err := instance.CompileUsing(ctx, r.runner.Path)
		if err != nil {
			return &models.RunResult{
				Status: execution.COMPILE_FAILED,
				Output: output,
			}, nil
		}
	}

	output, err := instance.RunFromDir(ctx, r.runner.Path, r.input, r.limits)
	if err != nil {
		r.logger.Infow("Run error", "error", err.Error(), "output", output)
		metadata, metadataErr := instance.GetMetadata()
		if metadataErr == nil && (metadata.FailedStatus != "" || metadata.FailedMessage != "" || metadata.OOMKilled) {
			return &models.RunResult{
				Status:   statusFromMetadata(metadata, r.limits),
				Output:   output,
				WallTime: metadataValue(metadata, func(m *models.Metadata) float32 { return m.WallTime }),
				Memory:   metadataValue(metadata, func(m *models.Metadata) int32 { return m.Memory }),
			}, nil
		}
		if metadataErr != nil {
			r.logger.Warnw("Cannot read metadata after run error", "error", metadataErr)
		}

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &models.RunResult{
				Status: execution.RUN_FAILED,
				Output: output,
			}, nil
		}
		return nil, err
	}

	metadata, err := instance.GetMetadata()
	if err != nil {
		return nil, err
	}

	runResult := &models.RunResult{
		WallTime: metadata.WallTime,
		Memory:   metadata.Memory,
		// NOT truncated: generate-test-cases uses this output as the expected
		// answer, so it must stay whole. Bounded by the 16 MiB capture cap.
		Output: output,
		Status: execution.RUN_PASSED,
	}
	// A child process (e.g. one forked by run_script.sh) can be OOM-killed while
	// the script itself still exits 0.
	if metadata.OOMKilled {
		runResult.Status = oomStatus(metadata, r.limits)
	}

	return runResult, nil
}

func metadataValue[T any](metadata *models.Metadata, value func(*models.Metadata) T) T {
	var zero T
	if metadata == nil {
		return zero
	}
	return value(metadata)
}

func (r *executor) Grade(ctx context.Context) (*models.GradeResult, error) {
	if r.compare == nil {
		return &models.GradeResult{
			Status: execution.GRADER_ERROR,
		}, nil
	}

	var totalScore int32
	var totalWallTime float32
	var totalMemory int32
	var totalTestCases int32
	status := execution.RUN_PASSED

	testCaseGroupResults := make([]models.TestCaseGroupResult, 0, len(r.testCaseGroups))
	var mu sync.Mutex
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(gradeGroupConcurrency)
	for _, tcg := range r.testCaseGroups {
		eg.Go(func() error {
			tcgRunner := &testcaseGroupRunner{
				logger:         r.logger,
				id:             tcg.ID,
				tcs:            tcg.TestCases,
				score:          tcg.Score,
				files:          r.files,
				limits:         r.limits,
				runner:         r.runner,
				compare:        r.compare,
				isolateService: r.isolateService,
			}

			result, metadata, err := tcgRunner.Result(ctx)
			if err != nil {
				return err
			}

			mu.Lock()
			defer mu.Unlock()

			if metadata.SomeTestCaseFailed && status != execution.RUN_FAILED {
				status = execution.RUN_FAILED
			}

			testCaseGroupResults = append(testCaseGroupResults, *result)
			totalScore += result.Score
			totalWallTime += metadata.WallTime
			totalMemory += metadata.Memory
			totalTestCases += int32(len(result.Results))
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	var avgWallTime float32
	var avgMemory int32
	if totalTestCases > 0 {
		avgWallTime = totalWallTime / float32(totalTestCases)
		avgMemory = totalMemory / totalTestCases
	}

	return &models.GradeResult{
		Status:               status,
		TestCaseGroupResults: testCaseGroupResults,
		AvgWallTime:          avgWallTime,
		AvgMemory:            avgMemory,
		Score:                totalScore,
	}, nil
}

type runMetadata struct {
	WallTime           float32
	Memory             int32
	SomeTestCaseFailed bool
}

type testcaseGroupRunner struct {
	logger         *zap.SugaredLogger
	id             string
	score          int32
	tcs            []models.TestCase
	files          []models.File
	limits         *models.Limit
	runner         *models.LocalRunner
	compare        *models.LocalCompare
	isolateService *IsolateService
}

func (t *testcaseGroupRunner) Result(ctx context.Context) (*models.TestCaseGroupResult, *runMetadata, error) {
	var testcaseResults []models.TestCaseResult
	isSomeTestCaseFailed := false
	var totalWallTime float32
	var totalMemory int32

	var mu sync.Mutex
	eg, ctx := errgroup.WithContext(ctx)
	// Bound test-case fan-out to the grade sandbox pool; extra goroutines would
	// only block on <-gradeBoxIds while holding test-case buffers in memory.
	eg.SetLimit(t.isolateService.GradePoolSize())
	for _, tc := range t.tcs {
		eg.Go(func() error {
			result, err := t.GetTestCaseResult(ctx, &tc)
			if err != nil {
				return err
			}

			mu.Lock()
			defer mu.Unlock()

			if !isSomeTestCaseFailed && result.Status != execution.RUN_PASSED {
				isSomeTestCaseFailed = true
			}

			testcaseResults = append(testcaseResults, *result)

			totalWallTime += result.WallTime
			totalMemory += result.Memory
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, nil, err
	}

	score := t.score
	if isSomeTestCaseFailed {
		score = 0
	}

	return &models.TestCaseGroupResult{
			ID:      t.id,
			Score:   score,
			Results: testcaseResults,
		}, &runMetadata{
			WallTime:           totalWallTime,
			Memory:             totalMemory,
			SomeTestCaseFailed: isSomeTestCaseFailed,
		}, nil
}

func (t *testcaseGroupRunner) GetTestCaseResult(ctx context.Context, tc *models.TestCase) (*models.TestCaseResult, error) {
	output, metadata, err := t.RunTestCase(ctx, tc)
	if err != nil {
		return nil, err
	}

	status := metadata.status
	message := output
	if status == execution.RUN_PASSED {
		compareResult, err := t.CompareOutput(ctx, output, tc.Output)
		if err != nil {
			return nil, err
		}
		t.logger.Infow("Compare result", "test_case_id", tc.ID, "compare_result", compareResult)

		if compareResult != "" {
			status = execution.RUN_FAILED
		}

		message = compareResult
	}

	return newTestCaseResult(tc, status, output, message, metadata), nil
}

// newTestCaseResult builds the result retained for a test case. Both output and
// message are truncated: message holds the full program output when the test case
// did not pass, so keeping it whole would hold up to 16 MiB per test case.
func newTestCaseResult(tc *models.TestCase, status execution.Status, output, message string, metadata *testcaseMetadata) *models.TestCaseResult {
	return &models.TestCaseResult{
		ID:       tc.ID,
		Status:   status,
		Input:    tc.Input,
		Output:   truncateOutput(output),
		Message:  truncateOutput(message),
		WallTime: metadata.walltime,
		Memory:   metadata.memory,
	}
}

type testcaseMetadata struct {
	status   execution.Status
	walltime float32
	memory   int32
}

func (t *testcaseGroupRunner) RunTestCase(ctx context.Context, tc *models.TestCase) (output string, tcMet *testcaseMetadata, err error) {
	instance := t.isolateService.NewGradeInstance()
	instance.Init(ctx)
	defer func() {
		instance.Cleanup()
	}()

	for _, file := range t.files {
		err := instance.CreateFile(file.Name, file.Content, 0644)
		if err != nil {
			return "create file error", &testcaseMetadata{
				status: execution.GRADER_ERROR,
			}, nil
		}
	}

	if t.runner.NeedCompile {
		output, err := instance.CompileUsing(ctx, t.runner.Path)
		if err != nil {
			return output, &testcaseMetadata{
				status: execution.COMPILE_FAILED,
			}, nil
		}
	}

	output, err = instance.RunFromDir(ctx, t.runner.Path, tc.Input, t.limits)
	if err != nil {
		return output,
			&testcaseMetadata{
				status: execution.GRADER_ERROR,
			},
			nil
	}

	metadata, err := instance.GetMetadata()
	if err != nil {
		return "", &testcaseMetadata{
			status: execution.GRADER_ERROR,
		}, err
	}

	status := execution.RUN_PASSED
	if metadata.FailedStatus != "" || metadata.OOMKilled {
		status = statusFromMetadata(metadata, t.limits)
	}

	return output, &testcaseMetadata{
		status:   status,
		walltime: metadata.WallTime,
		memory:   metadata.Memory,
	}, nil
}

func (t *testcaseGroupRunner) CompareOutput(ctx context.Context, output, expected string) (compareResult string, err error) {
	instance := t.isolateService.NewGradeInstance()
	instance.Init(ctx)
	defer func() {
		instance.Cleanup()
	}()

	err = instance.CreateFile("output", output, 0644)
	if err != nil {
		return "", err
	}

	err = instance.CreateFile("sol_output", expected, 0644)
	if err != nil {
		return "", err
	}

	runScriptContent, err := os.ReadFile(t.compare.Path + "/run_script.sh")
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Sprintf("grader error: run_script.sh not found for compare %q — re-save the compare script to rebuild", t.compare.Path), nil
		}
		return "", err
	}

	preamble := fmt.Sprintf(
		"#!/bin/bash\n"+
			"export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\n"+
			"export RUN_NAME=%s/%s\n"+
			"export OUTPUT=/box/output\n"+
			"export SOL_OUTPUT=/box/sol_output\n",
		t.compare.Path, t.compare.RunName,
	)
	err = instance.CreateFile("run_script.sh", preamble+string(runScriptContent), 0700)
	if err != nil {
		return "", err
	}

	output, err = instance.RunWithDir(ctx, t.compare.Path, nil)
	if err != nil {
		return "", err
	}

	return instance.GetCompareResult()
}
