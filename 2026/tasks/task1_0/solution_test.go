package task1_0

import (
	"testing"

	"aoc2026/internal/stream"
)

const sample = `1 2 3
10 -4
x=7, y=0
`

func TestSolveSample(t *testing.T) {
	got, err := Solve(stream.FromString(sample))
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if want := "19"; got != want {
		t.Errorf("Solve(sample) = %q, want %q", got, want)
	}
}
