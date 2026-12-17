// Package task5 solves day 5, both parts.
package task5

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterParts("5", "Task 5 (not solved yet)", SolveFirst, SolveSecond)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

// opSubstitute matches a substitution key such as [1->9]. The anchors matter:
// without them the pattern would also fire on an operand that merely contains
// an arrow, and the two groups are what gets replaced, so they must be exactly
// the text between the brackets.
var opSubstitute = regexp.MustCompile(`^\[(\d+)->(\d+)\]$`)

// opAppend matches a digit key such as [9] or [11].
var opAppend = regexp.MustCompile(`^\[(\d+)\]$`)

// opKey matches one key press: everything from a [ to the next ]. Splitting a
// line on spaces trusts the input to put one there between every pair of keys;
// matching the brackets works whether it does or not, and quietly ignores any
// stray text between them.
var opKey = regexp.MustCompile(`\[[^\[\]]*\]`)

// SplitOperands returns the keys of a line, in the order they are pressed.
// A line with no keys gives an empty result, not an error.
func SplitOperands(line string) []string {
	return opKey.FindAllString(line, -1)
}

// EachOperandSequence calls fn once for every sequence of UP TO n key presses
// that can be made from ops, shortest first: the empty sequence, then every
// single key, then every pair, and so on up to length n. Keys may repeat and
// order matters.
//
// There are len(ops)^0 + ... + len(ops)^n sequences, which is a shade more
// than len(ops)^n: nine keys and n=8 is already 48 million, so this hands them
// out one at a time rather than building the lot.
//
// Shortest first means a search for the fewest key presses can take the first
// sequence that works and stop.
//
// The slice given to fn is REUSED between calls. Keep a sequence by cloning
// it; holding on to the slice itself gives you the last one, over and over.
//
// fn may return an error to stop early, and that error comes back from here.
// A negative n yields nothing at all, not even the empty sequence.
func EachOperandSequence(ops []string, n int, fn func(seq []string) error) error {
	for length := 0; length <= n; length++ {
		if err := eachOfLength(ops, length, fn); err != nil {
			return err
		}
	}
	return nil
}

// eachOfLength is EachOperandSequence for one exact length.
func eachOfLength(ops []string, n int, fn func(seq []string) error) error {
	switch {
	case n < 0:
		return nil
	case n == 0:
		// No keys pressed at all: one sequence, which is the empty input.
		return fn(nil)
	case len(ops) == 0:
		return nil
	}

	// One position per key press, each counting through the keys. The lowest
	// position turns fastest, so the sequences come out in the order ops is
	// given.
	o := NewOdometer(n, len(ops))
	seq := make([]string, n)
	for {
		seq = o.GetInto(ops, seq)
		if err := fn(seq); err != nil {
			return err
		}
		if !o.Incr() {
			return nil // every reading has been seen
		}
	}
}

// EnumerateOperands returns every sequence of up to n key presses from ops,
// shortest first, each one its own slice.
//
// This holds the lot in memory at once. For anything past a handful of keys
// use EachOperandSequence instead.
func EnumerateOperands(ops []string, n int) [][]string {
	var all [][]string
	_ = EachOperandSequence(ops, n, func(seq []string) error {
		all = append(all, slices.Clone(seq))
		return nil
	})
	return all
}

func TryParseInt(str string, def int64) int64 {
	n, err := strconv.Atoi(str)
	if err == nil {
		return int64(n)
	} else {
		return def
	}
}

func ApplyOperands(operands []string) (int, error) {
	sum := 0
	for _, op := range operands {
		n, err := ApplyOperand(sum, op)
		if err != nil {
			return 0, err
		}
		sum = n
	}
	return sum, nil
}

func ApplyOperand(input int, operand string) (int, error) {

	switch strings.Trim(operand, "[]") {
	case "oct":
		s := strconv.FormatInt(int64(input), 8)
		return strconv.Atoi(s)
	case "bksp":
		return input / 10, nil
	}

	var n int
	var cnt int
	var err error

	if m := opSubstitute.FindStringSubmatch(operand); m != nil {
		a, b := m[1], m[2]
		s := strings.Replace(strconv.FormatInt(int64(input), 10), a, b, -1)
		return strconv.Atoi(s)
	}

	cnt, err = fmt.Sscanf(operand, "[*%d]", &n)
	if err == nil && cnt == 1 {
		return input * n, nil
	}
	cnt, err = fmt.Sscanf(operand, "[/%d]", &n)
	if err == nil && cnt == 1 {
		return input / n, nil
	}
	if m := opAppend.FindStringSubmatch(operand); m != nil {
		// Append the digits as text: [11] on 3 gives 311, not 41. A display
		// of 0 is replaced rather than prefixed, which leading-zero parsing
		// gives for free, since "0"+"11" reads back as 11.
		return strconv.Atoi(strconv.Itoa(input) + m[1])
	}

	return 0, ErrNotImplemented
}

// SolveFirst reads src and returns part one's answer: the sum of every
// distinct number the screen can show after at most three button presses.
func SolveFirst(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}

	if len(lines) == 0 {
		return 0, errors.New("no lines in input")
	}
	if len(lines) > 1 && lines[1] != "" {
		return 0, errors.New("more than one line in input")
	}

	sum := 0

	buttons := SplitOperands(lines[0])
	results := make(map[int]bool)
	for _, presses := range EnumerateOperands(buttons, 3) {
		n, err := ApplyOperands(presses)
		if err != nil {
			return 0, err
		}

		if results[n] {
			continue // the same number by another route; count it once
		}
		results[n] = true
		sum += n
	}

	return sum, nil
}

// maxPresses is how many button presses part two allows.
const maxPresses = 99

// SolveSecond reads src and returns part two's answer.
//
// It walks the odometer itself rather than going through EnumerateOperands,
// which would build every sequence in memory before looking at any of them.
func SolveSecond(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}

	if len(lines) == 0 {
		return 0, errors.New("no lines in input")
	}
	if len(lines) > 1 && lines[1] != "" {
		return 0, errors.New("more than one line in input")
	}

	buttons := SplitOperands(lines[0])
	if len(buttons) == 0 {
		return 0, errors.New("no buttons in input")
	}

	sum := 0

	seen := make([]bool, 10000) // 0..9999, the range of the screen
	seen[0] = true              // the empty sequence is always counted, and it shows 0
	queue := []int{0}           // the numbers to explore, starting with the empty sequence

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			next, err := ApplyOperand(current, button)
			if err != nil {
				return 0, err
			}
			if next < 10000 && !seen[next] {
				seen[next] = true
				sum += next
				queue = append(queue, next)
			}
		}
	}

	return sum, nil // 41211994
}
