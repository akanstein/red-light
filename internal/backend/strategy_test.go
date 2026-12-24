package backend

import "testing"

func TestParseStrategy(t *testing.T) {
	tests := []struct {
		in   string
		want Strategy
	}{
		{"roundrobin", RoundRobin},
		{"round-robin", RoundRobin},
		{"RoundRobin", RoundRobin},
		{"  Round-Robin  ", RoundRobin},
		{"leastconnection", LeastConnection},
		{"least-connection", LeastConnection},
		{"Least-Connection", LeastConnection},
	}

	for _, tt := range tests {
		got, err := ParseStrategy(tt.in)
		if err != nil {
			t.Errorf("ParseStrategy(%q): error = %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseStrategy(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseStrategyUnknown(t *testing.T) {
	if _, err := ParseStrategy("weighted"); err == nil {
		t.Error("ParseStrategy(weighted): error = nil, want error")
	}
	if _, err := ParseStrategy(""); err == nil {
		t.Error("ParseStrategy(empty): error = nil, want error")
	}
}
