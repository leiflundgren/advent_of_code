// Package grid handles the common AoC input shape: lines of equal-width text
// read as a map from (x, y) to a single character value.
//
//	xyz
//	...
//	xxx
//
// x grows to the right (column), y grows downward (row), with (0,0) at the
// top-left corner of the first line.
package grid

import (
	"fmt"
	"io"
	"strings"

	"aoc2026/internal/stream"
)

// Point is an (x, y) coordinate. It is comparable, so it works directly as a
// map key or set member.
type Point struct {
	X, Y int
}

func (p Point) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

// Add returns p offset by d.
func (p Point) Add(d Point) Point { return Point{p.X + d.X, p.Y + d.Y} }

// Sub returns p minus d.
func (p Point) Sub(d Point) Point { return Point{p.X - d.X, p.Y - d.Y} }

// Scale multiplies both components by n.
func (p Point) Scale(n int) Point { return Point{p.X * n, p.Y * n} }

// Manhattan returns the Manhattan distance between p and q.
func (p Point) Manhattan(q Point) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y)
}

// The four orthogonal directions.
var (
	North = Point{0, -1}
	South = Point{0, 1}
	West  = Point{-1, 0}
	East  = Point{1, 0}

	// Orthogonal is N, E, S, W in clockwise order.
	Orthogonal = []Point{North, East, South, West}
	// Diagonal is NE, SE, SW, NW.
	Diagonal = []Point{{1, -1}, {1, 1}, {-1, 1}, {-1, -1}}
	// AllDirections is the eight surrounding directions.
	AllDirections = append(append([]Point{}, Orthogonal...), Diagonal...)
)

// Grid is a rectangular map of runes. Rows all have the same width; short
// lines in the input are padded with the fill rune at parse time.
type Grid struct {
	cells  []rune // row-major, len == w*h
	w, h   int
	Filler rune // value returned for out-of-bounds reads by Get
}

// --- construction -----------------------------------------------------------

// New returns a w x h grid with every cell set to fill.
func New(w, h int, fill rune) *Grid {
	if w < 0 || h < 0 {
		panic("grid: negative dimensions")
	}
	cells := make([]rune, w*h)
	for i := range cells {
		cells[i] = fill
	}
	return &Grid{cells: cells, w: w, h: h, Filler: fill}
}

// Parse reads a grid from a Source. Blank leading and trailing lines are
// dropped; rows shorter than the widest are padded with fill.
func Parse(src stream.Source, fill rune) (*Grid, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return nil, err
	}
	return FromLines(lines, fill), nil
}

// ParseDots is Parse with a dot as the fill, which suits most puzzles.
func ParseDots(src stream.Source) (*Grid, error) { return Parse(src, '.') }

// FromLines builds a grid from lines already in memory.
func FromLines(lines []string, fill rune) *Grid {
	// Trim leading and trailing blank lines.
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	lines = lines[start:end]

	rows := make([][]rune, len(lines))
	w := 0
	for i, line := range lines {
		rows[i] = []rune(line)
		if len(rows[i]) > w {
			w = len(rows[i])
		}
	}

	g := New(w, len(rows), fill)
	for y, row := range rows {
		for x, r := range row {
			g.cells[y*w+x] = r
		}
	}
	return g
}

// FromString builds a grid from a literal block of text. Convenient in tests.
func FromString(s string, fill rune) *Grid {
	return FromLines(strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), fill)
}

// Clone returns an independent copy.
func (g *Grid) Clone() *Grid {
	cp := &Grid{
		cells:  make([]rune, len(g.cells)),
		w:      g.w,
		h:      g.h,
		Filler: g.Filler,
	}
	copy(cp.cells, g.cells)
	return cp
}

// --- reading ----------------------------------------------------------------

// Width returns the number of columns.
func (g *Grid) Width() int { return g.w }

// Height returns the number of rows.
func (g *Grid) Height() int { return g.h }

// In reports whether p is inside the grid.
func (g *Grid) In(p Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < g.w && p.Y < g.h
}

// At returns the value at p, and false if p is out of bounds.
func (g *Grid) At(p Point) (rune, bool) {
	if !g.In(p) {
		return g.Filler, false
	}
	return g.cells[p.Y*g.w+p.X], true
}

// Get returns the value at p, or the grid's Filler when p is out of bounds.
// Use it when the edges should simply read as empty space.
func (g *Grid) Get(p Point) rune {
	r, _ := g.At(p)
	return r
}

// GetXY is Get for loose coordinates.
func (g *Grid) GetXY(x, y int) rune { return g.Get(Point{x, y}) }

// Row returns row y as a string, or an empty string if y is out of bounds.
func (g *Grid) Row(y int) string {
	if y < 0 || y >= g.h {
		return ""
	}
	return string(g.cells[y*g.w : (y+1)*g.w])
}

// Column returns column x top to bottom, or an empty string if x is out of
// bounds.
func (g *Grid) Column(x int) string {
	if x < 0 || x >= g.w {
		return ""
	}
	out := make([]rune, g.h)
	for y := 0; y < g.h; y++ {
		out[y] = g.cells[y*g.w+x]
	}
	return string(out)
}

// --- writing ----------------------------------------------------------------

// Set writes r at p and reports whether p was inside the grid. Writes outside
// the grid are ignored.
func (g *Grid) Set(p Point, r rune) bool {
	if !g.In(p) {
		return false
	}
	g.cells[p.Y*g.w+p.X] = r
	return true
}

// SetXY is Set for loose coordinates.
func (g *Grid) SetXY(x, y int, r rune) bool { return g.Set(Point{x, y}, r) }

// Fill sets every cell to r.
func (g *Grid) Fill(r rune) {
	for i := range g.cells {
		g.cells[i] = r
	}
}

// Map replaces every cell with fn(point, value), in place.
func (g *Grid) Map(fn func(p Point, r rune) rune) {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			i := y*g.w + x
			g.cells[i] = fn(Point{x, y}, g.cells[i])
		}
	}
}

// Replace swaps every occurrence of from for to and returns how many cells
// changed.
func (g *Grid) Replace(from, to rune) int {
	n := 0
	for i, r := range g.cells {
		if r == from {
			g.cells[i] = to
			n++
		}
	}
	return n
}

// --- searching and walking --------------------------------------------------

// Each calls fn for every cell, in reading order (left to right, top to
// bottom). Returning an error stops the walk and returns it.
func (g *Grid) Each(fn func(p Point, r rune) error) error {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			if err := fn(Point{x, y}, g.cells[y*g.w+x]); err != nil {
				return err
			}
		}
	}
	return nil
}

// Find returns the first position holding r, in reading order.
func (g *Grid) Find(r rune) (Point, bool) {
	for i, c := range g.cells {
		if c == r {
			return Point{i % g.w, i / g.w}, true
		}
	}
	return Point{}, false
}

// FindAll returns every position holding r, in reading order.
func (g *Grid) FindAll(r rune) []Point {
	var out []Point
	for i, c := range g.cells {
		if c == r {
			out = append(out, Point{i % g.w, i / g.w})
		}
	}
	return out
}

// Count returns how many cells hold r.
func (g *Grid) Count(r rune) int {
	n := 0
	for _, c := range g.cells {
		if c == r {
			n++
		}
	}
	return n
}

// Neighbours returns the in-bounds positions reachable from p along dirs.
// Pass grid.Orthogonal for 4-way or grid.AllDirections for 8-way movement.
func (g *Grid) Neighbours(p Point, dirs []Point) []Point {
	out := make([]Point, 0, len(dirs))
	for _, d := range dirs {
		if n := p.Add(d); g.In(n) {
			out = append(out, n)
		}
	}
	return out
}

// Ray walks from p in direction d, calling fn for each in-bounds cell until
// fn returns false or the walk leaves the grid. The starting cell is not
// visited.
func (g *Grid) Ray(p, d Point, fn func(p Point, r rune) bool) {
	for cur := p.Add(d); g.In(cur); cur = cur.Add(d) {
		if !fn(cur, g.Get(cur)) {
			return
		}
	}
}

// ToMap returns the grid as a sparse map, skipping cells equal to skip.
// Pass a rune the grid does not contain to get every cell.
func (g *Grid) ToMap(skip rune) map[Point]rune {
	m := make(map[Point]rune)
	for i, c := range g.cells {
		if c == skip {
			continue
		}
		m[Point{i % g.w, i / g.w}] = c
	}
	return m
}

// --- printing ---------------------------------------------------------------

// String renders the grid as newline separated rows, with a trailing newline.
func (g *Grid) String() string {
	var b strings.Builder
	b.Grow(g.h * (g.w + 1))
	for y := 0; y < g.h; y++ {
		b.WriteString(g.Row(y))
		b.WriteByte('\n')
	}
	return b.String()
}

// Lines returns the grid as one string per row, without newlines.
func (g *Grid) Lines() []string {
	out := make([]string, g.h)
	for y := 0; y < g.h; y++ {
		out[y] = g.Row(y)
	}
	return out
}

// Print writes the grid to w.
func (g *Grid) Print(w io.Writer) error {
	_, err := io.WriteString(w, g.String())
	return err
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
