// Package util holds the small helpers that get reused across tasks.
package util

import (
	"fmt"
	"strconv"
	"strings"
)

// Atoi parses an integer, trimming surrounding whitespace, and wraps the error
// with the offending text.
func Atoi(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("not an integer: %q", s)
	}
	return n, nil
}

// MustAtoi is Atoi for input you already know is well formed. It panics
// otherwise, which is usually what you want mid-puzzle.
func MustAtoi(s string) int {
	n, err := Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// Ints pulls every signed integer out of a string, ignoring everything else.
// "x=12, y=-3" -> [12, -3]
func Ints(s string) []int {
	var out []int
	for i := 0; i < len(s); {
		c := s[i]
		neg := c == '-' && i+1 < len(s) && isDigit(s[i+1])
		if !neg && !isDigit(c) {
			i++
			continue
		}
		j := i
		if neg {
			j++
		}
		for j < len(s) && isDigit(s[j]) {
			j++
		}
		out = append(out, MustAtoi(s[i:j]))
		i = j
	}
	return out
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// Fields splits on runs of whitespace, dropping empties.
func Fields(s string) []string { return strings.Fields(s) }

// SplitTrim splits on sep and trims whitespace from every piece.
func SplitTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
