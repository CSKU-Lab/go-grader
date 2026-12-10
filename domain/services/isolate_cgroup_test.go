package services

import (
	"slices"
	"testing"

	"github.com/CSKU-Lab/go-grader/domain/constants/execution"
	"github.com/CSKU-Lab/go-grader/domain/models"
)

func TestGetLimitArgsMemoryFlag(t *testing.T) {
	limit := &models.Limit{Memory: 524288, WallTime: 5}

	plain := getLimitArgs(limit, false)
	if !slices.Contains(plain, "--mem=524288") || slices.Contains(plain, "--cg-mem=524288") {
		t.Fatalf("without cgroups want --mem, got %v", plain)
	}

	cg := getLimitArgs(limit, true)
	if !slices.Contains(cg, "--cg-mem=524288") || slices.Contains(cg, "--mem=524288") {
		t.Fatalf("with cgroups want --cg-mem only, got %v", cg)
	}
	if !slices.Contains(cg, "--wall-time=5") {
		t.Fatalf("other limits dropped: %v", cg)
	}
}

func TestIsolateGlobalArgsCgroup(t *testing.T) {
	if args := (&IsolateInstance{boxID: 3}).isolateGlobalArgs(); slices.Contains(args, "--cg") {
		t.Fatalf("unexpected --cg outside cgroup mode: %v", args)
	}
	if args := (&IsolateInstance{boxID: 3, cgroups: true}).isolateGlobalArgs(); !slices.Equal(args, []string{"--box-id=3", "--cg"}) {
		t.Fatalf("want [--box-id=3 --cg], got %v", args)
	}
}

func TestStatusFromMetadataOOMKilled(t *testing.T) {
	limit := &models.Limit{Memory: 524288}
	tests := []struct {
		name   string
		memory int32
		limit  *models.Limit
		want   execution.Status
	}{
		{name: "killed at own limit", memory: 524288, limit: limit, want: execution.MEMORY_LIMIT_EXCEEDED},
		{name: "killed just under own limit", memory: 500000, limit: limit, want: execution.MEMORY_LIMIT_EXCEEDED},
		{name: "killed far below: shared cap, not the program", memory: 120000, limit: limit, want: execution.GRADER_ERROR},
		{name: "no task limit", memory: 120000, limit: nil, want: execution.MEMORY_LIMIT_EXCEEDED},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata := &models.Metadata{FailedStatus: "SG", FailedMessage: "Caught fatal signal 9", OOMKilled: true, Memory: tt.memory}
			if got := statusFromMetadata(metadata, tt.limit); got != tt.want {
				t.Fatalf("statusFromMetadata() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCompileArgs(t *testing.T) {
	args := compileArgs()
	for _, want := range []string{"--env=HOME=/box", "--open-files=1024", "--processes=0"} {
		if !slices.Contains(args, want) {
			t.Fatalf("compileArgs() = %q, missing %q", args, want)
		}
	}
}
