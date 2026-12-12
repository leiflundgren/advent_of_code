package task2

import (
	"slices"
	"testing"

	"aoc2026/internal/stream"
)

// sample is the small input from the puzzle description.

func TestSolveFirstSample(t *testing.T) {
	var samples = map[string]int{"roygbv": 11, "vbgyor": 30, "vvvvvv": 35}

	for prog, want := range samples {
		got, err := SolveFirst(stream.FromString(prog))
		if err != nil {
			t.Fatalf("SolveFirst: %v", err)
		}
		if got != want {
			t.Errorf("SolveFirst(sample) = %d, want %d", got, want)
		}
	}
}

func TestSolveSecondSample(t *testing.T) {
	var samples = map[string]int{"vrvbvg": 33, "groovyyoyo": 55, "roygbvroygbvroygbv": 103}

	for prog, want := range samples {
		got, err := SolveSecond(stream.FromString(prog))
		if err != nil {
			t.Fatalf("SolveSecond: %v", err)
		}
		if got != want {
			t.Errorf("SolveSecond(sample) = %d, want %d", got, want)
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

func TestSortProg(t *testing.T) {
	cases := []struct {
		name string
		prog string
		want string
	}{
		{"one of each", "roygbv", "rvbgyo"},
		{"already in order", "rvbgyo", "rvbgyo"},
		{"reversed", "oygbvr", "rvbgyo"},
		{"empty", "", ""},
		{"single", "g", "g"},
		{"all the same", "gggg", "gggg"},
		{"repeats group together", "rrggvv", "rrvvgg"},
		{"repeats, mixed", "gvrgvr", "rrvvgg"},
		{"missing lights are simply absent", "oyo", "yoo"},
		{"last in order lands last", "orrr", "rrro"},
	}

	for _, c := range cases {
		if got := SortProg(c.prog, reorder_pattern); got != c.want {
			t.Errorf("%s: SortProg(%q) = %q, want %q", c.name, c.prog, got, c.want)
		}
	}
}

// The order argument drives everything: sorting by light_pattern itself must
// group the lights the other way round.
func TestSortProgHonoursTheOrderGiven(t *testing.T) {
	if got, want := SortProg("vbgyor", light_pattern), "roygbv"; got != want {
		t.Errorf("SortProg(_, light_pattern) = %q, want %q", got, want)
	}
	if got, want := SortProg("vbgyor", reorder_pattern), "rvbgyo"; got != want {
		t.Errorf("SortProg(_, reorder_pattern) = %q, want %q", got, want)
	}
}

// A character the order says nothing about goes to the end rather than
// jumping to the front or being dropped.
func TestSortProgUnknownCharacters(t *testing.T) {
	if got, want := SortProg("rxv", reorder_pattern), "rvx"; got != want {
		t.Errorf("SortProg(%q) = %q, want %q", "rxv", got, want)
	}
	if got, want := SortProg("zay", reorder_pattern), "yza"; got != want {
		t.Errorf("SortProg(%q) = %q, want %q", "zay", got, want)
	}
}

// Sorting rearranges, it never adds or loses lights.
func TestSortProgIsAPermutation(t *testing.T) {
	progs := []string{"roygbv", "rvbgyo", "", "gggg", "rrggvv", "vbgyorvbgyor",
		"oooooygbvrrrr", "bvrygobvrygo"}

	for _, prog := range progs {
		got := SortProg(prog, reorder_pattern)
		if len(got) != len(prog) {
			t.Errorf("SortProg(%q) = %q, length %d, want %d", prog, got, len(got), len(prog))
			continue
		}
		before, after := []byte(prog), []byte(got)
		slices.Sort(before)
		slices.Sort(after)
		if !slices.Equal(before, after) {
			t.Errorf("SortProg(%q) = %q, which is not a rearrangement of it", prog, got)
		}
	}
}

// The result must be non-decreasing in rank: that is what "sorted" means here.
func TestSortProgResultIsOrdered(t *testing.T) {
	rank := map[rune]int{}
	for i, c := range reorder_pattern {
		rank[c] = i
	}

	for _, prog := range []string{"roygbv", "vbgyorvbgyor", "oooooygbvrrrr", "bvrygo"} {
		got := SortProg(prog, reorder_pattern)
		for i := 1; i < len(got); i++ {
			if rank[rune(got[i-1])] > rank[rune(got[i])] {
				t.Errorf("SortProg(%q) = %q, out of order at index %d (%q before %q)",
					prog, got, i, got[i-1], got[i])
				break
			}
		}
	}
}
