package task5

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"aoc2026/internal/stream"
)

// sample is the small input from the puzzle description.
//const sample = ``

// chain feeds a display through one operand after another, starting from the
// empty display, the way SolveSecond does. ApplyOperand takes the display as
// text and hands it back as a number, so each step is converted on the way in.
func chain(t *testing.T, ops []string) int {
	t.Helper()

	display := 0 // nothing on the display yet
	got := 0
	for i, op := range ops {
		n, err := ApplyOperand(display, op)
		if err != nil {
			t.Fatalf("step %d, ApplyOperand(%d, %q): %v", i+1, display, op, err)
		}
		got = n
		display = (n)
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
		display int
		op      string
		want    int
	}{
		// A bare number is a digit key: it is appended to the display.
		{0, "[9]", 9},
		{9, "[9]", 99},
		{99, "[9]", 999},
		{11, "[9]", 119},
		{81, "[9]", 819},

		// Multiply.
		{9, "[*9]", 81},
		{81, "[*9]", 729},
		{4, "[*9]", 36},
		{99, "[*9]", 891},

		// Divide, rounding down.
		{9, "[/2]", 4},
		{4, "[/2]", 2},
		{11, "[/2]", 5},
		{81, "[/2]", 40},
		{99, "[/2]", 49},

		// Reread the display as octal: the digits are kept, the value changes.
		{9, "[oct]", 11},
		{11, "[oct]", 13},
		{81, "[oct]", 121},
		{99, "[oct]", 143},

		// Backspace drops the last digit.
		{11, "[bksp]", 1},
		{81, "[bksp]", 8},

		// Substitution rewrites every matching digit.
		{81, "[1->9]", 89},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("%d%s", c.display, c.op), func(t *testing.T) {
			got, err := ApplyOperand(c.display, c.op)
			if err != nil {
				t.Fatalf("ApplyOperand(%d, %q): %v", c.display, c.op, err)
			}
			if got != c.want {
				t.Errorf("ApplyOperand(%d, %q) = %d, want %d", c.display, c.op, got, c.want)
			}
		})
	}
}

// Cases the sequences above do not reach, but the real input does.
func TestApplyOperandOtherOperands(t *testing.T) {
	cases := []struct {
		display int
		op      string
		want    int
	}{
		{4, "[4]", 44},
		{9, "[*5]", 45},
		{0, "[0->6]", 6},
		{101, "[0->6]", 161}, // every match, not just the first
		{81, "[1->9]", 89},   // repeated here as the input uses it
		{123, "[9->9]", 123}, // a substitution that changes nothing
		{7, "[bksp]", 0},     // the last digit standing alone
		{9, "[oct]", 11},     // single digit below 8 is unchanged in octal
		{7, "[oct]", 7},      //
		{1, "[/2]", 0},       // rounds down to nothing
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("%d%s", c.display, c.op), func(t *testing.T) {
			got, err := ApplyOperand(c.display, c.op)
			if err != nil {
				t.Fatalf("ApplyOperand(%d, %q): %v", c.display, c.op, err)
			}
			if got != c.want {
				t.Errorf("ApplyOperand(%d, %q) = %d, want %d", c.display, c.op, got, c.want)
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
			if _, err := ApplyOperand(12, op); err != nil {
				t.Errorf("ApplyOperand(%d, %q): %v", 12, op, err)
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

func TestSplitOperands(t *testing.T) {
	cases := []struct {
		name string
		line string
		want []string
	}{
		{"spaced", "[*9] [oct] [1->9]", []string{"[*9]", "[oct]", "[1->9]"}},
		{"not spaced", "[*9][oct][1->9]", []string{"[*9]", "[oct]", "[1->9]"}},
		{"one key", "[9]", []string{"[9]"}},
		{"rubbish between keys", "x [9] , [oct]!", []string{"[9]", "[oct]"}},
		{"nothing at all", "", nil},
		{"no keys", "nothing here", nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SplitOperands(c.line)
			if !slices.Equal(got, c.want) {
				t.Errorf("SplitOperands(%q) = %q, want %q", c.line, got, c.want)
			}
		})
	}
}

// keys is a small set to enumerate over, short enough to count by hand.
var keys = []string{"[9]", "[*9]", "[oct]"}

func TestEnumerateOperandsCount(t *testing.T) {
	// Every length from 0 to n, so the count is 1 + k + k^2 + ... + k^n.
	for n, want := range []int{1, 4, 13, 40, 121} {
		got := EnumerateOperands(keys, n)
		if len(got) != want {
			t.Errorf("EnumerateOperands(3 keys, %d): %d sequences, want %d", n, len(got), want)
		}
		for _, seq := range got {
			if len(seq) > n {
				t.Fatalf("EnumerateOperands(3 keys, %d) gave a sequence of %d", n, len(seq))
			}
		}
	}
}

// Shortest first, so a search for the fewest key presses can stop at its first
// hit. Nothing may follow a sequence longer than itself.
func TestEnumerateOperandsAreShortestFirst(t *testing.T) {
	last := 0
	for i, seq := range EnumerateOperands(keys, 3) {
		if len(seq) < last {
			t.Fatalf("sequence %d has length %d after one of length %d", i, len(seq), last)
		}
		last = len(seq)
	}
	if last != 3 {
		t.Errorf("longest sequence has length %d, want 3", last)
	}
}

func TestEnumerateOperandsEdges(t *testing.T) {
	// No keys pressed is one sequence, not none: it is the empty input.
	if got := EnumerateOperands(keys, 0); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("EnumerateOperands(keys, 0) = %q, want one empty sequence", got)
	}
	// With no keys to press, the empty sequence is all there is.
	if got := EnumerateOperands(nil, 3); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("EnumerateOperands(no keys, 3) = %q, want one empty sequence", got)
	}
	if got := EnumerateOperands(nil, 0); len(got) != 1 {
		t.Errorf("EnumerateOperands(no keys, 0) = %q, want one empty sequence", got)
	}
	// Fewer than nothing: not even the empty sequence.
	if got := EnumerateOperands(keys, -1); got != nil {
		t.Errorf("EnumerateOperands(keys, -1) = %q, want none", got)
	}
}

// Every sequence must be different, and together they must be all of them.
func TestEnumerateOperandsAreDistinct(t *testing.T) {
	all := EnumerateOperands(keys, 3)

	seen := map[string]bool{}
	for _, seq := range all {
		// The keys are bracketed, so joining them cannot run two into one.
		k := strings.Join(seq, "")
		if seen[k] {
			t.Errorf("sequence %q came out twice", k)
		}
		seen[k] = true
	}
	if len(seen) != len(all) {
		t.Errorf("%d distinct sequences out of %d", len(seen), len(all))
	}
	// Spot-check both ends.
	if first := strings.Join(all[0], ""); first != "" {
		t.Errorf("first sequence = %q, want the empty one", first)
	}
	if last := strings.Join(all[len(all)-1], ""); last != "[oct][oct][oct]" {
		t.Errorf("last sequence = %s, want [oct][oct][oct]", last)
	}
}

// EnumerateOperands must hand back independent slices, not the one buffer
// EachOperandSequence reuses.
func TestEnumerateOperandsSlicesAreIndependent(t *testing.T) {
	all := EnumerateOperands(keys, 2)
	// all[0] is the empty sequence; the single keys start at 1.
	all[1][0] = "[tampered]"
	if all[2][0] == "[tampered]" {
		t.Error("sequences share backing memory")
	}
}

func TestEachOperandSequenceStopsEarly(t *testing.T) {
	stop := errTest("enough")
	count := 0
	err := EachOperandSequence(keys, 4, func(seq []string) error {
		count++
		if count == 5 {
			return stop
		}
		return nil
	})
	if err != stop {
		t.Errorf("EachOperandSequence returned %v, want %v", err, stop)
	}
	if count != 5 {
		t.Errorf("fn ran %d times, want 5", count)
	}
}

// The sequences the puzzle gives must all turn up in the enumeration, and
// applying each one must give the value the puzzle states. This is what ties
// the enumerator to ApplyOperand.
func TestEnumerationReachesTheSampleAnswers(t *testing.T) {
	var ops []string
	for _, s := range sequences {
		for _, op := range s.ops {
			if !slices.Contains(ops, op) {
				ops = append(ops, op)
			}
		}
	}

	// value of a sequence, by pressing its keys in turn from an empty display
	value := func(seq []string) (int, error) {
		display := 0
		for _, op := range seq {
			n, err := ApplyOperand(display, op)
			if err != nil {
				return 0, err
			}
			display = n
		}
		return display, nil
	}

	for _, s := range sequences {
		n := len(s.ops)
		found := false
		err := EachOperandSequence(ops, n, func(seq []string) error {
			if !slices.Equal(seq, s.ops) {
				return nil
			}
			found = true
			got, err := value(seq)
			if err != nil {
				return err
			}
			if got != s.want {
				t.Errorf("%s = %d, want %d", strings.Join(seq, ""), got, s.want)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("EachOperandSequence: %v", err)
		}
		if !found {
			t.Errorf("enumeration of length %d never produced %s", n, strings.Join(s.ops, ""))
		}
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

// The worked example: six buttons, at most three presses, 22 distinct numbers
// adding up to 4268.
const microwaveSample = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestSolveFirstPuzzleSample(t *testing.T) {
	got, err := SolveFirst(stream.FromString(microwaveSample + "\n"))
	if err != nil {
		t.Fatalf("SolveFirst: %v", err)
	}
	if want := 4268; got != want {
		t.Errorf("SolveFirst(sample) = %d, want %d", got, want)
	}
}

// The numbers themselves, not just their total: a wrong set can still add up.
func TestSolveFirstSampleReachesExactlyTheseNumbers(t *testing.T) {
	want := []int{
		0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40, 49, 81, 89, 99,
		119, 121, 143, 729, 819, 891, 999,
	}

	buttons := SplitOperands(microwaveSample)
	seen := map[int]bool{}
	for _, presses := range EnumerateOperands(buttons, 3) {
		n, err := ApplyOperands(presses)
		if err != nil {
			t.Fatalf("ApplyOperands(%q): %v", presses, err)
		}
		seen[n] = true
	}

	var got []int
	for n := range seen {
		got = append(got, n)
	}
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("reachable numbers =\n %v\nwant\n %v", got, want)
	}
}

// Button behaviours stated in the puzzle that the sample sequences never show.
func TestApplyOperandPuzzleRules(t *testing.T) {
	cases := []struct {
		display int
		op      string
		want    int
	}{
		// "If the displayed value was 0, it is replaced with A instead."
		{0, "[3]", 3},
		{3, "[3]", 33},
		// A multi-digit key appends all of its digits.
		{3, "[11]", 311},
		{0, "[11]", 11},
		// Multiplying nothing leaves nothing.
		{0, "[*11]", 0},
		{123, "[*11]", 1353},
		// Division rounds down, twice over.
		{118, "[/7]", 16},
		{16, "[/7]", 2},
		// Substitution replaces every instance, including on a display of 0.
		{101, "[1->8]", 808},
		{0, "[0->8]", 8},
		// Octal keeps the digits and changes the value.
		{123, "[oct]", 173},
		{173, "[oct]", 255},
		// Backspace bottoms out at 0 and stays there.
		{26, "[bksp]", 2},
		{2, "[bksp]", 0},
		{0, "[bksp]", 0},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("%d%s", c.display, c.op), func(t *testing.T) {
			got, err := ApplyOperand(c.display, c.op)
			if err != nil {
				t.Fatalf("ApplyOperand(%d, %q): %v", c.display, c.op, err)
			}
			if got != c.want {
				t.Errorf("ApplyOperand(%d, %q) = %d, want %d", c.display, c.op, got, c.want)
			}
		})
	}
}
