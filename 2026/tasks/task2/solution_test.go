package task2

import (
	"testing"

	"aoc2026/internal/stream"
)

// sample is the small input from the puzzle description.
var samples = map[string]string{"roygbv": "11", "vbgyor": "30", "vvvvvv": "35"}

func TestSolveFirstSample(t *testing.T) {
	t.Skip("task 2 part 1 not implemented yet")

	for prog, want := range samples {
		got, err := SolveFirst(stream.FromString(prog))
		if err != nil {
			t.Fatalf("SolveFirst: %v", err)
		}
		if got != want {
			t.Errorf("SolveFirst(sample) = %q, want %q", got, want)
		}
	}
}

func TestSolveSecondSample(t *testing.T) {
	t.Skip("task 2 part 2 not implemented yet")

	for prog, want := range samples {
		got, err := SolveSecond(stream.FromString(prog))
		if err != nil {
			t.Fatalf("SolveSecond: %v", err)
		}
		if got != want {
			t.Errorf("SolveSecond(sample) = %q, want %q", got, want)
		}
	}
}

// runeAt is the rune the light at pos shows: the pattern repeats every
// len(light_pattern) steps.
func runeAt(pos int) rune { return rune(light_pattern[pos%len(light_pattern)]) }

// bruteNextPos is the spec spelled out literally: step forward one at a time
// until the light matches. Starting on target therefore costs a whole lap.
func bruteNextPos(start int, target rune) int {
	for p := start + 1; ; p++ {
		if runeAt(p) == target {
			return p
		}
	}
}

func TestFindNextPos(t *testing.T) {
	cases := []struct {
		start  int
		target rune
		want   int
	}{
		// Within the first lap, moving forward to a later light.
		{0, 'o', 1},
		{0, 'y', 2},
		{0, 'g', 3},
		{0, 'b', 4},
		{0, 'v', 5},

		// Already standing on the target: go a whole 6 steps.
		{0, 'r', 6},
		{1, 'o', 7},
		{5, 'v', 11},
		{12, 'r', 18},

		// Wrapping past the end of the pattern into the next lap.
		{5, 'r', 6},
		{4, 'r', 6},
		{3, 'y', 8},
		{2, 'o', 7},

		// Starting beyond the first lap keeps the same offsets.
		{6, 'b', 10},
		{7, 'g', 9},
		{11, 'y', 14},
		{17, 'r', 18},
	}

	for _, c := range cases {
		got := FindNextPos(c.start, c.target)
		if got != c.want {
			t.Errorf("FindNextPos(%d, %q) = %d, want %d (start is on %q)",
				c.start, c.target, got, c.want, runeAt(c.start))
		}
	}
}

// TestFindNextPosMatchesBruteForce checks every start/target pair over several
// laps against the literal step-by-step reading of the rules.
func TestFindNextPosMatchesBruteForce(t *testing.T) {
	for start := 0; start < 3*len(light_pattern); start++ {
		for _, target := range light_pattern {
			want := bruteNextPos(start, target)
			if got := FindNextPos(start, target); got != want {
				t.Errorf("FindNextPos(%d, %q) = %d, want %d", start, target, got, want)
			}
		}
	}
}

// The result must always be ahead of where we started, and must actually land
// on the target: never the same spot, never more than one lap away.
func TestFindNextPosInvariants(t *testing.T) {
	for start := 0; start < 2*len(light_pattern); start++ {
		for _, target := range light_pattern {
			got := FindNextPos(start, target)
			if got <= start {
				t.Errorf("FindNextPos(%d, %q) = %d, must move forward", start, target, got)
			}
			if d := got - start; d > len(light_pattern) {
				t.Errorf("FindNextPos(%d, %q) = %d, moved %d steps, at most %d expected",
					start, target, got, d, len(light_pattern))
			}
			if runeAt(got) != target {
				t.Errorf("FindNextPos(%d, %q) = %d, which shows %q",
					start, target, got, runeAt(got))
			}
		}
	}
}
