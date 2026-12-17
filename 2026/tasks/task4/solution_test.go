package task4

import (
	"math/rand"
	"os"
	"strings"
	"testing"

	"aoc2026/internal/stream"
)

// The barcodes from the puzzle description, with the fewest instructions each
// needs. An instruction sequence is repeated until the barcode is long enough
// and then cut off, so a sequence of length p works exactly when every pair of
// positions p apart agrees. A '?' is illegible and matches any colour.
var samples = []struct {
	name    string
	barcode string
	want    int
}{
	{
		// "rgb" repeats to rgbrgbrgbr; the trailing "gb" is cut off.
		name:    "exact repeat",
		barcode: "rgbrgbrgbr",
		want:    3,
	},
	{
		// "orv" would work, but "vr" produces vrv and costs one less.
		name:    "wildcard lets a shorter sequence through",
		barcode: "?rv",
		want:    2,
	},
	{
		// e.g. "ovyvo", producing ovyvoovy.
		name:    "five",
		barcode: "o??v???y",
		want:    5,
	},
	{
		// e.g. "bvbg", producing bvbgbvbg.
		name:    "four",
		barcode: "??bg?v??",
		want:    4,
	},
	{
		// "b" produces bbbbbbbb.
		name:    "one legible colour",
		barcode: "??b?????",
		want:    1,
	},
	{
		// Any single instruction will do.
		name:    "fully illegible",
		barcode: "???",
		want:    1,
	},
}

// SolveFirst is given one barcode at a time here, so each sample's own cost is
// checked rather than only the total.
func TestSolveFirstSamples(t *testing.T) {
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			got, err := SolveFirst(stream.FromString(s.barcode + "\n"))
			if err != nil {
				t.Fatalf("SolveFirst(%q): %v", s.barcode, err)
			}
			if got != s.want {
				t.Errorf("SolveFirst(%q) = %d, want %d", s.barcode, got, s.want)
			}
		})
	}
}

// All the sample barcodes together. The day's answer adds up what each barcode
// costs: 3 + 2 + 5 + 4 + 1 + 1.
func TestSolveFirstSampleList(t *testing.T) {
	var lines []string
	want := 0
	for _, s := range samples {
		lines = append(lines, s.barcode)
		want += s.want
	}
	input := strings.Join(lines, "\n") + "\n"

	got, err := SolveFirst(stream.FromString(input))
	if err != nil {
		t.Fatalf("SolveFirst(all samples): %v", err)
	}
	if got != want {
		t.Errorf("SolveFirst(all samples) = %d, want %d", got, want)
	}
}

// Edge cases the description implies but does not spell out.
func TestSolveFirstEdges(t *testing.T) {
	cases := []struct {
		name    string
		barcode string
		want    int
	}{
		{"single colour", "r", 1},
		{"single wildcard", "?", 1},
		{"two of the same", "rr", 1},
		{"two different", "rv", 2},
		{"no repeat possible", "rgbvyo", 6},
		{"period two", "rvrvrv", 2},
		// A wildcard in the middle does not break the period.
		{"wildcard inside a period", "rv?vrv", 2},
		// The last repeat may be cut off part-way through.
		{"cut off mid-sequence", "rgbrg", 3},
		// Every position is p apart from itself only, so a long enough
		// sequence always works: the cost never exceeds the length.
		{"all different", "rogybv", 6},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := SolveFirst(stream.FromString(c.barcode + "\n"))
			if err != nil {
				t.Fatalf("SolveFirst(%q): %v", c.barcode, err)
			}
			if got != c.want {
				t.Errorf("SolveFirst(%q) = %d, want %d", c.barcode, got, c.want)
			}
		})
	}
}

// bruteCost is the rule stated plainly: try every sequence length from 1 up,
// and take the first one where no two positions that length apart disagree.
// Slow and obvious, which is the point — it is the yardstick, not the answer.
func bruteCost(barcode string) int {
	n := len(barcode)
	if n == 0 {
		return 0
	}
	for p := 1; p <= n; p++ {
		ok := true
		for i := 0; i < n && ok; i++ {
			for j := i + p; j < n; j += p {
				a, b := barcode[i], barcode[j]
				if a != '?' && b != '?' && a != b {
					ok = false
					break
				}
			}
		}
		if ok {
			return p
		}
	}
	return n
}

func TestBruteCostMatchesTheDescription(t *testing.T) {
	for _, s := range samples {
		if got := bruteCost(s.barcode); got != s.want {
			t.Errorf("bruteCost(%q) = %d, want %d", s.barcode, got, s.want)
		}
	}
}

// Random barcodes, checked against the slow rule. This is what catches a fast
// solution that is right on the samples and wrong on a shape they miss.
func TestSolveFirstMatchesBruteForce(t *testing.T) {
	const colours = "roygbv"
	rng := rand.New(rand.NewSource(4))

	for i := 0; i < 300; i++ {
		n := 1 + rng.Intn(14)
		b := make([]byte, n)
		for j := range b {
			// Plenty of wildcards, since they are where the rule bites.
			if rng.Intn(3) == 0 {
				b[j] = '?'
			} else {
				b[j] = colours[rng.Intn(len(colours))]
			}
		}
		barcode := string(b)

		got, err := SolveFirst(stream.FromString(barcode + "\n"))
		if err != nil {
			t.Fatalf("SolveFirst(%q): %v", barcode, err)
		}
		if want := bruteCost(barcode); got != want {
			t.Fatalf("SolveFirst(%q) = %d, want %d", barcode, got, want)
		}
	}
}

func TestSolveFirstRealInput(t *testing.T) {
	const path = "input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("no %s yet: %v", path, err)
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		t.Skipf("%s is empty", path)
	}
	lines := strings.Split(text, "\n")

	got, err := SolveFirst(stream.FromFile(path))
	if err != nil {
		t.Fatalf("SolveFirst(%s): %v", path, err)
	}
	// Every barcode costs at least one instruction and never more than its
	// own length, so the total is boxed in.
	low, high := len(lines), 0
	for _, l := range lines {
		high += len(strings.TrimSpace(l))
	}
	if got < low || got > high {
		t.Errorf("SolveFirst(%s) = %d, want between %d and %d", path, got, low, high)
	}
	t.Logf("%s: %d barcodes, answer %d", path, len(lines), got)
}

var samples2 = []struct {
	name    string
	barcode string
	want    int
}{
	{
		// second task
		name:    "second task",
		barcode: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r",
		want:    16,
	},
}

// Part two is not described yet, so there is nothing to assert against.
func TestSolveSecondSample(t *testing.T) {
	for _, s := range samples2 {
		t.Run(s.name, func(t *testing.T) {
			got, err := SolveSecond(stream.FromString(s.barcode))
			if err != nil {
				t.Fatalf("SolveSecond: %v", err)
			}
			if got != s.want {
				t.Errorf("SolveSecond =\n%s\ngot %d squares, want %d", s.barcode, got, s.want)
			}
		})
	}
}
