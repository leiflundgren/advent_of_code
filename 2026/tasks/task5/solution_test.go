package task5

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// sample is the small input from the puzzle description.
//const sample = ``

// chain feeds a display through one operand after another, starting from the
// empty display, the way SolveSecond does. ApplyOperand takes the display as
// text and hands it back as a number, so each step is converted on the way in.
func chain(t *testing.T, ops []string) int {
	t.Helper()

	display := "" // nothing on the display yet
	got := 0
	for i, op := range ops {
		n, err := ApplyOperand(display, op)
		if err != nil {
			t.Fatalf("step %d, ApplyOperand(%q, %q): %v", i+1, display, op, err)
		}
		got = n
		display = strconv.Itoa(n)
	}
	return got
}

// The sequences from the puzzle, with what the display reads at the end.
var sequences = []struct {
	want int
	ops  []string
}{
	{0, nil}, // empty input: nothing pressed, nothing shown
	{1, []string{"[9]", "[oct]", "[bksp]"}},
	{2, []string{"[9]", "[/2]", "[/2]"}},
	{4, []string{"[9]", "[/2]"}},
	{5, []string{"[9]", "[oct]", "[/2]"}},
	{8, []string{"[9]", "[*9]", "[bksp]"}},
	{9, []string{"[9]"}},
	{11, []string{"[9]", "[oct]"}},
	{13, []string{"[9]", "[oct]", "[oct]"}},
	{36, []string{"[9]", "[/2]", "[*9]"}},
	{40, []string{"[9]", "[*9]", "[/2]"}},
	{49, []string{"[9]", "[9]", "[/2]"}},
	{81, []string{"[9]", "[*9]"}},
	{89, []string{"[9]", "[*9]", "[1->9]"}},
	{99, []string{"[9]", "[9]"}},
	{119, []string{"[9]", "[oct]", "[9]"}},
	{121, []string{"[9]", "[*9]", "[oct]"}},
	{143, []string{"[9]", "[9]", "[oct]"}},
	{729, []string{"[9]", "[*9]", "[*9]"}},
	{819, []string{"[9]", "[*9]", "[9]"}},
	{891, []string{"[9]", "[9]", "[*9]"}},
	{999, []string{"[9]", "[9]", "[9]"}},
}

func TestApplyOperandSequences(t *testing.T) {
	for _, s := range sequences {
		name := strings.Join(s.ops, "")
		if name == "" {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			if got := chain(t, s.ops); got != s.want {
				t.Errorf("%s = %d, want %d", name, got, s.want)
			}
		})
	}
}

// The same answers taken one key at a time, so a failure names the operand
// that is wrong instead of the sequence that happened to contain it.
func TestApplyOperandSingleStep(t *testing.T) {
	cases := []struct {
		display string
		op      string
		want    int
	}{
		// A bare number is a digit key: it is appended to the display.
		{"", "[9]", 9},
		{"9", "[9]", 99},
		{"99", "[9]", 999},
		{"11", "[9]", 119},
		{"81", "[9]", 819},

		// Multiply.
		{"9", "[*9]", 81},
		{"81", "[*9]", 729},
		{"4", "[*9]", 36},
		{"99", "[*9]", 891},

		// Divide, rounding down.
		{"9", "[/2]", 4},
		{"4", "[/2]", 2},
		{"11", "[/2]", 5},
		{"81", "[/2]", 40},
		{"99", "[/2]", 49},

		// Reread the display as octal: the digits are kept, the value changes.
		{"9", "[oct]", 11},
		{"11", "[oct]", 13},
		{"81", "[oct]", 121},
		{"99", "[oct]", 143},

		// Backspace drops the last digit.
		{"11", "[bksp]", 1},
		{"81", "[bksp]", 8},

		// Substitution rewrites every matching digit.
		{"81", "[1->9]", 89},
	}

	for _, c := range cases {
		t.Run(c.display+c.op, func(t *testing.T) {
			got, err := ApplyOperand(c.display, c.op)
			if err != nil {
				t.Fatalf("ApplyOperand(%q, %q): %v", c.display, c.op, err)
			}
			if got != c.want {
				t.Errorf("ApplyOperand(%q, %q) = %d, want %d", c.display, c.op, got, c.want)
			}
		})
	}
}

// Cases the sequences above do not reach, but the real input does.
func TestApplyOperandOtherOperands(t *testing.T) {
	cases := []struct {
		display string
		op      string
		want    int
	}{
		{"4", "[4]", 44},
		{"9", "[*5]", 45},
		{"0", "[0->6]", 6},
		{"101", "[0->6]", 161}, // every match, not just the first
		{"81", "[1->9]", 89},   // repeated here as the input uses it
		{"123", "[9->9]", 123}, // a substitution that changes nothing
		{"7", "[bksp]", 0},     // the last digit standing alone
		{"9", "[oct]", 11},     // single digit below 8 is unchanged in octal
		{"7", "[oct]", 7},      //
		{"1", "[/2]", 0},       // rounds down to nothing
	}

	for _, c := range cases {
		t.Run(c.display+c.op, func(t *testing.T) {
			got, err := ApplyOperand(c.display, c.op)
			if err != nil {
				t.Fatalf("ApplyOperand(%q, %q): %v", c.display, c.op, err)
			}
			if got != c.want {
				t.Errorf("ApplyOperand(%q, %q) = %d, want %d", c.display, c.op, got, c.want)
			}
		})
	}
}

// Every operand in the real input must be one ApplyOperand recognises. This
// says nothing about the day's answer; it only catches a key the parser has
// never been shown.
func TestApplyOperandUnderstandsRealInput(t *testing.T) {
	const path = "input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("no %s yet: %v", path, err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		t.Skipf("%s is empty", path)
	}

	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		for _, op := range strings.Fields(line) {
			if seen[op] {
				continue
			}
			seen[op] = true
			if _, err := ApplyOperand("12", op); err != nil {
				t.Errorf("ApplyOperand(%q, %q): %v", "12", op, err)
			}
		}
	}
	t.Logf("%s: %d distinct operands", path, len(seen))
}

// func TestSolveFirstSample(t *testing.T) {

// 	got, err := SolveFirst(stream.FromString(sample))
// 	if err != nil {
// 		t.Fatalf("SolveFirst: %v", err)
// 	}
// 	if want := 0; got != want {
// 		t.Errorf("SolveFirst(sample) = %d, want %d", got, want)
// 	}
// }

// func TestSolveSecondSample(t *testing.T) {
// 	t.Skip("task 5 part 2 not implemented yet")

// 	got, err := SolveSecond(stream.FromString(sample))
// 	if err != nil {
// 		t.Fatalf("SolveSecond: %v", err)
// 	}
// 	if want := 0; got != want {
// 		t.Errorf("SolveSecond(sample) = %d, want %d", got, want)
// 	}
// }
