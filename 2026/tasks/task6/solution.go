// Package task6 solves day 6, both parts.
package task6

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"

	"aoc2026/internal/grid"
	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	"aoc2026/internal/util"
)

func init() {
	task.RegisterParts("6", "Task 6 (not solved yet)", SolveFirst, SolveSecond)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

type Solution struct {
	grid   *grid.Grid[*Node]
	mapper map[int]grid.Point // pos where the node with that id is stored
}

func NewSolution(size int) *Solution {
	guess := int(math.Sqrt(float64(size)))
	return &Solution{
		grid:   grid.New[*Node](guess, guess, nil),
		mapper: make(map[int]grid.Point, size),
	}
}

func parseInput(lines []string) ([]*Node, error) {
	mapper := make(map[string]*Node)
	for _, line := range lines {
		// 5-7,6,2

		parts := strings.FieldsFunc(line, func(r rune) bool { return r == '-' || r == ',' })
		for _, name := range parts {
			id, err := util.Atoi(name)
			if err != nil {
				return nil, fmt.Errorf("line %q: %w", line, err)
			}
			mapper[name] = NewNode(id)
		}
	}

	for _, line := range lines {
		// 5-7,6,2
		parts := strings.FieldsFunc(line, func(r rune) bool { return r == '-' || r == ',' })
		n := mapper[parts[0]]
		for _, name := range parts[1:] {
			n.Connect(mapper[name])
		}
	}

	nodes := slices.Collect(maps.Values(mapper))
	return nodes, nil
}

func findCorners(nodes []*Node) []*Node {
	corners := []*Node{}
	for _, n := range nodes {
		neighbours := n.Neighbours()
		if len(neighbours) == 2 {
			corners = append(corners, n)
		}
	}
	return corners
}
func findFirstCorner(nodes []*Node) *Node {
	for _, n := range nodes {
		neighbours := n.Neighbours()
		if len(neighbours) == 2 {
			return n
		}
	}
	return nil
}

func findNextEdgeNode(n *Node, not *Node) *Node {
	for _, next := range n.Neighbours() {
		if next != not && next.Degree() < 4 {
			return next
		}
	}
	return nil
}

func gridNodeRendered(n *Node) string {
	if n == nil {
		return " nil "
	} else {
		return fmt.Sprintf(" %4d", n.ID())
	}
}

func addToGrid(n *Node, p grid.Point, s *Solution) {
	if !s.grid.In(p) {
		s.grid.Resize(util.MaxInt(s.grid.Width(), p.X), util.MaxInt(s.grid.Height(), p.Y))
	}
	s.grid.Set(p, n)
	n.data = p
	s.mapper[n.ID()] = p
}

// func findPosFromNeighbours(n *Node, neighbours []grid.Point) grid.Point {

// }

func findNodeDataNil(nodes []*Node) *Node {
	for _, n := range nodes {
		if n.data == nil {
			return n
		}
	}
	return nil
}

func countNeighboursNotInGrid(n *Node) int {
	res := 0
	for _, n := range n.Neighbours() {
		if n.data == nil {
			res++
		}
	}
	return res
}

func buildGraph(nodes []*Node) *Solution {

	s := NewSolution(len(nodes))
	g := s.grid
	g.Render = gridNodeRendered

	corner := findFirstCorner(nodes)
	pos := grid.Point{X: 0, Y: 0}
	addToGrid(corner, pos, s)
	last := corner

	for y := 0; ; y++ {
		if y > 0 {
			prev_pos := grid.Point{X: 0, Y: y - 1}
			last = g.Get(prev_pos)
			if last == nil {
				break
			}

			corner := findNodeDataNil(last.Neighbours())
			if corner == nil {
				break
			}
			pos := grid.Point{X: 0, Y: y}
			addToGrid(corner, pos, s)
			last = corner
		}

		for x := 1; g.In(grid.Point{X: x, Y: y}); x++ {

			pos := grid.Point{X: x, Y: y}
			var next *Node
			for _, n := range last.Neighbours() {
				if n.data == nil && countNeighboursNotInGrid(n) < 3 {
					next = n
					break
				}
			}
			if next == nil { // end of grid
				break
			}

			addToGrid(next, pos, s)
			last = next
		}

		fmt.Printf("y=%d\n", y)
		g.Print(os.Stdout)
	}

	return s
}

// SolveFirst reads src and returns part one's answer.
func SolveFirst(src stream.Source) (int, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return 0, err
	}
	nodes, err := parseInput(lines)
	if err != nil {
		return 0, err
	}

	s := buildGraph(nodes)
	fmt.Print("---------------------------------------\n")
	s.grid.Print(os.Stdout)

	return s.grid.GetXY(s.grid.Width()/2, s.grid.Height()/2).id, nil // 1580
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
