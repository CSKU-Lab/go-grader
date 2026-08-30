package services

import (
	"testing"

	"github.com/CSKU-Lab/go-grader/domain/constants/execution"
	"github.com/CSKU-Lab/go-grader/domain/models"
)

func TestStatusFromMetadata(t *testing.T) {
	tests := []struct {
		name   string
		status string
		memory int32
		want   execution.Status
	}{
		{name: "timeout", status: "TO", want: execution.TIME_LIMIT_EXCEEDED},
		{name: "memory limit", status: "RE", memory: 128, want: execution.MEMORY_LIMIT_EXCEEDED},
		{name: "runtime", status: "RE", want: execution.RUNTIME_ERROR},
		{name: "signal", status: "SG", want: execution.SIGNAL_ERROR},
		{name: "sandbox error", status: "XX", want: execution.GRADER_ERROR},
		{name: "message timeout", status: "", want: execution.TIME_LIMIT_EXCEEDED},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata := &models.Metadata{
				FailedStatus:  tt.status,
				FailedMessage: "Time limit exceeded",
				Memory:        tt.memory,
			}
			limits := &models.Limit{Memory: 64}
			if got := statusFromMetadata(metadata, limits); got != tt.want {
				t.Fatalf("statusFromMetadata() = %q, want %q", got, tt.want)
			}
		})
	}
}
