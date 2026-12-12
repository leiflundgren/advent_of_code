// Package task2 solves day 2, both parts.
package task2

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

const light_pattern = "roygbv"

var lights map[rune]int

func init() {
	task.RegisterParts("2", "Task 2 (not solved yet)", SolveFirst, SolveSecond)
	// Map each light's rune to its position in the pattern. Ranging a string
	// yields the byte index, which is the position here because the pattern
	// is ASCII.
	lights = make(map[rune]int, len(light_pattern))
	for i, c := range light_pattern {
		lights[c] = i
	}
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

func FindNextPos(start int, target rune) int {
	offset := start % len(light_pattern)
	base := start - offset
	t_pos := lights[target]
	if t_pos <= offset {
		t_pos += len(light_pattern)
	}
	return base + t_pos
}

// SolveFirst reads src and returns part one's answer.
func SolveFirst(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)

	if err != nil {
		return "", err
	}
	prog := lines[0]
	pos := 0
	for _, c := range prog {
		pos = FindNextPos(pos, c)
	}

	return "", ErrNotImplemented
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	_ = lines

	return "", ErrNotImplemented
}
