// Package task6_0 solves task 6.0.
package task6_0

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterFunc("6.0", "Task 6.0 (not solved yet)", Solve)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("task 6.0: not implemented yet")

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	_ = lines

	return "", ErrNotImplemented
}
