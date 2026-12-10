package integration

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/CSKU-Lab/go-grader/domain/constants/execution"
	"github.com/CSKU-Lab/go-grader/domain/models"
)

// goAlloc touches %d MiB so the box's memory use reflects it.
const goAlloc = `package main

import "fmt"

func main() {
	b := make([]byte, %d<<20)
	for i := range b {
		b[i] = 1
	}
	fmt.Println(len(b) >> 20)
}
`

// cAlloc touches and reads back %d MiB (reading defeats -O2 eliding the buffer).
const cAlloc = `#include <stdio.h>
#include <stdlib.h>
int main(void) {
	size_t n = (size_t)%d << 20;
	volatile char *p = malloc(n);
	if (!p) { puts("OOM"); return 1; }
	for (size_t i = 0; i < n; i += 4096) p[i] = 1;
	long s = 0;
	for (size_t i = 0; i < n; i += 4096) s += p[i];
	printf("%%ld\n", s * 4096 >> 20);
}
`

const javaHello = `public class Main {
	public static void main(String[] a) { System.out.println(42); }
}
`

func requireCgroups(t *testing.T) {
	t.Helper()
	if ok, _ := strconv.ParseBool(os.Getenv("ISOLATE_CGROUP")); !ok {
		t.Skip("control-group mode only (ISOLATE_CGROUP=true after cg-setup.sh)")
	}
}

// runWithDefaultLimits builds and runs one file under the grader's default
// limits (512 MiB memory).
func runWithDefaultLimits(t *testing.T, runnerID, fileName, src string) *models.RunResult {
	t.Helper()
	executorService, cleanup := initTest(t)
	t.Cleanup(cleanup)

	limits := models.Limit{}.WithSafeLimits()
	executor, err := executorService.NewExecutor().
		RunnerID(runnerID).
		Files([]models.File{{Name: fileName, Content: src}}).
		Limits(&limits).
		Build()
	if err != nil {
		t.Fatalf("Build failed: %s", err)
	}
	result, err := executor.Run(context.Background())
	if err != nil {
		t.Fatalf("Cannot run: %s", err)
	}
	return result
}

func expectPass(t *testing.T, result *models.RunResult, wantOutput string, maxMemKB int32) {
	t.Helper()
	if result.Status != execution.RUN_PASSED || strings.TrimSpace(result.Output) != wantOutput {
		t.Fatalf("want RUN_PASSED %q, got %s %q", wantOutput, result.Status, result.Output)
	}
	// Also proves the compile step's peak does not leak into the run's memory.
	if result.Memory > maxMemKB {
		t.Fatalf("memory %d KB, want <= %d KB", result.Memory, maxMemKB)
	}
}

func TestCgroupGoHelloSmallMemory(t *testing.T) {
	requireCgroups(t)
	expectPass(t, runWithDefaultLimits(t, "go_test", "main.go", fmt.Sprintf(goAlloc, 1)), "1", 32*1024)
}

func TestCgroupGoUsesNearFullLimit(t *testing.T) {
	requireCgroups(t)
	expectPass(t, runWithDefaultLimits(t, "go_test", "main.go", fmt.Sprintf(goAlloc, 450)), "450", 512*1024)
}

func TestCgroupGoOverLimitIsMLE(t *testing.T) {
	requireCgroups(t)
	result := runWithDefaultLimits(t, "go_test", "main.go", fmt.Sprintf(goAlloc, 600))
	if result.Status != execution.MEMORY_LIMIT_EXCEEDED {
		t.Fatalf("want MEMORY_LIMIT_EXCEEDED, got %s (memory %d KB)", result.Status, result.Memory)
	}
}

func TestCgroupJavaDefaultFlagsRuns(t *testing.T) {
	requireCgroups(t)
	expectPass(t, runWithDefaultLimits(t, "java_test", "Main.java", javaHello), "42", 128*1024)
}

func TestCgroupCOverLimitIsMLE(t *testing.T) {
	requireCgroups(t)
	result := runWithDefaultLimits(t, "c_98", "main.c", fmt.Sprintf(cAlloc, 600))
	if result.Status != execution.MEMORY_LIMIT_EXCEEDED {
		t.Fatalf("want MEMORY_LIMIT_EXCEEDED, got %s (memory %d KB, output %q)", result.Status, result.Memory, result.Output)
	}
}

func TestCgroupCUnderLimitPasses(t *testing.T) {
	requireCgroups(t)
	expectPass(t, runWithDefaultLimits(t, "c_98", "main.c", fmt.Sprintf(cAlloc, 100)), "100", 512*1024)
}
