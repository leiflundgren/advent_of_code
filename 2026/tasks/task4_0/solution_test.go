package task4_0

import (
	"testing"

	"aoc2026/internal/stream"
)

// sample is the small input from the puzzle description.
const sample = ``

func TestSolveSample(t *testing.T) {
	t.Skip("task 4.0 not implemented yet")

	got, err := Solve(stream.FromString(sample))
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if want := ""; got != want {
		t.Errorf("Solve(sample) = %q, want %q", got, want)
	}
}
