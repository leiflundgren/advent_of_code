// Package task3 solves day 3, both parts.
package task3

import (
	"errors"

	"aoc2026/internal/grid"
	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

const TREE = '#'
const OPEN = '.'

func init() {
	task.RegisterParts("3", "Task 3 (not solved yet)", SolveFirst, SolveSecond)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

func LoadInput(src stream.Source) (*grid.Runes, error) {
	return grid.ParseDots(src)
}

// SolveFirst reads src and returns part one's answer.
func SolveFirst(src stream.Source) (int, error) {
	g, err := LoadInput(src)
	if err != nil {
		return 0, err
	}

	squares := FindAllSquares(g)

	return len(squares), nil
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (int, error) {
	g, err := LoadInput(src)
	if err != nil {
		return 0, err
	}
	result := FindAllAngledSquares(g) // 2675

	return len(result), nil
}

func FindSquareStartAt(g *grid.Runes, nw grid.Point) []grid.Rectangle {
	var result []grid.Rectangle = make([]grid.Rectangle, 0, 4)
	if g.Get(nw) == TREE {
		se := nw.Add(grid.Point{X: 1, Y: 1})

		for {
			r, found := g.At(se)
			if !found {
				break
			}
			if r == TREE && g.Get(grid.Point{X: nw.X, Y: se.Y}) == TREE && g.Get(grid.Point{X: se.X, Y: nw.Y}) == TREE {
				result = append(result, grid.Rectangle{NW: nw, SE: se})
			}

			se = se.Add(grid.Point{X: 1, Y: 1})
		}
	}
	return result
}

func FindAllSquares(g *grid.Runes) []grid.Rectangle {
	var result []grid.Rectangle = make([]grid.Rectangle, 0, 4)
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			nw := grid.Point{X: x, Y: y}
			squares := FindSquareStartAt(g, nw)
			result = append(result, squares...)
		}
	}
	return result
}

func GetAllVectors_SE(p grid.Point, dist int) []grid.Point {
	var result []grid.Point = make([]grid.Point, 0, 8)
	q := p.Add(grid.Point{X: dist, Y: 0}) // start at the east point from p
	result = append(result, q)

	for {
		q_ := grid.Point{X: q.X - 1, Y: q.Y + 1}
		if q_.X == p.X { // came to below p, so done
			break
		}
		result = append(result, q_)
		q = q_
	}

	return result
}

func IsAllTrees(g *grid.Runes, points []grid.Point) bool {
	for _, p := range points {
		t, found := g.At(p)
		if !found || t != TREE {
			return false
		}
	}
	return true
}
func FindAllAngledSquares(g *grid.Runes) []grid.Rectangle {
	var result []grid.Rectangle = make([]grid.Rectangle, 0, 4)
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			nw := grid.Point{X: x, Y: y}
			squares := FindAllAngledSquares_StartingAt(g, nw)
			result = append(result, squares...)
		}
	}
	return result
}

func CheckFoundAndTrees(g *grid.Runes, points []grid.Point) (bool, bool) {
	all_found := true
	all_trees := true

	for _, p := range points {
		t, found := g.At(p)
		all_found = all_found && found
		all_trees = all_trees && (t == TREE)
	}
	return all_found, all_trees
}

func FindAllAngledSquares_StartingAt(g *grid.Runes, nw grid.Point) []grid.Rectangle {
	var result []grid.Rectangle = make([]grid.Rectangle, 0, 4)

	if g.Get(nw) != TREE {
		return result
	}

	for dist := 1; ; dist++ {
		vectors0 := GetAllVectors_SE(nw, dist)
		vectors := make([]grid.Point, 0, len(vectors0))
		for _, p := range vectors0 {
			if g.In(p) {
				vectors = append(vectors, p)
			}
		}

		if len(vectors) == 0 {
			return result
		}

		for _, p := range vectors {

			corners := grid.Find4Corners(nw, p)
			found, all_trees := CheckFoundAndTrees(g, corners)
			if found && all_trees {
				result = append(result, grid.Rectangle{NW: nw, SE: p})
			}
		}
	}
}
