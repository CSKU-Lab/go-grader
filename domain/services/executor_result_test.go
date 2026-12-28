package services

import (
	"strings"
	"testing"

	"github.com/CSKU-Lab/go-grader/domain/constants/execution"
	"github.com/CSKU-Lab/go-grader/domain/models"
)

// A runaway printing program fails with its whole captured output as the
// message. Retaining that for every test case OOM-killed the worker.
func TestNewTestCaseResultBoundsRetainedOutput(t *testing.T) {
	huge := strings.Repeat("0\n", maxIsolateOutputBytes/2)
	limit := len(truncateOutput(huge))

	result := newTestCaseResult(&models.TestCase{ID: "tc-1"}, execution.TIME_LIMIT_EXCEEDED, huge, huge, &testcaseMetadata{})

	if len(result.Output) > limit {
		t.Errorf("Output retains %d bytes, want at most %d", len(result.Output), limit)
	}
	if len(result.Message) > limit {
		t.Errorf("Message retains %d bytes, want at most %d", len(result.Message), limit)
	}
}

func TestNewTestCaseResultKeepsShortMessage(t *testing.T) {
	result := newTestCaseResult(&models.TestCase{ID: "tc-1"}, execution.RUN_FAILED, "41\n", "expected 42", &testcaseMetadata{})

	if result.Output != "41\n" || result.Message != "expected 42" {
		t.Errorf("got output %q, message %q; want them unchanged", result.Output, result.Message)
	}
}
