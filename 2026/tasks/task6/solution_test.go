package task6

import (
	"testing"

	"aoc2026/internal/stream"
)

// sample is the small input from the puzzle description.
const sample = ``

func TestSolveFirstSample(t *testing.T) {
	t.Skip("task 6 part 1 not implemented yet")

	got, err := SolveFirst(stream.FromString(sample))
	if err != nil {
		t.Fatalf("SolveFirst: %v", err)
	}
	if want := ""; got != want {
		t.Errorf("SolveFirst(sample) = %q, want %q", got, want)
	}
}

func TestSolveSecondSample(t *testing.T) {
	t.Skip("task 6 part 2 not implemented yet")

	got, err := SolveSecond(stream.FromString(sample))
	if err != nil {
		t.Fatalf("SolveSecond: %v", err)
	}
	if want := ""; got != want {
		t.Errorf("SolveSecond(sample) = %q, want %q", got, want)
	}
}
