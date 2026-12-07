// Package task4_0 solves task 4.0.
package task4_0

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterFunc("4.0", "Task 4.0 (not solved yet)", Solve)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("task 4.0: not implemented yet")

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	_ = lines

	return "", ErrNotImplemented
}
