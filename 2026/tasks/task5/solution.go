// Package task5 solves day 5, both parts.
package task5

import (
	"errors"
	"fmt"
	"regexp"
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

func TryParseInt(str string, def int64) int64 {
	n, err := strconv.Atoi(str)
	if err == nil {
		return int64(n)
	} else {
		return def
	}
}

func ApplyOperand(str_input string, operand string) (int, error) {

	switch strings.Trim(operand, "[]") {
	case "oct":
		s := strconv.FormatInt(TryParseInt(str_input, 0), 8)
		return strconv.Atoi(s)
	case "bksp":
		s := strconv.FormatInt(int64(TryParseInt(str_input, 0)), 10)
		return strconv.Atoi(s[:len(s)-1])
	}

	var n int64
	var cnt int
	var err error

	if m := opSubstitute.FindStringSubmatch(operand); m != nil {
		a, b := m[1], m[2]
		input, err := strconv.Atoi(str_input)
		if err != nil {
			return 0, err
		}
		s := strings.Replace(strconv.FormatInt(int64(input), 10), a, b, -1)
		return strconv.Atoi(s)
	}

	cnt, err = fmt.Sscanf(operand, "[*%d]", &n)
	if err == nil && cnt == 1 {
		return int(TryParseInt(str_input, 1) * n), nil
	}
	cnt, err = fmt.Sscanf(operand, "[/%d]", &n)
	if err == nil && cnt == 1 {
		return int(TryParseInt(str_input, 0) / n), nil
	}
	cnt, err = fmt.Sscanf(operand, "[%d]", &n)
	if err == nil && cnt == 1 {
		return 10*int(TryParseInt(str_input, 0)) + int(n), nil
	}

	return 0, ErrNotImplemented
}

// SolveFirst reads src and returns part two's answer.
func SolveFirst(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}
	_ = lines

	return 0, ErrNotImplemented
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}
	operators := strings.Split(lines[0], " ")
	input := "" // starting input
	for _, op := range operators {
		// ApplyOperand reads the display as text and gives back a number, so
		// each result goes back on the display before the next key.
		n, err := ApplyOperand(input, op)
		if err != nil {
			return 0, err
		}
		input = strconv.Itoa(n)
	}
	return 0, ErrNotImplemented
}
