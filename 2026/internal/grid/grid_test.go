package grid_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"aoc2026/internal/grid"
	"aoc2026/internal/stream"
)

const sample = "xyz\n...\nxxx\n"

func TestParseFromBothSources(t *testing.T) {
	for name, src := range map[string]stream.Source{
		"string": stream.FromString(sample),
		"named":  stream.FromNamedString("sample", sample),
	} {
		t.Run(name, func(t *testing.T) {
			g, err := grid.ParseDots(src)
			if err != nil {
				t.Fatalf("ParseDots: %v", err)
			}
			if g.Width() != 3 || g.Height() != 3 {
				t.Fatalf("size = %dx%d, want 3x3", g.Width(), g.Height())
			}
			if got := g.String(); got != sample {
				t.Errorf("String() = %q, want %q", got, sample)
			}
		})
	}
}

func TestParsePadsShortRows(t *testing.T) {
	g := grid.FromString("abcd\nx\n", '.')
	if g.Width() != 4 {
		t.Fatalf("width = %d, want 4", g.Width())
	}
	if got, want := g.Row(1), "x..."; got != want {
		t.Errorf("Row(1) = %q, want %q", got, want)
	}
}

func TestParseTrimsBlankEdges(t *testing.T) {
	g := grid.FromString("\n\nab\ncd\n\n", '.')
	if g.Height() != 2 {
		t.Errorf("height = %d, want 2", g.Height())
	}
}

func TestGetSetAndBounds(t *testing.T) {
	g := grid.FromString(sample, '.')

	if got := g.GetXY(0, 0); got != 'x' {
		t.Errorf("GetXY(0,0) = %q, want 'x'", got)
	}
	if got := g.GetXY(2, 0); got != 'z' {
		t.Errorf("GetXY(2,0) = %q, want 'z'", got)
	}

	// Out of bounds reads fall back to the filler, and report false via At.
	if _, ok := g.At(grid.Point{X: -1, Y: 0}); ok {
		t.Error("At(-1,0) reported in-bounds")
	}
	if got := g.GetXY(99, 99); got != '.' {
		t.Errorf("out-of-bounds Get = %q, want the filler '.'", got)
	}

	if !g.SetXY(1, 1, '#') {
		t.Error("SetXY(1,1) reported out of bounds")
	}
	if got := g.GetXY(1, 1); got != '#' {
		t.Errorf("after Set, GetXY(1,1) = %q, want '#'", got)
	}
	// Out of bounds writes are ignored, not panics.
	if g.SetXY(9, 9, '#') {
		t.Error("SetXY(9,9) reported success")
	}
}

func TestRowAndColumn(t *testing.T) {
	g := grid.FromString(sample, '.')
	if got, want := g.Row(0), "xyz"; got != want {
		t.Errorf("Row(0) = %q, want %q", got, want)
	}
	if got, want := g.Column(0), "x.x"; got != want {
		t.Errorf("Column(0) = %q, want %q", got, want)
	}
	if got := g.Row(9); got != "" {
		t.Errorf("Row(9) = %q, want empty", got)
	}
}

func TestFindCountAndMapping(t *testing.T) {
	g := grid.FromString(sample, '.')

	if got := g.Count('x'); got != 4 {
		t.Errorf("Count('x') = %d, want 4", got)
	}
	p, ok := g.Find('y')
	if !ok || p != (grid.Point{X: 1, Y: 0}) {
		t.Errorf("Find('y') = %v, %v; want (1,0), true", p, ok)
	}
	if _, ok := g.Find('Q'); ok {
		t.Error("Find('Q') reported a hit")
	}

	want := []grid.Point{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: 1, Y: 2}, {X: 2, Y: 2}}
	if got := g.FindAll('x'); !reflect.DeepEqual(got, want) {
		t.Errorf("FindAll('x') = %v, want %v", got, want)
	}

	sparse := g.ToMap('.')
	if len(sparse) != 6 {
		t.Errorf("ToMap('.') has %d entries, want 6", len(sparse))
	}
}

func TestModifyInPlace(t *testing.T) {
	g := grid.FromString(sample, '.')
	original := g.Clone()

	if n := g.Replace('x', 'o'); n != 4 {
		t.Errorf("Replace returned %d, want 4", n)
	}
	if got, want := g.Row(2), "ooo"; got != want {
		t.Errorf("Row(2) = %q, want %q", got, want)
	}
	// The clone must be untouched.
	if got, want := original.Row(2), "xxx"; got != want {
		t.Errorf("clone Row(2) = %q, want %q", got, want)
	}

	g.Map(func(p grid.Point, r rune) rune {
		if p.Y == 0 {
			return '#'
		}
		return r
	})
	if got, want := g.Row(0), "###"; got != want {
		t.Errorf("after Map, Row(0) = %q, want %q", got, want)
	}
}

func TestNeighboursClipsAtEdges(t *testing.T) {
	g := grid.FromString(sample, '.')

	corner := g.Neighbours(grid.Point{X: 0, Y: 0}, grid.Orthogonal)
	if len(corner) != 2 {
		t.Errorf("corner has %d orthogonal neighbours, want 2: %v", len(corner), corner)
	}
	middle := g.Neighbours(grid.Point{X: 1, Y: 1}, grid.AllDirections)
	if len(middle) != 8 {
		t.Errorf("centre has %d neighbours, want 8", len(middle))
	}
}

func TestRay(t *testing.T) {
	g := grid.FromString("abcde\n", '.')
	var seen []rune
	g.Ray(grid.Point{X: 0, Y: 0}, grid.East, func(p grid.Point, r rune) bool {
		seen = append(seen, r)
		return r != 'd' // stop once we hit d
	})
	if got, want := string(seen), "bcd"; got != want {
		t.Errorf("Ray collected %q, want %q", got, want)
	}
}

func TestPointHelpers(t *testing.T) {
	p := grid.Point{X: 2, Y: 3}
	if got := p.Add(grid.North); got != (grid.Point{X: 2, Y: 2}) {
		t.Errorf("Add(North) = %v", got)
	}
	if got := p.Sub(grid.Point{X: 1, Y: 1}); got != (grid.Point{X: 1, Y: 2}) {
		t.Errorf("Sub = %v", got)
	}
	if got := p.Scale(2); got != (grid.Point{X: 4, Y: 6}) {
		t.Errorf("Scale = %v", got)
	}
	if got := p.Manhattan(grid.Point{X: 0, Y: 0}); got != 5 {
		t.Errorf("Manhattan = %d, want 5", got)
	}
	if got, want := p.String(), "(2,3)"; got != want {
		t.Errorf("String = %q, want %q", got, want)
	}
}

func TestPrintAndLines(t *testing.T) {
	g := grid.FromString(sample, '.')

	var b strings.Builder
	if err := g.Print(&b); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if b.String() != sample {
		t.Errorf("Print wrote %q, want %q", b.String(), sample)
	}

	want := []string{"xyz", "...", "xxx"}
	if got := g.Lines(); !reflect.DeepEqual(got, want) {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestNewAndFill(t *testing.T) {
	g := grid.New(2, 2, '.')
	if got, want := g.String(), "..\n..\n"; got != want {
		t.Errorf("New = %q, want %q", got, want)
	}
	g.Fill('#')
	if got, want := g.String(), "##\n##\n"; got != want {
		t.Errorf("after Fill = %q, want %q", got, want)
	}
}

// --- rectangles -------------------------------------------------------------

func TestRectNormalisesCorners(t *testing.T) {
	want := grid.RectXY(1, 2, 4, 6)
	// Whichever pair of opposite corners is given, the result is the same.
	cases := map[string]grid.Rectangle{
		"nw, se": grid.Rect(grid.Point{X: 1, Y: 2}, grid.Point{X: 4, Y: 6}),
		"se, nw": grid.Rect(grid.Point{X: 4, Y: 6}, grid.Point{X: 1, Y: 2}),
		"ne, sw": grid.Rect(grid.Point{X: 4, Y: 2}, grid.Point{X: 1, Y: 6}),
		"sw, ne": grid.Rect(grid.Point{X: 1, Y: 6}, grid.Point{X: 4, Y: 2}),
		"canon":  grid.Rectangle{NW: grid.Point{X: 4, Y: 6}, SE: grid.Point{X: 1, Y: 2}}.Canon(),
	}
	for name, got := range cases {
		if got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

// Both corners are inside the rectangle, so a single cell is 1x1, not 0x0.
func TestRectSizeCountsBothCorners(t *testing.T) {
	cases := []struct {
		r          grid.Rectangle
		w, h, area int
		square     bool
	}{
		{grid.RectXY(0, 0, 0, 0), 1, 1, 1, true},
		{grid.RectXY(0, 0, 4, 4), 5, 5, 25, true},
		{grid.RectXY(1, 2, 4, 6), 4, 5, 20, false},
		{grid.RectXY(-2, -2, 2, 2), 5, 5, 25, true},
		{grid.RectWH(grid.Point{X: 3, Y: 3}, 2, 7), 2, 7, 14, false},
	}
	for _, c := range cases {
		if got := c.r.Width(); got != c.w {
			t.Errorf("%v.Width() = %d, want %d", c.r, got, c.w)
		}
		if got := c.r.Height(); got != c.h {
			t.Errorf("%v.Height() = %d, want %d", c.r, got, c.h)
		}
		if got := c.r.Area(); got != c.area {
			t.Errorf("%v.Area() = %d, want %d", c.r, got, c.area)
		}
		if got := c.r.IsSquare(); got != c.square {
			t.Errorf("%v.IsSquare() = %v, want %v", c.r, got, c.square)
		}
	}
}

func TestRectEmpty(t *testing.T) {
	empties := []grid.Rectangle{
		{NW: grid.Point{X: 1, Y: 0}, SE: grid.Point{X: 0, Y: 0}}, // x inverted
		{NW: grid.Point{X: 0, Y: 1}, SE: grid.Point{X: 0, Y: 0}}, // y inverted
		grid.RectWH(grid.Point{X: 2, Y: 2}, 0, 5),
		grid.RectWH(grid.Point{X: 2, Y: 2}, 5, 0),
		grid.RectWH(grid.Point{X: 2, Y: 2}, -1, -1),
		grid.RectXY(0, 0, 2, 2).Expand(-3),
	}
	for _, r := range empties {
		if !r.Empty() {
			t.Errorf("%v: Empty() = false, want true", r)
		}
		if r.Width() != 0 || r.Height() != 0 || r.Area() != 0 {
			t.Errorf("%v: size %dx%d area %d, want all zero", r, r.Width(), r.Height(), r.Area())
		}
		if r.IsSquare() {
			t.Errorf("%v: IsSquare() = true, want false for an empty rectangle", r)
		}
		if r.Contains(grid.Point{X: 2, Y: 2}) {
			t.Errorf("%v: an empty rectangle contains nothing", r)
		}
	}

	// Shrinking an odd-sized rectangle to exactly one cell is not empty.
	if got := grid.RectXY(0, 0, 2, 2).Expand(-1); got.Empty() || got.Area() != 1 {
		t.Errorf("Expand(-1) = %v, want a single cell", got)
	}
}

func TestRectCorners(t *testing.T) {
	r := grid.RectXY(1, 2, 4, 6)
	want := [4]grid.Point{
		{X: 1, Y: 2}, // NW
		{X: 4, Y: 2}, // NE
		{X: 4, Y: 6}, // SE
		{X: 1, Y: 6}, // SW
	}
	if got := r.Corners(); got != want {
		t.Errorf("Corners() = %v, want %v", got, want)
	}
	if got := r.NE(); got != want[1] {
		t.Errorf("NE() = %v, want %v", got, want[1])
	}
	if got := r.SW(); got != want[3] {
		t.Errorf("SW() = %v, want %v", got, want[3])
	}

	// Every corner is inside its own rectangle.
	for _, c := range r.Corners() {
		if !r.Contains(c) {
			t.Errorf("Contains(%v) = false for its own corner", c)
		}
	}

	// A one-cell rectangle has the same point at all four corners.
	one := grid.RectXY(3, 3, 3, 3)
	if got := one.Corners(); got != [4]grid.Point{{X: 3, Y: 3}, {X: 3, Y: 3}, {X: 3, Y: 3}, {X: 3, Y: 3}} {
		t.Errorf("one-cell Corners() = %v", got)
	}
}

func TestRectContains(t *testing.T) {
	r := grid.RectXY(1, 1, 3, 3)
	inside := []grid.Point{{X: 1, Y: 1}, {X: 3, Y: 3}, {X: 2, Y: 2}, {X: 1, Y: 3}, {X: 3, Y: 1}}
	outside := []grid.Point{{X: 0, Y: 1}, {X: 4, Y: 3}, {X: 2, Y: 0}, {X: 2, Y: 4}, {X: 0, Y: 0}}

	for _, p := range inside {
		if !r.Contains(p) {
			t.Errorf("%v.Contains(%v) = false, want true", r, p)
		}
	}
	for _, p := range outside {
		if r.Contains(p) {
			t.Errorf("%v.Contains(%v) = true, want false", r, p)
		}
	}
}

func TestRectContainsRect(t *testing.T) {
	outer := grid.RectXY(0, 0, 9, 9)
	cases := []struct {
		name string
		o    grid.Rectangle
		want bool
	}{
		{"itself", outer, true},
		{"well inside", grid.RectXY(2, 2, 5, 5), true},
		{"flush with a corner", grid.RectXY(0, 0, 1, 1), true},
		{"one past the edge", grid.RectXY(2, 2, 10, 5), false},
		{"wholly outside", grid.RectXY(20, 20, 21, 21), false},
		{"straddling", grid.RectXY(-1, -1, 3, 3), false},
	}
	for _, c := range cases {
		if got := outer.ContainsRect(c.o); got != c.want {
			t.Errorf("%s: ContainsRect(%v) = %v, want %v", c.name, c.o, got, c.want)
		}
	}
}

func TestRectIntersect(t *testing.T) {
	cases := []struct {
		name string
		a, b grid.Rectangle
		want grid.Rectangle
		ok   bool
	}{
		{"overlapping", grid.RectXY(0, 0, 4, 4), grid.RectXY(2, 2, 6, 6), grid.RectXY(2, 2, 4, 4), true},
		{"one inside the other", grid.RectXY(0, 0, 9, 9), grid.RectXY(3, 3, 4, 4), grid.RectXY(3, 3, 4, 4), true},
		{"touching at one cell", grid.RectXY(0, 0, 2, 2), grid.RectXY(2, 2, 4, 4), grid.RectXY(2, 2, 2, 2), true},
		{"side by side", grid.RectXY(0, 0, 2, 2), grid.RectXY(3, 0, 5, 2), grid.Rectangle{}, false},
		{"stacked", grid.RectXY(0, 0, 2, 2), grid.RectXY(0, 3, 2, 5), grid.Rectangle{}, false},
		{"far apart", grid.RectXY(0, 0, 1, 1), grid.RectXY(9, 9, 10, 10), grid.Rectangle{}, false},
	}
	for _, c := range cases {
		got, ok := c.a.Intersect(c.b)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%s: Intersect = %v, %v; want %v, %v", c.name, got, ok, c.want, c.ok)
		}
		// Intersection does not care which way round the operands are.
		rev, revOK := c.b.Intersect(c.a)
		if revOK != ok || rev != got {
			t.Errorf("%s: Intersect is not symmetric: %v,%v vs %v,%v", c.name, got, ok, rev, revOK)
		}
		if got := c.a.Overlaps(c.b); got != c.ok {
			t.Errorf("%s: Overlaps = %v, want %v", c.name, got, c.ok)
		}
	}
}

func TestRectUnion(t *testing.T) {
	a := grid.RectXY(1, 1, 3, 3)
	b := grid.RectXY(5, 0, 6, 8)
	if got, want := a.Union(b), grid.RectXY(1, 0, 6, 8); got != want {
		t.Errorf("Union = %v, want %v", got, want)
	}
	if got, want := b.Union(a), grid.RectXY(1, 0, 6, 8); got != want {
		t.Errorf("Union reversed = %v, want %v", got, want)
	}

	// An empty rectangle contributes nothing.
	empty := grid.RectWH(grid.Point{X: 50, Y: 50}, 0, 0)
	if got := a.Union(empty); got != a {
		t.Errorf("Union with empty = %v, want %v", got, a)
	}
	if got := empty.Union(a); got != a {
		t.Errorf("empty.Union = %v, want %v", got, a)
	}

	// The union always holds both operands.
	if u := a.Union(b); !u.ContainsRect(a) || !u.ContainsRect(b) {
		t.Errorf("Union %v does not contain both %v and %v", u, a, b)
	}
}

func TestRectMoveAndExpand(t *testing.T) {
	r := grid.RectXY(1, 1, 3, 3)
	d := grid.Point{X: 2, Y: -5}

	moved := r.Add(d)
	if want := grid.RectXY(3, -4, 5, -2); moved != want {
		t.Errorf("Add(%v) = %v, want %v", d, moved, want)
	}
	if got := moved.Sub(d); got != r {
		t.Errorf("Add then Sub = %v, want the original %v", got, r)
	}
	// Moving changes where it is, never how big it is.
	if moved.Width() != r.Width() || moved.Height() != r.Height() {
		t.Errorf("Add changed the size: %v vs %v", moved, r)
	}

	if got, want := r.Expand(1), grid.RectXY(0, 0, 4, 4); got != want {
		t.Errorf("Expand(1) = %v, want %v", got, want)
	}
	if got, want := r.Expand(0), r; got != want {
		t.Errorf("Expand(0) = %v, want %v", got, want)
	}
	if got, want := r.Expand(-1), grid.RectXY(2, 2, 2, 2); got != want {
		t.Errorf("Expand(-1) = %v, want %v", got, want)
	}
	// Expanding by n adds n on every side, so 2n to each dimension.
	if got, want := r.Expand(3).Width(), r.Width()+6; got != want {
		t.Errorf("Expand(3).Width() = %d, want %d", got, want)
	}
}

func TestRectEachAndPoints(t *testing.T) {
	r := grid.RectXY(1, 0, 3, 1)
	want := []grid.Point{
		{X: 1, Y: 0}, {X: 2, Y: 0}, {X: 3, Y: 0},
		{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1},
	}
	if got := r.Points(); !reflect.DeepEqual(got, want) {
		t.Errorf("Points() = %v, want %v (reading order)", got, want)
	}
	if got, want := len(r.Points()), r.Area(); got != want {
		t.Errorf("Points() has %d entries, Area() says %d", got, want)
	}

	// An error stops the walk where it happened.
	seen := 0
	stop := errStop("stop")
	err := r.Each(func(grid.Point) error {
		seen++
		if seen == 2 {
			return stop
		}
		return nil
	})
	if err != stop {
		t.Errorf("Each returned %v, want the error fn gave", err)
	}
	if seen != 2 {
		t.Errorf("Each visited %d cells after the error, want 2", seen)
	}

	// An empty rectangle visits nothing at all.
	calls := 0
	_ = grid.RectWH(grid.Point{}, 0, 0).Each(func(grid.Point) error { calls++; return nil })
	if calls != 0 {
		t.Errorf("empty Each called fn %d times, want 0", calls)
	}
}

type errStop string

func (e errStop) Error() string { return string(e) }

func TestBounding(t *testing.T) {
	if _, ok := grid.Bounding(); ok {
		t.Error("Bounding() with no points: ok = true, want false")
	}

	one := grid.Point{X: 4, Y: 7}
	if got, ok := grid.Bounding(one); !ok || got != grid.RectXY(4, 7, 4, 7) {
		t.Errorf("Bounding(one point) = %v, %v", got, ok)
	}

	pts := []grid.Point{{X: 3, Y: 9}, {X: -1, Y: 2}, {X: 5, Y: 4}, {X: 0, Y: -3}}
	got, ok := grid.Bounding(pts...)
	if !ok {
		t.Fatal("Bounding: ok = false")
	}
	if want := grid.RectXY(-1, -3, 5, 9); got != want {
		t.Errorf("Bounding = %v, want %v", got, want)
	}
	for _, p := range pts {
		if !got.Contains(p) {
			t.Errorf("Bounding %v does not contain %v", got, p)
		}
	}
}

func TestRectString(t *testing.T) {
	if got, want := grid.RectXY(1, 2, 4, 6).String(), "[(1,2)-(4,6) 4x5]"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := grid.RectWH(grid.Point{}, 0, 0).String(), "[empty]"; got != want {
		t.Errorf("empty String() = %q, want %q", got, want)
	}
}

// --- grid and rectangle together --------------------------------------------

func TestGridBounds(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')
	b := g.Bounds()
	if want := grid.RectXY(0, 0, 2, 1); b != want {
		t.Errorf("Bounds() = %v, want %v", b, want)
	}
	if b.Width() != g.Width() || b.Height() != g.Height() {
		t.Errorf("Bounds() %v disagrees with the grid's %dx%d", b, g.Width(), g.Height())
	}
	// Bounds and In must agree about every point near the edge.
	for y := -1; y <= g.Height(); y++ {
		for x := -1; x <= g.Width(); x++ {
			p := grid.Point{X: x, Y: y}
			if got, want := b.Contains(p), g.In(p); got != want {
				t.Errorf("Bounds().Contains(%v) = %v, but In = %v", p, got, want)
			}
		}
	}
}

func TestGridClip(t *testing.T) {
	g := grid.FromString("abcde\nfghij\nklmno\n", '.') // 5x3

	if got, ok := g.Clip(grid.RectXY(-2, -2, 1, 1)); !ok || got != grid.RectXY(0, 0, 1, 1) {
		t.Errorf("Clip(overhanging) = %v, %v; want [(0,0)-(1,1)], true", got, ok)
	}
	if got, ok := g.Clip(grid.RectXY(3, 1, 99, 99)); !ok || got != grid.RectXY(3, 1, 4, 2) {
		t.Errorf("Clip(off the far corner) = %v, %v", got, ok)
	}
	if _, ok := g.Clip(grid.RectXY(10, 10, 12, 12)); ok {
		t.Error("Clip(wholly outside): ok = true, want false")
	}
	if got, ok := g.Clip(g.Bounds()); !ok || got != g.Bounds() {
		t.Errorf("Clip(Bounds) = %v, %v; want the bounds back", got, ok)
	}
}

func TestGridEachInAndCountIn(t *testing.T) {
	g := grid.FromString("..#..\n.###.\n..#..\n", '.')

	var got []string
	err := g.EachIn(grid.RectXY(1, 0, 3, 1), func(p grid.Point, v rune) error {
		got = append(got, string(v))
		return nil
	})
	if err != nil {
		t.Fatalf("EachIn: %v", err)
	}
	if want := []string{".", "#", ".", "#", "#", "#"}; !reflect.DeepEqual(got, want) {
		t.Errorf("EachIn visited %v, want %v", got, want)
	}

	// Counting the whole grid agrees with Count.
	if got, want := g.CountIn(g.Bounds(), '#'), g.Count('#'); got != want {
		t.Errorf("CountIn(Bounds) = %d, Count = %d", got, want)
	}
	if got, want := g.CountIn(grid.RectXY(1, 1, 3, 1), '#'), 3; got != want {
		t.Errorf("CountIn(middle row) = %d, want %d", got, want)
	}
	// A rectangle hanging off the edge counts only the cells that exist.
	if got, want := g.CountIn(grid.RectXY(-5, -5, 2, 0), '#'), 1; got != want {
		t.Errorf("CountIn(overhanging) = %d, want %d", got, want)
	}
	if got, want := g.CountIn(grid.RectXY(50, 50, 60, 60), '#'), 0; got != want {
		t.Errorf("CountIn(outside) = %d, want %d", got, want)
	}
}

func TestGridSubGrid(t *testing.T) {
	g := grid.FromString("abcde\nfghij\nklmno\n", '.')

	sub := g.SubGrid(grid.RectXY(1, 1, 3, 2))
	if want := "ghi\nlmn\n"; sub.String() != want {
		t.Errorf("SubGrid = %q, want %q", sub.String(), want)
	}

	// Clipped at the edges rather than padded.
	edge := g.SubGrid(grid.RectXY(3, 2, 99, 99))
	if want := "no\n"; edge.String() != want {
		t.Errorf("SubGrid(overhanging) = %q, want %q", edge.String(), want)
	}

	// Wholly outside gives an empty grid, not a panic.
	none := g.SubGrid(grid.RectXY(20, 20, 25, 25))
	if none.Width() != 0 || none.Height() != 0 {
		t.Errorf("SubGrid(outside) = %dx%d, want 0x0", none.Width(), none.Height())
	}

	// The whole bounds gives the grid back.
	if got := g.SubGrid(g.Bounds()).String(); got != g.String() {
		t.Errorf("SubGrid(Bounds) = %q, want %q", got, g.String())
	}

	// It is a copy: writing to it must not touch the original.
	sub.SetXY(0, 0, 'Z')
	if g.GetXY(1, 1) != 'g' {
		t.Errorf("writing to the subgrid changed the original to %q", g.GetXY(1, 1))
	}
}

// --- cells other than runes -------------------------------------------------

// A grid of ints behaves like any other: the cell type is simply inferred
// from the fill value.
func TestGridOfInts(t *testing.T) {
	g := grid.New(3, 2, 0)
	g.Set(grid.Point{X: 1, Y: 0}, 7)
	g.SetXY(2, 1, 7)

	if v, ok := g.At(grid.Point{X: 1, Y: 0}); !ok || v != 7 {
		t.Errorf("At(1,0) = %d, %v, want 7, true", v, ok)
	}
	// Out of bounds reads give the Filler, which here is the int 0.
	if v := g.Get(grid.Point{X: 9, Y: 9}); v != 0 {
		t.Errorf("Get out of bounds = %d, want 0", v)
	}
	if n := g.Count(7); n != 2 {
		t.Errorf("Count(7) = %d, want 2", n)
	}
	if got := g.FindAll(7); len(got) != 2 || got[0] != (grid.Point{X: 1, Y: 0}) {
		t.Errorf("FindAll(7) = %v", got)
	}
	if n := g.Replace(7, 3); n != 2 || g.Count(3) != 2 {
		t.Errorf("Replace(7,3) changed %d cells, Count(3) = %d", n, g.Count(3))
	}
	// Ints print as numbers, not as code points.
	if got, want := g.String(), "030\n003\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// A grid of structs: comparable, so == based lookups still work.
func TestGridOfStructs(t *testing.T) {
	type cell struct {
		name string
		cost int
	}
	empty := cell{}
	wall := cell{name: "wall", cost: 99}

	g := grid.New(2, 2, empty)
	g.Set(grid.Point{X: 0, Y: 1}, wall)

	if p, ok := g.Find(wall); !ok || p != (grid.Point{X: 0, Y: 1}) {
		t.Errorf("Find(wall) = %v, %v, want (0,1), true", p, ok)
	}
	if n := g.CountFunc(func(c cell) bool { return c.cost > 10 }); n != 1 {
		t.Errorf("CountFunc = %d, want 1", n)
	}
	if m := g.ToMap(empty); len(m) != 1 {
		t.Errorf("ToMap kept %d cells, want 1", len(m))
	}
}

// A grid of pointers, which is how a type that is not comparable gets stored.
func TestGridOfPointers(t *testing.T) {
	type payload struct{ tags []string } // slices make this uncomparable
	a, b := &payload{tags: []string{"a"}}, &payload{}

	g := grid.New[*payload](2, 1, nil)
	g.SetXY(0, 0, a)
	g.SetXY(1, 0, b)

	if p, ok := g.Find(a); !ok || p != (grid.Point{X: 0, Y: 0}) {
		t.Errorf("Find(a) = %v, %v, want (0,0), true", p, ok)
	}
	if g.Get(grid.Point{X: 5, Y: 5}) != nil {
		t.Error("out of bounds read is not the nil Filler")
	}
}

// ParseAs and Convert turn text into cells of another type.
func TestParseAsAndConvert(t *testing.T) {
	digits := grid.FromStringAs("123\n456\n", 0, func(r rune) int { return int(r - '0') })

	if v := digits.Get(grid.Point{X: 2, Y: 1}); v != 6 {
		t.Errorf("Get(2,1) = %d, want 6", v)
	}
	if got, want := digits.RowCells(0), []int{1, 2, 3}; len(got) != 3 || got[0] != want[0] || got[2] != want[2] {
		t.Errorf("RowCells(0) = %v, want %v", got, want)
	}

	// Convert keeps the shape and changes the type.
	doubled := grid.Convert(digits, func(n int) int { return n * 2 })
	if v := doubled.Get(grid.Point{X: 2, Y: 1}); v != 12 {
		t.Errorf("after Convert, Get(2,1) = %d, want 12", v)
	}
	flags := grid.Convert(digits, func(n int) bool { return n%2 == 0 })
	if n := flags.Count(true); n != 3 {
		t.Errorf("%d even digits, want 3", n)
	}
}

// Render decides how a cell prints, whatever its type.
func TestGridRender(t *testing.T) {
	g := grid.New(2, 1, 0)
	g.SetXY(1, 0, 1)
	g.Render = func(n int) string {
		if n == 0 {
			return "."
		}
		return "#"
	}

	if got, want := g.String(), ".#\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := g.Row(0), ".#"; got != want {
		t.Errorf("Row(0) = %q, want %q", got, want)
	}
	// Clone and SubGrid carry the renderer over.
	if got := g.Clone().String(); got != ".#\n" {
		t.Errorf("Clone().String() = %q", got)
	}
}

// Rune grids are unchanged: Row and String still read as the original text.
func TestRuneGridStillPrintsAsText(t *testing.T) {
	var g *grid.Runes = grid.FromString("ab\ncd\n", '.')

	if got, want := g.String(), "ab\ncd\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := g.Row(1), "cd"; got != want {
		t.Errorf("Row(1) = %q, want %q", got, want)
	}
	if got, want := g.Column(0), "ac"; got != want {
		t.Errorf("Column(0) = %q, want %q", got, want)
	}
}

// --- resizing ---------------------------------------------------------------

// Growing keeps what was there and fills the new cells with the Filler.
func TestResizeGrows(t *testing.T) {
	g := grid.FromString("ab\ncd\n", '.')
	g.Resize(4, 3)

	if g.Width() != 4 || g.Height() != 3 {
		t.Fatalf("size = %dx%d, want 4x3", g.Width(), g.Height())
	}
	if got, want := g.String(), "ab..\ncd..\n....\n"; got != want {
		t.Errorf("after growing =\n%qwant\n%q", got, want)
	}
}

// Shrinking drops the rows and columns that fall outside, keeping the
// top-left corner.
func TestResizeShrinks(t *testing.T) {
	g := grid.FromString("abc\ndef\nghi\n", '.')
	g.Resize(2, 2)

	if got, want := g.String(), "ab\nde\n"; got != want {
		t.Errorf("after shrinking =\n%qwant\n%q", got, want)
	}
	if p, ok := g.Find('i'); ok {
		t.Errorf("dropped cell 'i' is still at %v", p)
	}
}

// One dimension may grow while the other shrinks.
func TestResizeBothWays(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')
	g.Resize(2, 4)

	if got, want := g.String(), "ab\nde\n..\n..\n"; got != want {
		t.Errorf("= \n%qwant\n%q", got, want)
	}
}

// New cells take the Filler, whatever the cell type.
func TestResizeUsesTheFiller(t *testing.T) {
	g := grid.New(1, 1, 7)
	g.Resize(2, 2)

	if n := g.Count(7); n != 4 {
		t.Errorf("Count(7) = %d, want 4: new cells should hold the Filler", n)
	}
}

func TestResizeEdges(t *testing.T) {
	// Resizing to the same size changes nothing.
	g := grid.FromString("ab\ncd\n", '.')
	g.Resize(2, 2)
	if got := g.String(); got != "ab\ncd\n" {
		t.Errorf("resize to the same size gave %q", got)
	}

	// Down to nothing, and back out again from empty.
	g.Resize(0, 0)
	if g.Width() != 0 || g.Height() != 0 || g.String() != "" {
		t.Errorf("empty grid = %dx%d %q", g.Width(), g.Height(), g.String())
	}
	g.Resize(2, 1)
	if got := g.String(); got != "..\n" {
		t.Errorf("regrown from empty = %q, want %q", got, "..\n")
	}

	// A negative size is refused rather than silently clamped.
	defer func() {
		if recover() == nil {
			t.Error("Resize(-1, 2) did not panic")
		}
	}()
	g.Resize(-1, 2)
}

// Resized leaves the original alone.
func TestResized(t *testing.T) {
	g := grid.FromString("ab\ncd\n", '.')
	out := g.Resized(3, 2)

	if got, want := out.String(), "ab.\ncd.\n"; got != want {
		t.Errorf("Resized = %q, want %q", got, want)
	}
	if got := g.String(); got != "ab\ncd\n" {
		t.Errorf("the original changed to %q", got)
	}
}

// --- all the values ---------------------------------------------------------

// Values hands back every cell in reading order, duplicates and all.
func TestValues(t *testing.T) {
	g := grid.FromString("ab\ncb\n", '.')

	got := g.Values()
	if want := []rune{'a', 'b', 'c', 'b'}; string(got) != string(want) {
		t.Errorf("Values = %q, want %q", string(got), string(want))
	}
	if len(got) != g.Width()*g.Height() {
		t.Errorf("Values has %d cells, want %d", len(got), g.Width()*g.Height())
	}
}

// It is a copy, not a window onto the grid's own storage.
func TestValuesIsACopy(t *testing.T) {
	g := grid.FromString("ab\ncd\n", '.')

	got := g.Values()
	got[0] = 'z'
	if g.Get(grid.Point{X: 0, Y: 0}) != 'a' {
		t.Error("changing the returned slice changed the grid")
	}

	g.Set(grid.Point{X: 1, Y: 1}, 'z')
	if got[3] == 'z' {
		t.Error("changing the grid changed an earlier Values result")
	}
}

// Cells of any type come out, and an empty grid gives nothing.
func TestValuesOtherTypes(t *testing.T) {
	g := grid.New(2, 2, 3)
	g.SetXY(0, 0, 10)

	sum := 0
	for _, v := range g.Values() {
		sum += v
	}
	if want := 10 + 3 + 3 + 3; sum != want {
		t.Errorf("sum of Values = %d, want %d", sum, want)
	}

	if got := grid.New(0, 0, 0).Values(); got != nil {
		t.Errorf("Values of an empty grid = %v, want nil", got)
	}
}

// --- moving -----------------------------------------------------------------

// Everything shifts by d; what falls off an edge is gone, and what it leaves
// behind is the Filler.
func TestMove(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')

	cases := []struct {
		d    grid.Point
		want string
	}{
		{grid.Point{X: 0, Y: 0}, "abc\ndef\n"},
		{grid.East, ".ab\n.de\n"},
		{grid.West, "bc.\nef.\n"},
		{grid.South, "...\nabc\n"},
		{grid.North, "def\n...\n"},
		{grid.Point{X: 1, Y: 1}, "...\n.ab\n"},
		{grid.Point{X: -1, Y: -1}, "ef.\n...\n"},
		// Further than the grid is wide or tall: nothing is left.
		{grid.Point{X: 9, Y: 0}, "...\n...\n"},
		{grid.Point{X: 0, Y: -5}, "...\n...\n"},
	}

	for _, c := range cases {
		if got := g.Move(c.d).String(); got != c.want {
			t.Errorf("Move(%v) =\n%qwant\n%q", c.d, got, c.want)
		}
	}
}

// The value at p really does end up at p.Add(d).
func TestMoveTakesEachCellToItsNewPoint(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.')
	d := grid.Point{X: 1, Y: -1}
	out := g.Move(d)

	_ = g.Each(func(p grid.Point, v rune) error {
		q := p.Add(d)
		if !out.In(q) {
			return nil // pushed off the edge
		}
		if got := out.Get(q); got != v {
			t.Errorf("%v held %q, after Move(%v) %v holds %q", p, v, d, q, got)
		}
		return nil
	})
}

// Move returns a new grid; the original is untouched, and the size is kept.
func TestMoveLeavesTheOriginalAlone(t *testing.T) {
	g := grid.FromString("ab\ncd\n", '.')
	out := g.Move(grid.East)

	if got := g.String(); got != "ab\ncd\n" {
		t.Errorf("the original changed to %q", got)
	}
	if out.Width() != g.Width() || out.Height() != g.Height() {
		t.Errorf("moved grid is %dx%d, want %dx%d",
			out.Width(), out.Height(), g.Width(), g.Height())
	}
	out.Set(grid.Point{X: 0, Y: 0}, 'z')
	if g.Get(grid.Point{X: 0, Y: 0}) != 'a' {
		t.Error("the two grids share storage")
	}
}

// Cells of any type move, vacated ones take that type's Filler, and the
// renderer carries over.
func TestMoveOtherTypes(t *testing.T) {
	g := grid.New(3, 1, 0)
	g.SetXY(0, 0, 5)
	g.Render = func(n int) string { return fmt.Sprintf("[%d]", n) }

	out := g.MoveXY(1, 0)
	if v := out.GetXY(1, 0); v != 5 {
		t.Errorf("GetXY(1,0) = %d, want 5", v)
	}
	if v := out.GetXY(0, 0); v != 0 {
		t.Errorf("vacated cell = %d, want the Filler 0", v)
	}
	if got, want := out.String(), "[0][5][0]\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// --- flipping ---------------------------------------------------------------

func TestFlipAlongTheVerticalAxis(t *testing.T) {
	g := grid.FromString("abc\ndef\nghi\n", '.')

	if got, want := g.Flip(grid.North).String(), "ghi\ndef\nabc\n"; got != want {
		t.Errorf("Flip(North) =\n%qwant\n%q", got, want)
	}
	// Rows reverse; the order within a row does not.
	if got, want := grid.FromString("ab\ncd\n", '.').Flip(grid.North).String(), "cd\nab\n"; got != want {
		t.Errorf("Flip(North) =\n%qwant\n%q", got, want)
	}
}

func TestFlipAlongTheHorizontalAxis(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')

	if got, want := g.Flip(grid.East).String(), "cba\nfed\n"; got != want {
		t.Errorf("Flip(East) =\n%qwant\n%q", got, want)
	}
}

// The value at (x,y) really does land where the doc says.
func TestFlipsMoveEachCell(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.') // 4x3, not square

	v := g.Flip(grid.North)
	h := g.Flip(grid.East)
	if v.Width() != g.Width() || v.Height() != g.Height() {
		t.Fatalf("Flip changed the size to %dx%d", v.Width(), v.Height())
	}

	_ = g.Each(func(p grid.Point, want rune) error {
		if got := v.Get(grid.Point{X: p.X, Y: g.Height() - 1 - p.Y}); got != want {
			t.Errorf("Flip(North): %v holds %q, want %q", p, got, want)
		}
		if got := h.Get(grid.Point{X: g.Width() - 1 - p.X, Y: p.Y}); got != want {
			t.Errorf("Flip(East): %v holds %q, want %q", p, got, want)
		}
		return nil
	})
}

// The sign of the direction makes no difference: a mirror has no direction.
func TestFlipIgnoresTheSignOfTheAxis(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')

	if n, s := g.Flip(grid.North).String(), g.Flip(grid.South).String(); n != s {
		t.Errorf("Flip(North) = %q but Flip(South) = %q", n, s)
	}
	if e, w := g.Flip(grid.East).String(), g.Flip(grid.West).String(); e != w {
		t.Errorf("Flip(East) = %q but Flip(West) = %q", e, w)
	}
	// Scale does not matter either.
	if got, want := g.Flip(grid.Point{X: 0, Y: -7}).String(), g.Flip(grid.North).String(); got != want {
		t.Errorf("Flip({0,-7}) = %q, want %q", got, want)
	}
}

// A diagonal flips both axes, which is a half turn; the zero Point flips
// nothing.
func TestFlipDiagonalAndZero(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')

	for _, d := range grid.Diagonal {
		got := g.Flip(d).String()
		want := g.RotateClockwise().RotateClockwise().String()
		if got != want {
			t.Errorf("Flip(%v) = %q, want the half turn %q", d, got, want)
		}
	}
	if got, want := g.Flip(grid.Point{}).String(), g.String(); got != want {
		t.Errorf("Flip of nothing = %q, want %q", got, want)
	}
}

// Flipping twice is the identity, and the original is never touched.
func TestFlipsAreTheirOwnInverse(t *testing.T) {
	const src = "abc\ndef\n"
	g := grid.FromString(src, '.')

	if got := g.Flip(grid.North).Flip(grid.North).String(); got != src {
		t.Errorf("flipped vertically twice = %q, want %q", got, src)
	}
	if got := g.Flip(grid.East).Flip(grid.East).String(); got != src {
		t.Errorf("flipped horizontally twice = %q, want %q", got, src)
	}
	if got := g.String(); got != src {
		t.Errorf("the original changed to %q", got)
	}
}

// A flip plus the four rotations gives all eight orientations of a square,
// which is what a task searching for a fit needs.
func TestFlipAndRotationsGiveEightOrientations(t *testing.T) {
	g := grid.FromString("ab\ncd\n", '.')

	seen := map[string]bool{}
	for _, start := range []*grid.Runes{g, g.Flip(grid.North)} {
		cur := start
		for i := 0; i < 4; i++ {
			seen[cur.String()] = true
			cur = cur.RotateClockwise()
		}
	}
	if len(seen) != 8 {
		t.Errorf("%d distinct orientations, want 8: %v", len(seen), seen)
	}
}

// --- rotating ---------------------------------------------------------------

// A quarter turn clockwise: the top row becomes the right-hand column, and a
// w x h grid becomes h x w.
func TestRotateClockwise(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.') // 3 wide, 2 tall
	r := g.RotateClockwise()

	if r.Width() != 2 || r.Height() != 3 {
		t.Fatalf("rotated size = %dx%d, want 2x3", r.Width(), r.Height())
	}
	if got, want := r.String(), "da\neb\nfc\n"; got != want {
		t.Errorf("RotateClockwise =\n%qwant\n%q", got, want)
	}
}

// Each cell lands where a clockwise turn puts it: (x,y) -> (h-1-y, x).
func TestRotateClockwiseMovesEachCell(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.')
	r := g.RotateClockwise()

	_ = g.Each(func(p grid.Point, want rune) error {
		q := grid.Point{X: g.Height() - 1 - p.Y, Y: p.X}
		if got := r.Get(q); got != want {
			t.Errorf("%v held %q; after the turn %v holds %q", p, want, q, got)
		}
		return nil
	})
	// The corners, spelled out: top-left goes to top-right, and the
	// bottom-left corner becomes the new top-left.
	if got := r.GetXY(r.Width()-1, 0); got != 'a' {
		t.Errorf("top-right after the turn = %q, want 'a'", got)
	}
	if got := r.GetXY(0, 0); got != 'i' {
		t.Errorf("top-left after the turn = %q, want 'i'", got)
	}
}

// Four turns come back to where they started, and the original is untouched.
func TestRotateClockwiseFourTimes(t *testing.T) {
	const src = "abc\ndef\n"
	g := grid.FromString(src, '.')

	r := g.RotateClockwise().RotateClockwise().RotateClockwise().RotateClockwise()
	if got := r.String(); got != src {
		t.Errorf("four turns = %q, want %q", got, src)
	}
	if got := g.String(); got != src {
		t.Errorf("the original changed to %q", got)
	}
	// Two turns is a half turn: both axes reversed.
	if got, want := g.RotateClockwise().RotateClockwise().String(), "fed\ncba\n"; got != want {
		t.Errorf("half turn = %q, want %q", got, want)
	}
}

// A half turn is the two flips together, which ties the three apart.
func TestRotateTwiceEqualsBothFlips(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.')

	half := g.RotateClockwise().RotateClockwise().String()
	flips := g.Flip(grid.North).Flip(grid.East).String()
	if half != flips {
		t.Errorf("half turn =\n%qboth flips =\n%q", half, flips)
	}
}

// --- transposing ------------------------------------------------------------

// Rows become columns, and the shape turns with them.
func TestTranspose(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.') // 3 wide, 2 tall
	tr := g.Transpose()

	if tr.Width() != 2 || tr.Height() != 3 {
		t.Fatalf("transposed size = %dx%d, want 2x3", tr.Width(), tr.Height())
	}
	if got, want := tr.String(), "ad\nbe\ncf\n"; got != want {
		t.Errorf("Transpose =\n%qwant\n%q", got, want)
	}
}

// Every cell lands at (y, x).
func TestTransposeMovesEachCell(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.')
	tr := g.Transpose()

	_ = g.Each(func(p grid.Point, want rune) error {
		q := grid.Point{X: p.Y, Y: p.X}
		if got := tr.Get(q); got != want {
			t.Errorf("%v held %q; transposed, %v holds %q", p, want, q, got)
		}
		return nil
	})
}

// Transposing twice is the identity, and the original is untouched.
func TestTransposeTwice(t *testing.T) {
	const src = "abc\ndef\n"
	g := grid.FromString(src, '.')

	if got := g.Transpose().Transpose().String(); got != src {
		t.Errorf("transposed twice = %q, want %q", got, src)
	}
	if got := g.String(); got != src {
		t.Errorf("the original changed to %q", got)
	}
}

// The diagonal mirror is not the half turn that Flip gives for a diagonal:
// that is the whole reason Transpose exists.
func TestTransposeIsNotADiagonalFlip(t *testing.T) {
	g := grid.FromString("abc\ndef\n", '.')

	if g.Transpose().String() == g.Flip(grid.Point{X: 1, Y: 1}).String() {
		t.Error("Transpose and Flip({1,1}) agree; they should not")
	}
}

// A quarter turn is a transpose plus a flip, each way round.
func TestTransposeAndFlipMakeRotations(t *testing.T) {
	g := grid.FromString("abcd\nefgh\nijkl\n", '.')

	if got, want := g.Transpose().Flip(grid.East).String(), g.RotateClockwise().String(); got != want {
		t.Errorf("Transpose+Flip(East) =\n%qwant the clockwise turn\n%q", got, want)
	}
	// The other order gives the anticlockwise turn: three turns clockwise.
	ccw := g.RotateClockwise().RotateClockwise().RotateClockwise().String()
	if got := g.Transpose().Flip(grid.North).String(); got != ccw {
		t.Errorf("Transpose+Flip(North) =\n%qwant the anticlockwise turn\n%q", got, ccw)
	}
}
