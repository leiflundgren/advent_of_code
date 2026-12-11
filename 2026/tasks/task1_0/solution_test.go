package task1_0

import (
	"encoding/json"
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
	got, err := FindMostCommon(stream.FromNamedString("ex-1.0", ids), 3)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}

	exp_s, _ := json.Marshal(expected)
	got_s, _ := json.Marshal(got)

	if len(got) != 3 {
		t.Errorf("FindMostCommon(sample) = %q, want len=%d", got_s, 3)
	}

	for _, exp := range expected {
		if !slices.Contains(got, exp) {
			t.Errorf("FindMostCommon(sample) got %q, want %q", got_s, &exp_s)
			break
		}
	}

	sum := MultiplyArray(got)
	if want := 186276; sum != want {
		t.Errorf("Solve(sample) = %d, want %d", got, want)
	}
}
