package task1

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"aoc2026/internal/stream"
)

const ids = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestFindMostIDs(t *testing.T) {
	expected := []int{76, 57, 43}
	counts, err := ReadSource(stream.FromNamedString("ex-1", ids))
	if err != nil {
		t.Fatalf("ReadSource: %v", err)
	}
	got := FindBestElements(counts, IsBigger, 3)

	exp_s, _ := json.Marshal(expected)
	got_s, _ := json.Marshal(got)

	if len(got) != 3 {
		t.Errorf("FindBestElements(sample) = %q, want len=%d", got_s, 3)
	}

	for _, exp := range expected {
		if !slices.Contains(got, exp) {
			t.Errorf("FindBestElements(sample) got %q, want %q", got_s, exp_s)
			break
		}
	}

	sum := MultiplyArray(got)
	if want := 186276; sum != want {
		t.Errorf("MultiplyArray(sample) = %d, want %d", sum, want)
	}
}

func TestSolveFirstSample(t *testing.T) {
	got, err := SolveFirst(stream.FromNamedString("ex-1", ids))
	if err != nil {
		t.Fatalf("SolveFirst: %v", err)
	}
	if want := "186276"; got != want {
		t.Errorf("SolveFirst(sample) = %q, want %q", got, want)
	}
}

func TestSolveSecondSample(t *testing.T) {
	// The three least common ids are 55 (x1), 45 (x2) and 78 (x3).
	got, err := SolveSecond(stream.FromNamedString("ex-1", ids))
	if err != nil {
		t.Fatalf("SolveSecond: %v", err)
	}
	if want := "193050"; got != want {
		t.Errorf("SolveSecond(sample) = %q, want %q", got, want)
	}
}

func TestFindLeastCommon(t *testing.T) {
	counts, err := ReadSource(stream.FromNamedString("ex-1", ids))
	if err != nil {
		t.Fatalf("ReadSource: %v", err)
	}
	got := FindBestElements(counts, IsSmaller, 3)
	if want := []int{55, 45, 78}; !slices.Equal(got, want) {
		t.Errorf("FindBestElements(IsSmaller) = %v, want %v", got, want)
	}
}

// FindBestElements must not eat the map it is given, since both parts read
// the same counts.
func TestFindBestElementsLeavesCountsAlone(t *testing.T) {
	counts := map[int]int{1: 5, 2: 3, 3: 9}
	FindBestElements(counts, IsBigger, 2)
	if want := map[int]int{1: 5, 2: 3, 3: 9}; !maps.Equal(counts, want) {
		t.Errorf("counts mutated: %v, want %v", counts, want)
	}
}

// Asking for more than there is returns what there is, rather than padding.
func TestFindBestElementsShortMap(t *testing.T) {
	got := FindBestElements(map[int]int{7: 1, 8: 2}, IsBigger, 5)
	if want := []int{8, 7}; !slices.Equal(got, want) {
		t.Errorf("FindBestElements(short) = %v, want %v", got, want)
	}
}
