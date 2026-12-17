package task5

import "slices"

// Odometer counts through every combination of a fixed number of positions,
// each holding a value from 0 to base-1.
//
// It reads like a number written down: position 0 is the most significant and
// the last position the least. Incr turns the lowest position, and a position
// that runs past base-1 wraps to 0 and carries into the one on its left.
type Odometer struct {
	base   int
	digits []int
}

// NewOdometer returns an odometer of length positions, all at 0, each counting
// up to base-1.
//
// A length of 0 is legal: that odometer has exactly one state, the empty one,
// and is exhausted as soon as it is read.
func NewOdometer(length, base int) *Odometer {
	if length < 0 {
		length = 0
	}
	return &Odometer{base: base, digits: make([]int, length)}
}

// Len is how many positions the odometer has.
func (o *Odometer) Len() int { return len(o.digits) }

// Base is the value each position counts up to, exclusive.
func (o *Odometer) Base() int { return o.base }

// Indexes returns the current reading, as a copy: changing it does not move
// the odometer.
func (o *Odometer) Indexes() []int { return slices.Clone(o.digits) }

// Incr turns the lowest position by one, carrying leftwards as far as it must.
//
// It reports whether the odometer is still counting. A false means it has
// wrapped past its last reading and is back to all zeros, so a loop driven by
// Incr stops there rather than going round again.
func (o *Odometer) Incr() bool { return o.IncrAt(len(o.digits) - 1) }

// IncrAt turns position n by one and resets every position below it to 0, the
// way skipping ahead on a real odometer leaves the smaller wheels at zero:
//
//	{1, 2, 3, 4}  IncrAt(2) -> {1, 2, 4, 0}
//
// If position n itself wraps, the carry goes left exactly as in Incr. It
// reports whether the odometer is still counting, and panics if n is not a
// position it has.
func (o *Odometer) IncrAt(n int) bool {
	if len(o.digits) == 0 {
		return false // nothing to turn, and nothing left to count
	}
	if n < 0 || n >= len(o.digits) {
		panic("task5: Odometer.IncrAt: no such position")
	}

	for i := n + 1; i < len(o.digits); i++ {
		o.digits[i] = 0
	}
	for i := n; i >= 0; i-- {
		o.digits[i]++
		if o.digits[i] < o.base {
			return true
		}
		o.digits[i] = 0 // this position wrapped: carry into the next one left
	}
	return false // the carry ran off the end: every reading has been seen
}

// Reset winds every position back to 0.
func (o *Odometer) Reset() {
	for i := range o.digits {
		o.digits[i] = 0
	}
}

// Get reads the odometer as a choice from items: one item per position, picked
// by that position's value. The result is a new slice.
//
// items must hold at least Base entries.
func (o *Odometer) Get(items []string) []string {
	return o.GetInto(items, nil)
}

// GetInto is Get writing into dst, to save an allocation when reading an
// odometer many times over. dst is grown if it is too small, and the slice
// actually written is returned, so use the return value rather than dst.
func (o *Odometer) GetInto(items, dst []string) []string {
	if cap(dst) < len(o.digits) {
		dst = make([]string, len(o.digits))
	}
	dst = dst[:len(o.digits)]
	for i, d := range o.digits {
		dst[i] = items[d]
	}
	return dst
}
