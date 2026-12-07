package grid_test

import (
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
