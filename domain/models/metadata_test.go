package models

import "testing"

func TestParseMetadataMemory(t *testing.T) {
	tests := []struct {
		name      string
		meta      string
		wantMem   int32
		wantOOM   bool
		wantState string
	}{
		{
			name:    "no cgroups: max-rss",
			meta:    "time:0.010\ntime-wall:0.020\nmax-rss:5816\nexitcode:0\n",
			wantMem: 5816,
		},
		{
			name:    "cgroups: cg-mem preferred over max-rss",
			meta:    "cg-mem:468036\nmax-rss:467296\ntime:0.300\ntime-wall:0.310\n",
			wantMem: 468036,
		},
		{
			name:      "cgroups: OOM kill",
			meta:      "cg-mem:524288\ncg-oom-killed:1\nmax-rss:524284\nstatus:SG\nmessage:Caught fatal signal 9\n",
			wantMem:   524288,
			wantOOM:   true,
			wantState: "SG",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := ParseMetadata(tt.meta)
			if err != nil {
				t.Fatal(err)
			}
			if m.Memory != tt.wantMem || m.OOMKilled != tt.wantOOM || m.FailedStatus != tt.wantState {
				t.Fatalf("got memory=%d oom=%v status=%q, want %d %v %q", m.Memory, m.OOMKilled, m.FailedStatus, tt.wantMem, tt.wantOOM, tt.wantState)
			}
		})
	}
}

func TestParseMetadataBadCgMem(t *testing.T) {
	if _, err := ParseMetadata("cg-mem:lots\n"); err == nil {
		t.Fatal("expected error for non-numeric cg-mem")
	}
}
