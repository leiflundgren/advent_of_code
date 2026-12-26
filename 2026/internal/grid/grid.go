// Package grid handles the common AoC input shape: lines of equal-width text
// read as a map from (x, y) to a cell value. Cells are runes by default, but
// a Grid is generic: it can hold any comparable type.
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

// Grid is a rectangular map of cells holding values of any comparable type:
// runes for the usual character maps, but equally ints, strings, structs or
// pointers to your own nodes. Rows all have the same width; short lines in
// parsed input are padded with the fill value.
//
// T must be comparable because Find, Count, Replace and friends compare
// cells with ==. For a type that is not comparable, store pointers to it.
//
// The cell type is usually inferred, so a character map is still just
// grid.FromString(s, '.'), and *Grid[rune] has the alias Runes.
type Grid[T comparable] struct {
	cells  []T // row-major, len == w*h
	w, h   int
	Filler T // value returned for out-of-bounds reads by Get

	// Render turns one cell into the text String and Row print for it. When
	// nil, runes and strings print as themselves, a fmt.Stringer prints as
	// its String method, and anything else as fmt.Sprint renders it.
	Render func(T) string
}

// Runes is the character map this package began as: the kind of grid Parse,
// ParseDots, FromLines and FromString return.
type Runes = Grid[rune]

// --- construction -----------------------------------------------------------

// New returns a w x h grid with every cell set to fill, which also becomes
// the grid's Filler. The cell type is taken from fill.
func New[T comparable](w, h int, fill T) *Grid[T] {
	if w < 0 || h < 0 {
		panic("grid: negative dimensions")
	}
	cells := make([]T, w*h)
	for i := range cells {
		cells[i] = fill
	}
	return &Grid[T]{cells: cells, w: w, h: h, Filler: fill}
}

// Parse reads a character grid from a Source. Blank leading and trailing
// lines are dropped; rows shorter than the widest are padded with fill.
//
// For cells that are not runes, see ParseAs.
func Parse(src stream.Source, fill rune) (*Grid[rune], error) {
	return ParseAs(src, fill, func(r rune) rune { return r })
}

// ParseDots is Parse with a dot as the fill, which suits most puzzles.
func ParseDots(src stream.Source) (*Grid[rune], error) { return Parse(src, '.') }

// ParseAs reads a grid whose cells are whatever conv makes of each character,
// padding short rows with fill.
//
//	digits, err := grid.ParseAs(src, 0, func(r rune) int { return int(r - '0') })
func ParseAs[T comparable](src stream.Source, fill T, conv func(rune) T) (*Grid[T], error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return nil, err
	}
	return FromLinesAs(lines, fill, conv), nil
}

// FromLines builds a character grid from lines already in memory.
func FromLines(lines []string, fill rune) *Grid[rune] {
	return FromLinesAs(lines, fill, func(r rune) rune { return r })
}

// FromLinesAs is FromLines with conv deciding what each character becomes.
func FromLinesAs[T comparable](lines []string, fill T, conv func(rune) T) *Grid[T] {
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
			g.cells[y*w+x] = conv(r)
		}
	}
	return g
}

// FromString builds a character grid from a literal block of text.
// Convenient in tests.
func FromString(s string, fill rune) *Grid[rune] {
	return FromStringAs(s, fill, func(r rune) rune { return r })
}

// FromStringAs is FromString with conv deciding what each character becomes.
func FromStringAs[T comparable](s string, fill T, conv func(rune) T) *Grid[T] {
	return FromLinesAs(splitLines(s), fill, conv)
}

func splitLines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// Convert returns a new grid of the same shape whose cells are fn applied to
// this one's. Use it to turn a character map into something richer:
//
//	heights := grid.Convert(g, func(r rune) int { return int(r - 'a') })
func Convert[T, U comparable](g *Grid[T], fn func(T) U) *Grid[U] {
	out := New(g.w, g.h, fn(g.Filler))
	for i, c := range g.cells {
		out.cells[i] = fn(c)
	}
	return out
}

// Clone returns an independent copy.
func (g *Grid[T]) Clone() *Grid[T] {
	cp := &Grid[T]{
		cells:  make([]T, len(g.cells)),
		w:      g.w,
		h:      g.h,
		Filler: g.Filler,
		Render: g.Render,
	}
	copy(cp.cells, g.cells)
	return cp
}

// --- reading ----------------------------------------------------------------

// Width returns the number of columns.
func (g *Grid[T]) Width() int { return g.w }

// Height returns the number of rows.
func (g *Grid[T]) Height() int { return g.h }

// In reports whether p is inside the grid.
func (g *Grid[T]) In(p Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < g.w && p.Y < g.h
}

func (g *Grid[T]) FindAllIn(points []Point) []Point {
	find := make([]Point, len(points))
	for _, p := range points {
		if g.In(p) {
			find = append(find, p)
		}
	}
	return find
}

// At returns the value at p, and false if p is out of bounds.
func (g *Grid[T]) At(p Point) (T, bool) {
	if !g.In(p) {
		return g.Filler, false
	}
	return g.cells[p.Y*g.w+p.X], true
}

// Get returns the value at p, or the grid's Filler when p is out of bounds.
// Use it when the edges should simply read as empty space.
func (g *Grid[T]) Get(p Point) T {
	v, _ := g.At(p)
	return v
}

// GetXY is Get for loose coordinates.
func (g *Grid[T]) GetXY(x, y int) T { return g.Get(Point{x, y}) }

// RowCells returns the values in row y, left to right, as a copy. It is empty
// when y is out of bounds.
func (g *Grid[T]) RowCells(y int) []T {
	if y < 0 || y >= g.h {
		return nil
	}
	out := make([]T, g.w)
	copy(out, g.cells[y*g.w:(y+1)*g.w])
	return out
}

// ColumnCells returns the values in column x, top to bottom, as a copy. It is
// empty when x is out of bounds.
func (g *Grid[T]) ColumnCells(x int) []T {
	if x < 0 || x >= g.w {
		return nil
	}
	out := make([]T, g.h)
	for y := 0; y < g.h; y++ {
		out[y] = g.cells[y*g.w+x]
	}
	return out
}

// Values returns every cell in reading order (left to right, top to bottom),
// as a copy: changing it does not change the grid. The result is w*h long,
// duplicates included, and nil for a grid with no cells.
//
//	total := util.Sum(g.Values())
func (g *Grid[T]) Values() []T {
	if len(g.cells) == 0 {
		return nil
	}
	out := make([]T, len(g.cells))
	copy(out, g.cells)
	return out
}

// Row returns row y rendered as text, or an empty string if y is out of
// bounds. For the values themselves, use RowCells.
func (g *Grid[T]) Row(y int) string { return g.render(g.RowCells(y)) }

// Column returns column x rendered as text top to bottom, or an empty string
// if x is out of bounds. For the values themselves, use ColumnCells.
func (g *Grid[T]) Column(x int) string { return g.render(g.ColumnCells(x)) }

// --- writing ----------------------------------------------------------------

// Set writes v at p and reports whether p was inside the grid. Writes outside
// the grid are ignored.
func (g *Grid[T]) Set(p Point, v T) bool {
	if !g.In(p) {
		return false
	}
	g.cells[p.Y*g.w+p.X] = v
	return true
}

// SetXY is Set for loose coordinates.
func (g *Grid[T]) SetXY(x, y int, v T) bool { return g.Set(Point{x, y}, v) }

// Fill sets every cell to v.
func (g *Grid[T]) Fill(v T) {
	for i := range g.cells {
		g.cells[i] = v
	}
}

// Resize changes the grid to w x h in place, keeping every cell that still
// fits at the same (x, y). The grid is anchored at its top-left corner, so
// rows and columns that fall outside the new size are dropped and new cells
// are set to the grid's Filler.
//
// It panics on a negative width or height, as New does.
func (g *Grid[T]) Resize(w, h int) {
	if w < 0 || h < 0 {
		panic("grid: negative dimensions")
	}
	if w == g.w && h == g.h {
		return
	}

	cells := make([]T, w*h)
	for i := range cells {
		cells[i] = g.Filler
	}
	keep := min(w, g.w) // the columns that survive
	for y := 0; y < min(h, g.h); y++ {
		copy(cells[y*w:y*w+keep], g.cells[y*g.w:y*g.w+keep])
	}

	g.cells, g.w, g.h = cells, w, h
}

// Resized returns a copy of the grid at w x h, leaving this one as it was.
func (g *Grid[T]) Resized(w, h int) *Grid[T] {
	cp := g.Clone()
	cp.Resize(w, h)
	return cp
}

// Map replaces every cell with fn(point, value), in place.
func (g *Grid[T]) Map(fn func(p Point, v T) T) {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			i := y*g.w + x
			g.cells[i] = fn(Point{x, y}, g.cells[i])
		}
	}
}

// Replace swaps every occurrence of from for to and returns how many cells
// changed.
func (g *Grid[T]) Replace(from, to T) int {
	n := 0
	for i, v := range g.cells {
		if v == from {
			g.cells[i] = to
			n++
		}
	}
	return n
}

// --- searching and walking --------------------------------------------------

// Each calls fn for every cell, in reading order (left to right, top to
// bottom). Returning an error stops the walk and returns it.
func (g *Grid[T]) Each(fn func(p Point, v T) error) error {
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			if err := fn(Point{x, y}, g.cells[y*g.w+x]); err != nil {
				return err
			}
		}
	}
	return nil
}

// Find returns the first position holding v, in reading order.
func (g *Grid[T]) Find(v T) (Point, bool) {
	for i, c := range g.cells {
		if c == v {
			return Point{i % g.w, i / g.w}, true
		}
	}
	return Point{}, false
}

// FindAll returns every position holding v, in reading order.
func (g *Grid[T]) FindAll(v T) []Point {
	var out []Point
	for i, c := range g.cells {
		if c == v {
			out = append(out, Point{i % g.w, i / g.w})
		}
	}
	return out
}

// FindFunc returns the first position whose value satisfies pred, in reading
// order. Use it when == is not the test you want.
func (g *Grid[T]) FindFunc(pred func(T) bool) (Point, bool) {
	for i, c := range g.cells {
		if pred(c) {
			return Point{i % g.w, i / g.w}, true
		}
	}
	return Point{}, false
}

// Count returns how many cells hold v.
func (g *Grid[T]) Count(v T) int {
	n := 0
	for _, c := range g.cells {
		if c == v {
			n++
		}
	}
	return n
}

// CountFunc returns how many cells satisfy pred.
func (g *Grid[T]) CountFunc(pred func(T) bool) int {
	n := 0
	for _, c := range g.cells {
		if pred(c) {
			n++
		}
	}
	return n
}

// Neighbours returns the in-bounds positions reachable from p along dirs.
// Pass grid.Orthogonal for 4-way or grid.AllDirections for 8-way movement.
func (g *Grid[T]) Neighbours(p Point, dirs []Point) []Point {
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
func (g *Grid[T]) Ray(p, d Point, fn func(p Point, v T) bool) {
	for cur := p.Add(d); g.In(cur); cur = cur.Add(d) {
		if !fn(cur, g.Get(cur)) {
			return
		}
	}
}

// ToMap returns the grid as a sparse map, skipping cells equal to skip.
// Pass a value the grid does not contain to get every cell.
func (g *Grid[T]) ToMap(skip T) map[Point]T {
	m := make(map[Point]T)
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
func (g *Grid[T]) Bounds() Rectangle { return RectWH(Point{0, 0}, g.w, g.h) }

// Clip returns the part of r that lies inside the grid, and false when none
// of it does.
func (g *Grid[T]) Clip(r Rectangle) (Rectangle, bool) { return g.Bounds().Intersect(r) }

// EachIn calls fn for every cell of r that is inside the grid, in reading
// order. Returning an error stops the walk and returns it.
func (g *Grid[T]) EachIn(r Rectangle, fn func(p Point, v T) error) error {
	clipped, ok := g.Clip(r)
	if !ok {
		return nil
	}
	return clipped.Each(func(p Point) error {
		return fn(p, g.cells[p.Y*g.w+p.X])
	})
}

// CountIn returns how many cells of r inside the grid hold v.
func (g *Grid[T]) CountIn(r Rectangle, v T) int {
	n := 0
	_ = g.EachIn(r, func(_ Point, got T) error {
		if got == v {
			n++
		}
		return nil
	})
	return n
}

// SubGrid returns a copy of the part of the grid covered by r, clipped to the
// grid. The result is a 0x0 grid when r falls entirely outside.
func (g *Grid[T]) SubGrid(r Rectangle) *Grid[T] {
	clipped, ok := g.Clip(r)
	if !ok {
		return New(0, 0, g.Filler)
	}
	out := New(clipped.Width(), clipped.Height(), g.Filler)
	out.Render = g.Render
	_ = g.EachIn(clipped, func(p Point, v T) error {
		out.cells[(p.Y-clipped.NW.Y)*out.w+(p.X-clipped.NW.X)] = v
		return nil
	})
	return out
}

// --- printing ---------------------------------------------------------------

// cell renders one value as text: the grid's Render if it has one, otherwise
// a sensible default per type.
func (g *Grid[T]) cell(v T) string {
	if g.Render != nil {
		return g.Render(v)
	}
	switch x := any(v).(type) {
	case rune: // also int32, so a grid of code points prints as characters
		return string(x)
	case byte:
		return string(rune(x))
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprint(v)
	}
}

func (g *Grid[T]) render(cells []T) string {
	var b strings.Builder
	for _, c := range cells {
		b.WriteString(g.cell(c))
	}
	return b.String()
}

// String renders the grid as newline separated rows, with a trailing newline.
// Cells are rendered by Render, or by the default for their type.
func (g *Grid[T]) String() string {
	var b strings.Builder
	b.Grow(g.h * (g.w + 1))
	for y := 0; y < g.h; y++ {
		b.WriteString(g.Row(y))
		b.WriteByte('\n')
	}
	return b.String()
}

// Lines returns the grid as one string per row, without newlines.
func (g *Grid[T]) Lines() []string {
	out := make([]string, g.h)
	for y := 0; y < g.h; y++ {
		out[y] = g.Row(y)
	}
	return out
}

// Print writes the grid to w.
func (g *Grid[T]) Print(w io.Writer) error {
	_, err := io.WriteString(w, g.String())
	return err
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Move returns a copy of the grid with every cell shifted by d: the value at
// p ends up at p.Add(d). The grid keeps its size, so cells pushed off an edge
// are dropped and the cells they vacate hold the Filler.
//
//	g.Move(grid.East)        // everything one column to the right
//	g.Move(grid.Point{X: -2, Y: 1})
//
// To move a rectangle rather than a grid, see Rectangle.Add.
func (g *Grid[T]) Move(d Point) *Grid[T] {
	out := New(g.w, g.h, g.Filler)
	out.Render = g.Render

	for y := 0; y < g.h; y++ {
		ny := y + d.Y
		if ny < 0 || ny >= g.h {
			continue // this whole row lands outside the grid
		}
		for x := 0; x < g.w; x++ {
			nx := x + d.X
			if nx < 0 || nx >= g.w {
				continue
			}
			out.cells[ny*g.w+nx] = g.cells[y*g.w+x]
		}
	}
	return out
}

// MoveXY is Move for loose coordinates.
func (g *Grid[T]) MoveXY(dx, dy int) *Grid[T] { return g.Move(Point{dx, dy}) }

// Flip returns a copy of the grid mirrored along the axis that axis points
// along. Only which components are non-zero matters, not their sign or size,
// so North and South ask for the same flip:
//
//	g.Flip(grid.North)  // or South: rows reversed, (x,y) -> (x, h-1-y)
//	g.Flip(grid.East)   // or West:  columns reversed, (x,y) -> (w-1-x, y)
//
// A diagonal flips both at once, which is the same as a half turn, and the
// zero Point gives an unchanged copy. For the mirror across the diagonal
// itself, which is a different thing, see Transpose.
//
//	ab   North    cd      ab   East    ba
//	cd     ->     ab      cd    ->     dc
func (g *Grid[T]) Flip(axis Point) *Grid[T] {
	flipY := axis.Y != 0
	flipX := axis.X != 0

	out := New(g.w, g.h, g.Filler)
	out.Render = g.Render
	for y := 0; y < g.h; y++ {
		ny := y
		if flipY {
			ny = g.h - 1 - y
		}
		for x := 0; x < g.w; x++ {
			nx := x
			if flipX {
				nx = g.w - 1 - x
			}
			out.cells[ny*g.w+nx] = g.cells[y*g.w+x]
		}
	}
	return out
}

// Transpose returns a copy of the grid mirrored across the main diagonal:
// the value at (x, y) ends up at (y, x), so rows become columns and a w x h
// grid comes back h x w.
//
//	abc      ad
//	def  ->  be
//	         cf
//
// It is the diagonal counterpart of Flip, which mirrors along an axis and
// keeps the grid's shape. A quarter turn is the two together:
// RotateClockwise is Transpose followed by Flip(East).
func (g *Grid[T]) Transpose() *Grid[T] {
	out := New(g.h, g.w, g.Filler)
	out.Render = g.Render
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			out.cells[x*g.h+y] = g.cells[y*g.w+x]
		}
	}
	return out
}

func (g *Grid[T]) RotateClockwise() *Grid[T] {
	out := New(g.Height(), g.Width(), g.Filler)
	out.Render = g.Render
	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			out.SetXY(g.Height()-1-y, x, g.GetXY(x, y))
		}
	}
	return out
}
