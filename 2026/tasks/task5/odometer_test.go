package task5

import (
	"slices"
	"testing"
)

// The example from the brief: incrementing position 2 of {1,2,3,4} leaves the
// positions above it alone and zeroes the one below.
func TestOdometerIncrAtZeroesLowerPositions(t *testing.T) {
	o := NewOdometer(4, 9)
	o.digits = []int{1, 2, 3, 4}

	if !o.IncrAt(2) {
		t.Fatal("IncrAt(2) says the odometer is spent")
	}
	if got, want := o.Indexes(), []int{1, 2, 4, 0}; !slices.Equal(got, want) {
		t.Errorf("IncrAt(2) on {1,2,3,4} = %v, want %v", got, want)
	}
}

func TestOdometerIncrTurnsTheLowestPosition(t *testing.T) {
	o := NewOdometer(3, 10)

	for _, want := range [][]int{{0, 0, 1}, {0, 0, 2}, {0, 0, 3}} {
		if !o.Incr() {
			t.Fatal("Incr says the odometer is spent")
		}
		if got := o.Indexes(); !slices.Equal(got, want) {
			t.Fatalf("Incr = %v, want %v", got, want)
		}
	}
}

// A position that runs past base-1 wraps to 0 and carries into the one on its
// left, however far that has to go.
func TestOdometerCarries(t *testing.T) {
	cases := []struct {
		from, want []int
	}{
		{[]int{0, 0, 2}, []int{0, 1, 0}}, // one carry
		{[]int{0, 2, 2}, []int{1, 0, 0}}, // two carries
		{[]int{1, 1, 2}, []int{1, 2, 0}}, // carry stops where it can
	}

	for _, c := range cases {
		o := NewOdometer(3, 3)
		o.digits = slices.Clone(c.from)
		if !o.Incr() {
			t.Fatalf("Incr on %v says the odometer is spent", c.from)
		}
		if got := o.Indexes(); !slices.Equal(got, c.want) {
			t.Errorf("Incr on %v = %v, want %v", c.from, got, c.want)
		}
	}
}

// IncrAt carries out of position n just as Incr does out of the last one.
func TestOdometerIncrAtCarries(t *testing.T) {
	o := NewOdometer(3, 3)
	o.digits = []int{0, 2, 1}

	if !o.IncrAt(1) {
		t.Fatal("IncrAt(1) says the odometer is spent")
	}
	// Position 1 wrapped, so the carry went left and position 2 was zeroed.
	if got, want := o.Indexes(), []int{1, 0, 0}; !slices.Equal(got, want) {
		t.Errorf("IncrAt(1) on {0,2,1} = %v, want %v", got, want)
	}
}

// Running out is reported, not hidden: the odometer is back at all zeros and
// says so, which is what stops a loop driven by Incr.
func TestOdometerReportsWhenItIsSpent(t *testing.T) {
	o := NewOdometer(2, 3)

	count := 1 // the starting reading counts
	for o.Incr() {
		count++
		if count > 100 {
			t.Fatal("Incr never stopped")
		}
	}
	if want := 3 * 3; count != want {
		t.Errorf("%d readings, want %d", count, want)
	}
	if got := o.Indexes(); !slices.Equal(got, []int{0, 0}) {
		t.Errorf("after wrapping = %v, want all zeros", got)
	}
}

// Every reading must be different, and there must be base^length of them.
func TestOdometerVisitsEveryReadingOnce(t *testing.T) {
	o := NewOdometer(3, 4)

	seen := map[string]bool{}
	for {
		k := ""
		for _, d := range o.Indexes() {
			k += string(rune('0' + d))
		}
		if seen[k] {
			t.Fatalf("reading %s came round twice", k)
		}
		seen[k] = true
		if !o.Incr() {
			break
		}
	}
	if want := 4 * 4 * 4; len(seen) != want {
		t.Errorf("%d distinct readings, want %d", len(seen), want)
	}
}

func TestOdometerGet(t *testing.T) {
	items := []string{"[9]", "[*9]", "[oct]"}
	o := NewOdometer(3, len(items))
	o.digits = []int{2, 0, 1}

	got := o.Get(items)
	want := []string{"[oct]", "[9]", "[*9]"}
	if !slices.Equal(got, want) {
		t.Errorf("Get = %q, want %q", got, want)
	}

	// Get hands back a new slice each time, so an earlier reading is not
	// rewritten by a later one.
	first := o.Get(items)
	o.Incr()
	second := o.Get(items)
	if slices.Equal(first, second) {
		t.Error("Get returned the same reading after Incr")
	}
	if !slices.Equal(first, want) {
		t.Errorf("the first reading changed to %q", first)
	}
}

// GetInto reuses the caller's slice, which is the whole point of it.
func TestOdometerGetInto(t *testing.T) {
	items := []string{"a", "b", "c"}
	o := NewOdometer(3, len(items))
	o.digits = []int{1, 1, 2}

	dst := make([]string, 3)
	got := o.GetInto(items, dst)
	if !slices.Equal(got, []string{"b", "b", "c"}) {
		t.Errorf("GetInto = %q, want [b b c]", got)
	}
	if &got[0] != &dst[0] {
		t.Error("GetInto allocated instead of using dst")
	}

	// A dst that is too small is grown rather than refused.
	if got := o.GetInto(items, nil); !slices.Equal(got, []string{"b", "b", "c"}) {
		t.Errorf("GetInto(nil) = %q, want [b b c]", got)
	}
}

// A length of 0 has exactly one reading, the empty one, and no room to count.
func TestOdometerEmpty(t *testing.T) {
	o := NewOdometer(0, 5)

	if o.Len() != 0 {
		t.Errorf("Len = %d, want 0", o.Len())
	}
	if o.Incr() {
		t.Error("Incr on an empty odometer says it is still counting")
	}
	if got := o.Get([]string{"a"}); len(got) != 0 {
		t.Errorf("Get = %q, want nothing", got)
	}
	// A negative length is treated as none, not as a reason to panic.
	if n := NewOdometer(-3, 5).Len(); n != 0 {
		t.Errorf("NewOdometer(-3, 5).Len() = %d, want 0", n)
	}
}

func TestOdometerReset(t *testing.T) {
	o := NewOdometer(3, 5)
	o.digits = []int{4, 1, 3}
	o.Reset()
	if got := o.Indexes(); !slices.Equal(got, []int{0, 0, 0}) {
		t.Errorf("after Reset = %v, want all zeros", got)
	}
}

func TestOdometerIncrAtRejectsABadPosition(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("IncrAt(7) on a 3-position odometer did not panic")
		}
	}()
	NewOdometer(3, 5).IncrAt(7)
}
