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

	"github.com/barweiss/go-tuple"
	"golang.org/x/tools/go/ast/edge"
)

func init() {
	task.RegisterParts("6", "Task 6 (not solved yet)", SolveFirst, SolveSecond)
}


// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("not implemented yet")

type Solution struct {
	grid grid.Grid[*Node],
	mapper map[string]grid.Point // pos where name is stored
}

func parseInput(lines []string) ([]*Node, error) {
	mapper := make(map[string]*Node)
	for _, line := range lines {
		// 5-7,6,2

		parts := strings.FieldsFunc(line, func(r rune) bool { return r == '-' || r == ',' })
		for _, name := range parts {
			n := NewNode(name)
			mapper[n.Name()] = n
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

func setData(nodes []*Node, data any) bool {
	for _, n := range nodes {
		n.data = data
	}
	return true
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

// getNodesBetween returns the shortest route from x to y, both ends included,
// or nil when there is no way from one to the other.
func getNodesBetween(x *Node, y *Node) []*Node {
	// Each entry is a node to look at and the route taken to reach it.
	type step = tuple.T2[*Node, []*Node]

	queue := []step{tuple.New2(x, []*Node{x})}
	seen := map[*Node]bool{x: true}

	for len(queue) > 0 {
		n, path := queue[0].Values()
		queue = queue[1:]

		if n == y {
			return path
		}

		for _, next := range n.Neighbours() {
			if seen[next] {
				continue // already reached, by a route no longer than this one
			}
			seen[next] = true
			// Clone, or every route would share one backing array.
			queue = append(queue, tuple.New2(next, append(path, next)))
		}
	}
	return nil
}

func buildGraph(nodes []*Node) bool {
	corners := findCorners(nodes)

	setData(nodes, nil)
	nw := corners[0]
	corners[0].data = grid.Point{X: 0, Y: 0}
	d1 := nw.Distance(corners[1])
	d2 := nw.Distance(corners[2])
	d3 := nw.Distance(corners[3])

	var ne, sw, se *Node
	if d1 == d2 {
		ne = corners[1]
		sw = corners[2]
		se = corners[3]
	} else if d1 == d3 {
		ne = corners[1]
		sw = corners[3]
		se = corners[2]
	} else { // d2 == d3
		ne = corners[2]
		sw = corners[3]
		se = corners[1]
	}
	_ = ne
	_ = sw
	_ = se
	return false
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
		return fmt.Sprintf(" %4s", n.Name())
	}
}

func addToGrid(n *Node, p *grid.Point, s *Solution) {
	if !s.grid.In(p) {
		s.grid.Resize(util.MaxInt(s.grid.Width(), p.X), util.MaxInt(s.grid.Height(), p.Y))
	}
	s.grid.Set(p, n)
	n.data = p
	s.mapper[n.Name()] = p
}

func findPosFromNeighbours(n* Node, neighbours []grid.Point) grid.Point {

}

func buildGraph2(nodes []*Node) *Solution {
	//assume square size at start, can be resized later
	width := math.Sqrt(float64(len(nodes)))

	remaining_nodes := map[*Node] struct{}
	for _,n := range nodes {
		remaining_nodes[n] = {}
	}


	g := grid.New[*Node](int(width), int(width), nil)
	g.Render = gridNodeRendered
	s := Solution {grid:g, mapper: make(map[string]grid.Point, len(nodes))


	corner := findFirstCorner(nodes)
	pos := grid.Point{X: 0, Y: 0}
	addToGrid(corner, pos, s)
	delete(remaining_nodes, corner)

	last := corner
	next := corner.Neighbours()[0]

	dirs := []grid.Point{grid.East, grid.South, grid.West, grid.North}
	turn := 0
	dir := dirs[turn]
	edges := make(*Node, g.Width()*g.Height())

	for { // all edges
		pos = pos.Add(dir)
		addToGrid(next, pos, s)
		edges = slices.Insert(edges, len(edges), next)
		delete(remaining_nodes, next)


		if next.Degree() == 2 { // next corder, change dir
			// at a corner:
			turn = (turn + 1) % len(dirs)
			dir = dirs[turn]
		}

		n0 := findNextEdgeNode(next, last)
		if n0 == nil || n0 == corner {
			break
		}
		last = next
		next = n0
	}

	edges2 := make(*Node, g.Width()*g.Height())
	for _ int, n_known *Node := range edges {
		if n_known == nil {
			continue
		}

		known_is_edge = n_known.Degree() == 3

		for _, n *Node := range n_known.Neighnours() {

			n_pos := make([]grid.Point, 4)
			known := 0
			for _, nb := range n.Neighbours() {
				n_pos[known] = s.mapper[nb.Name()]
				if n_pos != nil {
					known++
				}
			}
			
			n_pos = npos[:known]
			n_point = findPosFromNeighbours(n, npos)
			if n_point != nil {
				addToGrid(n, n_point, s)
			}
		}
	}


	return g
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

	g := buildGraph2(nodes)
	g.Print(os.Stdout)
	_ = g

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
