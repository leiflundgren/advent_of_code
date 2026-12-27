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
	// Part two answers with a coordinate rather than a number, so it is
	// rendered here: the registry deals in text, and "47,30" is the form an
	// answer is pasted in, not Point's own "(47,30)".
	task.RegisterParts("6", "Task 6 (not solved yet)", SolveFirst,
		func(src stream.Source) (string, error) {
			p, err := SolveSecond(src)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%d,%d", p.X, p.Y), nil
		})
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
		if next != not && !next.Placed() && next.Degree() < 4 {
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

	for _, nei := range n.Neighbours() {
		if nei.Placed() {
			dist := p.Manhattan(*nei.pos)
			if dist != 1 {
				fmt.Printf("When adding %d (%d,%d) found neighbour %d in pos (%d,%d)\n", n.id, p.X, p.Y, nei.id, nei.pos.X, nei.pos.Y)
			}
		}
	}

	s.grid.Set(p, n)
	n.Place(p)
	s.mapper[n.ID()] = p
}

// func findPosFromNeighbours(n *Node, neighbours []grid.Point) grid.Point {

// }

func findUnplaced(nodes []*Node) *Node {
	for _, n := range nodes {
		if !n.Placed() {
			return n
		}
	}
	return nil
}

func countNeighboursNotInGrid(n *Node) int {
	res := 0
	for _, n := range n.Neighbours() {
		if !n.Placed() {
			res++
		}
	}
	return res
}

func buildGraph(nodes []*Node) (*Solution, error) {

	s := NewSolution(len(nodes))
	g := s.grid
	g.Render = gridNodeRendered

	corner := findFirstCorner(nodes)

	addToGrid(corner, grid.Point{X: 0, Y: 0}, s)

	// first row
	{
		last := corner
		for x := 1; ; x++ {
			next := findNextEdgeNode(last, nil)
			if next == nil {
				break
			}
			addToGrid(next, grid.Point{X: x, Y: 0}, s)
			last = next
			if last.Degree() == 2 {
				// this was the next corner,
				break
			}
		}
	}

	// fmt.Printf("first line\n")
	// g.Print(os.Stdout)

	g.Resize(g.Width(), g.Width())

	for y := 1; ; y++ {
		for x := 0; ; x++ {
			last := g.GetXY(x, y-1)
			if last == nil {
				break // line above ended
			}

			// lpos, ok := last.Pos()
			// if !ok {
			// 	return nil, fmt.Errorf("node %d has no position on the grid", last.id)
			// }

			next := findUnplaced(last.Neighbours())
			if next == nil {
				fmt.Printf("If pos (%d, %d) Failed to find a next for existing %d (%d,%d) [ ", x, y, last.id, last.pos.X, last.pos.Y)
				for _, n := range last.Neighbours() {
					fmt.Printf(" id: %d (%d,%d)", n.id, n.pos.X, n.pos.Y)
				}
				fmt.Printf("] \n")

				next := findUnplaced(last.Neighbours())
				if next == nil {
					return s, nil
				}
			} else {
				// fmt.Printf("Next from existing %d (%d,%d) --> %d (%d,%d)\n", last.id, last.pos.X, last.pos.Y, next.id, x, y)
			}
			pos := grid.Point{X: x, Y: y}
			// if next == nil {
			// 	for _, n := range last.Neighbours() {
			// 		if !n.Placed() && countNeighboursNotInGrid(n) < 3 {
			// 			next = n
			// 			break
			// 		}
			// 	}
			// }

			// if next == nil { // end of grid
			// 	fmt.Printf("Failed to find next for (%d.%d)", x, y)
			// 	for _, n := range last.Neighbours() {
			// 		if !n.Placed() && countNeighboursNotInGrid(n) < 3 {
			// 			next = n
			// 			break
			// 		}
			// 	}

			// 	break
			// }

			addToGrid(next, pos, s)
		}

		// fmt.Printf("y=%d\n", y)
		// g.Print(os.Stdout)
	}
}

func findNextUsingLastHasOnlyOneFreeDirection(last *Node, lpos grid.Point) *Node {

	possibleDirections := slices.Clone(grid.Orthogonal)

	for _, n := range last.Neighbours() {
		npos, ok := n.Pos()
		if !ok {
			continue
		}
		dir := lpos.Sub(npos)
		if idx := slices.Index(possibleDirections, dir); idx >= 0 {
			possibleDirections = slices.Delete(possibleDirections, idx, idx+1)
			if len(possibleDirections) == 1 {
				return n
			}
		}
	}
	return nil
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

	s, err := buildGraph(nodes)
	if err != nil {
		fmt.Printf("Failed to build graph %e", err)
		return 0, err
	}
	fmt.Print("---------------------------------------\n")
	s.grid.Print(os.Stdout)

	return s.grid.GetXY(s.grid.Width()/2, s.grid.Height()/2).id, nil // 1676
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (*grid.Point, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return nil, err
	}
	nodes, err := parseInput(lines)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Solution has %d nodes. If square that becomes %fx%f\n", len(nodes), math.Sqrt(float64(len(nodes))), math.Sqrt(float64(len(nodes))))

	s, err := buildGraph(nodes)
	if err != nil {
		fmt.Printf("Failed to build graph %e", err)
		return nil, err
	}

	// The light with ID 1 goes at coordinates 47,30.
	// The light with ID 2 goes at coordinates 29,59.
	// The light with ID 3 goes at coordinates 56,35.

	p1 := grid.Point{X: 47, Y: 30}
	p2 := grid.Point{X: 29, Y: 59}
	p3 := grid.Point{X: 56, Y: 35}

	target := map[grid.Point]int{
		p1: 1,
		p2: 2,
		p3: 3,
	}

	// buildGraph laid the board down in whatever orientation its walk happened
	// to take, anchored at (0,0) rather than at the board's real origin. So try
	// each of the eight ways the grid can be laid down, and for each one slide
	// it until the node the first target names sits where that target wants it.
	// If the other two targets then line up as well, the layout is the right
	// one.
	//
	// The rotating and mirroring is done on clones, so s.grid stays as it was.
	// The sliding is kept as an offset vector rather than done with Move: Move
	// keeps the grid's size and drops whatever falls off the edge, and these
	// targets describe a board bigger than the grid, so an actual shift would
	// throw nodes away.
	for _, o := range orientations(s.grid) {
		anchor, ok := locateNode(o.grid, target[p1])
		if !ok {
			continue // this layout has no node 1 at all
		}
		offset := p1.Sub(anchor)

		matched := true
		for p, id := range target {
			n, in := o.grid.At(p.Sub(offset))
			if !in || n == nil || n.ID() != id {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}

		pos, found := locateNode(o.grid, 2026)
		if !found {
			return nil, errors.New("no node with id 2026")
		}
		answer := pos.Add(offset)
		fmt.Printf("matched %s, offset %v, node 2026 at %v\n", o.name, offset, answer)
		return &answer, nil
	}

	return nil, errors.New("no orientation of the grid puts all three targets in place")
}

// orientation is one candidate layout of the grid, carrying the name of the
// operations that produced it so a match can say which one worked.
type orientation struct {
	name string
	grid *grid.Grid[*Node]
}

// orientations returns the eight ways a grid can be laid down: four rotations
// of it, and four of its mirror image. Transpose supplies the mirror. Every
// entry is a fresh grid, so g itself is never modified.
func orientations(g *grid.Grid[*Node]) []orientation {
	out := make([]orientation, 0, 8)
	for _, start := range []orientation{{"as built", g.Clone()}, {"transposed", g.Transpose()}} {
		cur := start
		for turns := 0; turns < 4; turns++ {
			out = append(out, cur)
			cur = orientation{
				name: fmt.Sprintf("%s, %d turns clockwise", start.name, turns+1),
				grid: cur.grid.RotateClockwise(),
			}
		}
	}
	return out
}

// locateNode returns where the node with this id sits on the grid.
func locateNode(g *grid.Grid[*Node], id int) (grid.Point, bool) {
	return g.FindFunc(func(n *Node) bool { return n != nil && n.ID() == id })
}
