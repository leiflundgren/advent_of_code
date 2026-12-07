package util_test

import (
	"reflect"
	"testing"

	"aoc2026/internal/util"
)

func TestInts(t *testing.T) {
	cases := map[string][]int{
		"1 2 3":        {1, 2, 3},
		"x=12, y=-3":   {12, -3},
		"no numbers":   nil,
		"a-1b2":        {-1, 2},
		"10-4":         {10, -4},
		"":             nil,
		"007 and 1000": {7, 1000},
	}
	for in, want := range cases {
		if got := util.Ints(in); !reflect.DeepEqual(got, want) {
			t.Errorf("Ints(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestAtoi(t *testing.T) {
	if n, err := util.Atoi(" 42 "); err != nil || n != 42 {
		t.Errorf("Atoi(\" 42 \") = %d, %v; want 42, nil", n, err)
	}
	if _, err := util.Atoi("nope"); err == nil {
		t.Error("Atoi(\"nope\"): expected an error")
	}
}

func TestSumAbsSign(t *testing.T) {
	if got := util.Sum([]int{1, -2, 3}); got != 2 {
		t.Errorf("Sum = %d, want 2", got)
	}
	if got := util.Abs(-4.5); got != 4.5 {
		t.Errorf("Abs = %v, want 4.5", got)
	}
	if got := util.Sign(-9); got != -1 {
		t.Errorf("Sign(-9) = %d, want -1", got)
	}
	if got := util.Sign(0); got != 0 {
		t.Errorf("Sign(0) = %d, want 0", got)
	}
}

func TestGCDLCM(t *testing.T) {
	if got := util.GCD(12, 18); got != 6 {
		t.Errorf("GCD(12,18) = %d, want 6", got)
	}
	if got := util.LCM(4, 6); got != 12 {
		t.Errorf("LCM(4,6) = %d, want 12", got)
	}
	if got := util.LCM(0, 6); got != 0 {
		t.Errorf("LCM(0,6) = %d, want 0", got)
	}
}

func TestSplitTrim(t *testing.T) {
	got := util.SplitTrim("a , b ,c", ",")
	if want := []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("SplitTrim = %q, want %q", got, want)
	}
}
