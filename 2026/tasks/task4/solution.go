// Package task4 solves day 4, both parts.
package task4

import (
	"errors"
	"strings"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterParts("4", "Task 4 (not solved yet)", SolveFirst, SolveSecond)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

func StringsEqualsInclWildcard(a string, b string, b_start int) bool {
	for i := 0; b_start+i < len(b); i++ {
		a_char, b_char := a[i%len(a)], b[b_start+i]
		if a_char != '?' && b_char != '?' && a_char != b_char {
			return false
		}
	}
	return true
}

func GuessPattern(s string, length int) string {
	pattern := s[:length]
	for i := 0; i < length; i++ {
		if pattern[i] == '?' {
			for j := i; j < len(s); j += length {
				if s[j] != '?' {
					pattern = pattern[:i] + string(s[j]) + pattern[i+1:]
					break
				}
			}
		}
	}
	return pattern
}

func FindPattern(s string) string {
	for dist := 1; dist <= len(s); dist++ {
		pattern := GuessPattern(s, dist)
		matches := StringsEqualsInclWildcard(pattern, s, dist)
		if matches {
			return pattern
		}
	}
	return s
}

// SolveFirst reads src and returns part one's answer.
func SolveFirst(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}

	sum := 0

	for _, line := range lines {
		if len(line) > 0 {
			pattern := FindPattern(line)
			sum += len(pattern)
		}
	}
	return sum, nil // 7960
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}
	longline := strings.Join(lines, "")

	instructions := len(FindPattern(longline))
	return instructions, nil // 1681
}
