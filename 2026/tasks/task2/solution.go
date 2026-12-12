// Package task2 solves day 2, both parts.
package task2

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

const light_pattern = "roygbv"

// reorder_pattern ranks the lights cheapest-first: 'r', then the rest of
// light_pattern backwards. Landing on the light just behind the one you are
// on is the shortest move, so this is the greedy order to visit them in.
const reorder_pattern string = "rvbgyo"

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

// SortProg returns prog's characters reordered to follow order: whichever
// character comes first in order comes first in the result, and the last one
// in order comes last. Repeats stay together, and any character not named in
// order is put after everything else, keeping its original relative position.
func SortProg(prog string, order string) string {
	rank := make(map[rune]int, len(order))
	for i, c := range order {
		rank[c] = i
	}
	// Anything the order does not name ranks behind everything it does.
	rankOf := func(c rune) int {
		if r, ok := rank[c]; ok {
			return r
		}
		return len(order)
	}

	chars := []rune(prog)
	// Stable, so equal ranks keep the order they arrived in.
	slices.SortStableFunc(chars, func(a, b rune) int {
		return cmp.Compare(rankOf(a), rankOf(b))
	})
	return string(chars)
}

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
func SolveFirst(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)

	if err != nil {
		return 0, err
	}
	prog := lines[0]
	pos := 0
	for _, c := range prog {
		pos = FindNextPos(pos, c)
	}

	return pos, nil // 3564
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}
	prog := lines[0]

	//return SolveSecondReorder(prog)
	reordered := SortProg(prog, reorder_pattern)
	return SolveFirst(stream.FromString(reordered))
}

func SolveSecondReorder(prog string) (int, error) {
	pos := 0
	current := light_pattern[0]
	res_prog := ""
	// as pattern is always roygbv, getting the same as current is best, then current-1, i.e. 'v' then 'b' then 'g' then 'y' then 'r', then repeat.
	for len(prog) > 0 {
		idx := strings.IndexRune(prog, rune(current))
		if idx >= 0 {
			res_prog += string(current)
			prog = prog[:idx] + prog[idx+1:]
		} else { // ran out of current, go to next
			pos = (pos - 1) % len(light_pattern)
			if pos < 0 {
				pos += len(light_pattern)
			}
			current = light_pattern[pos]
		}
	}

	return SolveFirst(stream.FromString(res_prog))
}
