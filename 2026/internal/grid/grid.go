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

func Find4Corners(p Point, q Point) []Point {
	width := q.X - p.X
	height := q.Y - p.Y

	return []Point{
		p,
		q,
		{q.X - height, q.Y + width},
		{p.X - height, p.Y + width},
	}
}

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

// --- rectangles -------------------------------------------------------------

// Rectangle is an axis-aligned box named by two opposite corners: NW is the
// top-left, SE the bottom-right. Because y grows downward, NW holds the
// smaller x and y.
//
// Both corners are INSIDE the rectangle. Rect(Point{0,0}, Point{0,0}) is one
// cell wide and one cell tall, and Width is SE.X-NW.X+1. This differs from
// the standard library's image.Rectangle, whose Max corner is excluded, and
// it is the convention that suits puzzles where the corners are themselves
// cells of the grid.
//
// A Rectangle is comparable, so it works as a map key or set member.
type Rectangle struct {
	NW, SE Point
}

// Rect returns the rectangle spanned by two opposite corners. The corners may
// be given in any order: the result always has NW top-left and SE
// bottom-right.
func Rect(a, b Point) Rectangle {
	return Rectangle{
		NW: Point{min(a.X, b.X), min(a.Y, b.Y)},
		SE: Point{max(a.X, b.X), max(a.Y, b.Y)},
	}
}

// RectXY is Rect for loose coordinates.
func RectXY(x0, y0, x1, y1 int) Rectangle {
	return Rect(Point{x0, y0}, Point{x1, y1})
}

// RectWH returns the w x h rectangle whose top-left corner is nw. A w or h of
// zero or less gives an empty rectangle.
func RectWH(nw Point, w, h int) Rectangle {
	if w <= 0 || h <= 0 {
		return Rectangle{NW: nw, SE: Point{nw.X - 1, nw.Y - 1}}
	}
	return Rectangle{NW: nw, SE: Point{nw.X + w - 1, nw.Y + h - 1}}
}

// Bounding returns the smallest rectangle containing every given point, and
// false if no points were given.
func Bounding(points ...Point) (Rectangle, bool) {
	if len(points) == 0 {
		return Rectangle{}, false
	}
	r := Rectangle{NW: points[0], SE: points[0]}
	for _, p := range points[1:] {
		r.NW.X = min(r.NW.X, p.X)
		r.NW.Y = min(r.NW.Y, p.Y)
		r.SE.X = max(r.SE.X, p.X)
		r.SE.Y = max(r.SE.Y, p.Y)
	}
	return r, true
}

// Canon returns r with its corners put the right way round. Use it after
// building a Rectangle as a struct literal; Rect does this for you.
func (r Rectangle) Canon() Rectangle { return Rect(r.NW, r.SE) }

func (r Rectangle) String() string {
	if r.Empty() {
		return "[empty]"
	}
	return fmt.Sprintf("[%s-%s %dx%d]", r.NW, r.SE, r.Width(), r.Height())
}

// Empty reports whether the rectangle holds no cells at all, which happens
// when a corner is the wrong side of its opposite.
func (r Rectangle) Empty() bool { return r.NW.X > r.SE.X || r.NW.Y > r.SE.Y }

// Width is the number of columns the rectangle covers, both corners counted.
func (r Rectangle) Width() int {
	if r.Empty() {
		return 0
	}
	return r.SE.X - r.NW.X + 1
}

// Height is the number of rows the rectangle covers, both corners counted.
func (r Rectangle) Height() int {
	if r.Empty() {
		return 0
	}
	return r.SE.Y - r.NW.Y + 1
}

// Area is the number of cells in the rectangle.
func (r Rectangle) Area() int { return r.Width() * r.Height() }

// IsSquare reports whether the rectangle is as wide as it is tall. An empty
// rectangle is not a square.
func (r Rectangle) IsSquare() bool { return !r.Empty() && r.Width() == r.Height() }

// NE is the top-right corner, SW the bottom-left.
func (r Rectangle) NE() Point { return Point{r.SE.X, r.NW.Y} }

// SW is the bottom-left corner.
func (r Rectangle) SW() Point { return Point{r.NW.X, r.SE.Y} }

// Corners returns the four corners clockwise from the top-left: NW, NE, SE,
// SW. For a one-cell rectangle all four are the same point.
func (r Rectangle) Corners() [4]Point {
	return [4]Point{r.NW, r.NE(), r.SE, r.SW()}
}

// Contains reports whether p lies inside the rectangle, corners included.
func (r Rectangle) Contains(p Point) bool {
	return !r.Empty() &&
		p.X >= r.NW.X && p.X <= r.SE.X &&
		p.Y >= r.NW.Y && p.Y <= r.SE.Y
}

// ContainsRect reports whether o lies wholly inside r. An empty o is
// contained by any non-empty r.
func (r Rectangle) ContainsRect(o Rectangle) bool {
	if r.Empty() {
		return false
	}
	if o.Empty() {
		return true
	}
	return r.Contains(o.NW) && r.Contains(o.SE)
}

// Overlaps reports whether r and o share at least one cell.
func (r Rectangle) Overlaps(o Rectangle) bool {
	_, ok := r.Intersect(o)
	return ok
}

// Intersect returns the rectangle common to r and o, and false when they do
// not overlap.
func (r Rectangle) Intersect(o Rectangle) (Rectangle, bool) {
	if r.Empty() || o.Empty() {
		return Rectangle{}, false
	}
	got := Rectangle{
		NW: Point{max(r.NW.X, o.NW.X), max(r.NW.Y, o.NW.Y)},
		SE: Point{min(r.SE.X, o.SE.X), min(r.SE.Y, o.SE.Y)},
	}
	if got.Empty() {
		return Rectangle{}, false
	}
	return got, true
}

// Union returns the smallest rectangle holding both r and o. Unioning with an
// empty rectangle gives the other one back.
func (r Rectangle) Union(o Rectangle) Rectangle {
	if r.Empty() {
		return o
	}
	if o.Empty() {
		return r
	}
	return Rectangle{
		NW: Point{min(r.NW.X, o.NW.X), min(r.NW.Y, o.NW.Y)},
		SE: Point{max(r.SE.X, o.SE.X), max(r.SE.Y, o.SE.Y)},
	}
}

// Add returns r shifted by d.
func (r Rectangle) Add(d Point) Rectangle {
	return Rectangle{NW: r.NW.Add(d), SE: r.SE.Add(d)}
}

// Sub returns r shifted by -d.
func (r Rectangle) Sub(d Point) Rectangle {
	return Rectangle{NW: r.NW.Sub(d), SE: r.SE.Sub(d)}
}

// Expand grows the rectangle by n cells on every side. A negative n shrinks
// it, possibly to nothing.
func (r Rectangle) Expand(n int) Rectangle {
	return Rectangle{
		NW: Point{r.NW.X - n, r.NW.Y - n},
		SE: Point{r.SE.X + n, r.SE.Y + n},
	}
}

// Each calls fn for every cell in reading order, left to right then top to
// bottom. Returning an error stops the walk and returns it.
func (r Rectangle) Each(fn func(p Point) error) error {
	if r.Empty() {
		return nil
	}
	for y := r.NW.Y; y <= r.SE.Y; y++ {
		for x := r.NW.X; x <= r.SE.X; x++ {
			if err := fn(Point{x, y}); err != nil {
				return err
			}
		}
	}
	return nil
}

// Points returns every cell in reading order.
func (r Rectangle) Points() []Point {
	out := make([]Point, 0, r.Area())
	_ = r.Each(func(p Point) error {
		out = append(out, p)
		return nil
	})
	return out
}

// --- grid and rectangle together --------------------------------------------

// Bounds returns the rectangle covering the whole grid. It is empty when the
// grid has no cells.
func (g *Grid) Bounds() Rectangle { return RectWH(Point{0, 0}, g.w, g.h) }

// Clip returns the part of r that lies inside the grid, and false when none
// of it does.
func (g *Grid) Clip(r Rectangle) (Rectangle, bool) { return g.Bounds().Intersect(r) }

// EachIn calls fn for every cell of r that is inside the grid, in reading
// order. Returning an error stops the walk and returns it.
func (g *Grid) EachIn(r Rectangle, fn func(p Point, v rune) error) error {
	clipped, ok := g.Clip(r)
	if !ok {
		return nil
	}
	return clipped.Each(func(p Point) error {
		return fn(p, g.cells[p.Y*g.w+p.X])
	})
}

// CountIn returns how many cells of r inside the grid hold v.
func (g *Grid) CountIn(r Rectangle, v rune) int {
	n := 0
	_ = g.EachIn(r, func(_ Point, got rune) error {
		if got == v {
			n++
		}
		return nil
	})
	return n
}

// SubGrid returns a copy of the part of the grid covered by r, clipped to the
// grid. The result is a 0x0 grid when r falls entirely outside.
func (g *Grid) SubGrid(r Rectangle) *Grid {
	clipped, ok := g.Clip(r)
	if !ok {
		return New(0, 0, g.Filler)
	}
	out := New(clipped.Width(), clipped.Height(), g.Filler)
	_ = g.EachIn(clipped, func(p Point, v rune) error {
		out.cells[(p.Y-clipped.NW.Y)*out.w+(p.X-clipped.NW.X)] = v
		return nil
	})
	return out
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
