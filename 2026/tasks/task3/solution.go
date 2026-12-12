// Package task3 solves day 3, both parts.
package task3

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterParts("3", "Task 3 (not solved yet)", SolveFirst, SolveSecond)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

// SolveFirst reads src and returns part one's answer.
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
	_ = lines

	return 0, ErrNotImplemented
}
