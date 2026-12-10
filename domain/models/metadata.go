package models

import (
	"fmt"
	"strconv"
	"strings"
)

type Metadata struct {
	FailedStatus  string  `json:"failed_status"`
	FailedMessage string  `json:"failed_message"`
	Time          float32 `json:"time"`
	WallTime      float32 `json:"wall_time"`
	// Memory is the peak memory in KB: cg-mem (whole box, control-group mode)
	// when isolate reports it, otherwise max-rss (largest single process).
	Memory int32 `json:"memory"`
	// OOMKilled is set when the kernel OOM-killed a process in the box's
	// control group, i.e. the program hit --cg-mem (control-group mode only).
	OOMKilled bool `json:"oom_killed"`
}

/*
*cg-mem*::

	When control groups are enabled, this is the peak memory usage of the
	whole control group (in kilobytes).

*cg-oom-killed*::

	Present when the program was killed by the out-of-memory killer
	(e.g., because it has exceeded the memory limit of its control group).

*max-rss*::

	Maximum resident set size of the process (in kilobytes).

*message*::

	Status message, not intended for machine processing.
	E.g., "Time limit exceeded."

*status*::

	Two-letter status code:
	* *RE* -- run-time error, i.e., exited with a non-zero exit code
	* *SG* -- program died on a signal
	* *TO* -- timed out
	* *XX* -- internal error of the sandbox

*time*::

	Run time of the program in fractional seconds.

*time-wall*::

	Wall clock time of the program in fractional seconds.
*/
func ParseMetadata(metadataStr string) (*Metadata, error) {
	var metadata Metadata
	var maxRSS, cgMem int32
	var hasCgMem bool
	for line := range strings.SplitSeq(metadataStr, "\n") {
		if strings.HasPrefix(line, "cg-mem:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "cg-mem:"))
			valueInt, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("cannot parse cg-mem: %w", err)
			}
			cgMem, hasCgMem = int32(valueInt), true
		}
		if strings.HasPrefix(line, "cg-oom-killed:") {
			metadata.OOMKilled = true
		}
		if strings.HasPrefix(line, "status:") {
			status := strings.TrimSpace(strings.TrimPrefix(line, "status:"))
			metadata.FailedStatus = status
		}
		if strings.HasPrefix(line, "message:") {
			status := strings.TrimSpace(strings.TrimPrefix(line, "message:"))
			metadata.FailedMessage = status
		}
		if strings.HasPrefix(line, "time:") {
			time := strings.TrimSpace(strings.TrimPrefix(line, "time:"))
			time64, err := strconv.ParseFloat(time, 32)
			if err != nil {
				return nil, fmt.Errorf("cannot parse time: %w", err)
			}
			metadata.Time = float32(time64)
		}
		if strings.HasPrefix(line, "time-wall:") {
			wallTime := strings.TrimSpace(strings.TrimPrefix(line, "time-wall:"))
			wallTime64, err := strconv.ParseFloat(wallTime, 32)
			if err != nil {
				return nil, fmt.Errorf("cannot parse wall time: %w", err)
			}
			metadata.WallTime = float32(wallTime64)

		}
		if strings.HasPrefix(line, "max-rss:") {
			memory := strings.TrimSpace(strings.TrimPrefix(line, "max-rss:"))
			memoryInt, err := strconv.Atoi(memory)
			if err != nil {
				return nil, fmt.Errorf("cannot parse memory: %w", err)
			}
			maxRSS = int32(memoryInt)
		}
	}
	metadata.Memory = maxRSS
	if hasCgMem {
		metadata.Memory = cgMem
	}
	return &metadata, nil
}
