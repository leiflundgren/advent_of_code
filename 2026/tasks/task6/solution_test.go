package task6

import (
	"testing"

	"aoc2026/internal/grid"
	"aoc2026/internal/stream"
)

// 4--9--2
// |  |  |
// 1--6--5
// |  |  |
// 3--8--7

// 4--1--3
// |  |  |
// 9--6--8
// |  |  |
// 2--5--7

// sample is the small input from the puzzle description.
const sample = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func TestSolveFirstSample(t *testing.T) {
	got, err := SolveFirst(stream.FromString(sample))
	if err != nil {
		t.Fatalf("SolveFirst: %v", err)
	}
	if want := 6; got != want {
		t.Errorf("SolveFirst(sample) = %d, want %d", got, want)
	}
}

func TestSolveSecondSample(t *testing.T) {
	t.Skip("task 6 part 2 not implemented yet")

	got, err := SolveSecond(stream.FromString(sample))
	if err != nil {
		t.Fatalf("SolveSecond: %v", err)
	}
	if got == nil {
		t.Fatal("SolveSecond returned no point")
	}
	if want := (grid.Point{}); *got != want {
		t.Errorf("SolveSecond(sample) = %v, want %v", *got, want)
	}
}
