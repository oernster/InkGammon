package gammon

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// FR-044: every step back is as it was, a checker hit and one borne off included.
func TestStepsAndBack(t *testing.T) {
	t.Parallel()
	first := begun(t, "13x2 8x3 6x5 4x3 24x2 | 22x1 13x5 8x3 6x5 | 3-3")
	turn := first
	var were []Position
	for _, text := range []string{"6/3*", "13/10", "10/7"} {
		were = append(were, turn.Position())
		turn = made(t, turn, text)
	}
	if turn.Position().Other[Bar] != 1 || turn.Complete() || !slices.Equal(turn.Left(), []int{3}) || Text(turn.Made()) != "6/3* 13/10 10/7" {
		t.Errorf("after three steps: %v", turn)
	}
	if turn.Again().Position() != first.Position() || len(turn.Again().Made()) != 0 {
		t.Error("from the start of the turn it is another")
	}
	for _, was := range slices.Backward(were) {
		if turn = turn.Back(); turn.Position() != was {
			t.Errorf("a step back is %v, was %v", turn.Position(), was)
		}
	}
	if turn.Back().Position() != first.Position() {
		t.Error("before the first step is another turn")
	}
}

// Two different steps from one turn do not touch each other.
func TestATurnIsNeverChanged(t *testing.T) {
	t.Parallel()
	turn := made(t, begun(t, theStart+" | 1-1"), "8/7 7/6")
	one, two := made(t, turn, "6/5"), made(t, turn, "24/23")
	if Text(one.Made()) != "8/7 7/6 6/5" || Text(two.Made()) != "8/7 7/6 24/23" || len(turn.Made()) != 2 {
		t.Errorf("steps are %s and %s", Text(one.Made()), Text(two.Made()))
	}
}

// A checker either die could have taken off uses the larger; what is left takes the next one all the same.
func TestEitherDieTakesItOff(t *testing.T) {
	t.Parallel()
	turn := made(t, begun(t, "5x1 4x2 | 1x2 | 6-5"), "5/off")
	if !slices.Equal(turn.Next(), []Step{{4, Off, false}}) || turn.Complete() {
		t.Errorf("then %v", turn.Next())
	}
	if done := made(t, turn, "4/off"); !done.Complete() || len(done.Left()) != 0 {
		t.Error("both dice are not used")
	}
	// With one still outside nothing goes off.
	turn = made(t, begun(t, "5x1 bar1 | 1x2 | 6-5"), "bar/20")
	if got := turn.Next(); !slices.Equal(got, []Step{{20, 14, false}}) {
		t.Errorf("before all are home: %v", got)
	}
}

// FR-040, FR-041, FR-043, FR-046.
func TestWhatCanBeTapped(t *testing.T) {
	t.Parallel()
	targets := func(turn Turn, from int) string {
		var out []string
		for _, o := range turn.Targets(from) {
			out = append(out, Text(o.Steps))
			if o.Hits() != o.Steps[len(o.Steps)-1].Hit || o.To != o.Steps[len(o.Steps)-1].To {
				t.Errorf("a target ends otherwise: %v", o)
			}
		}
		return strings.Join(out, ", ")
	}
	for _, c := range []struct {
		at      string
		movable []int
		from    int
		targets string
	}{
		{worked[14].at, []int{10, 6}, 10, "10/5*, 10/8"}, // 3 would hit one way alone
		{worked[2].at, []int{24}, 24, "24/18, 24/18 18/14"},
		{"24x1 | 5x1 | 6-4", []int{24}, 24, "24/18, 24/20*"},
		{"24x1 | 2x2 | 6-4", []int{24}, 24, "24/18, 24/20, 24/18 18/14"},
		{"24x1 | 22x2 | 2-2", []int{24}, 24, "24/22, 24/22 22/20, 24/22 22/20 20/18, 24/22 22/20 20/18 18/16"},
		{"6x2 1x1 | 1x2 | 6-4", []int{6}, 6, "6/off, 6/2"},
		{worked[25].at, []int{6, 4}, 6, "6/2*, 6/5"},
		{worked[10].at, nil, Bar, ""},
	} {
		turn := begun(t, c.at)
		if got := turn.Movable(); !slices.Equal(got, c.movable) {
			t.Errorf("%s: %v can move", c.at, got)
		}
		if got := targets(turn, c.from); got != c.targets {
			t.Errorf("%s: %d goes to %s", c.at, c.from, got)
		}
	}
}

func TestAStepThatIsNotAllowed(t *testing.T) {
	t.Parallel()
	turn := begun(t, theStart+" | 6-5")
	left, err := turn.Follow([]Step{{24, 18, false}, {18, 12, false}})
	if !errors.Is(err, ErrStep) || Text(left.Made()) != "24/18" {
		t.Errorf("%v after %s", err, Text(left.Made()))
	}
	if _, err := turn.Step(Step{24, 18, true}); !errors.Is(err, ErrStep) {
		t.Errorf("a hit where nobody stands: %v", err)
	}
}

func TestTexts(t *testing.T) {
	t.Parallel()
	for _, text := range []string{NoStep, "13/7 6/4*", "bar/21 13/11", "13/11(2) 6/4(2)", "6/off(4)", "8/5* 8/5(3)", "2/1 1/off 2/1 1/off"} {
		steps, err := Read(text)
		if err != nil || Text(steps) != text {
			t.Errorf("%q is read as %v, %v", text, steps, err)
		}
	}
	for _, text := range []string{"", " ", "13", "13/", "/7", "13/7 ", "13/7  6/4", "013/7", "+13/7", "13/7*(1)", "13/7(1)", "13/7(0)", "13/7(5)", "13/7(x)", "13/7(2", "13/7 13/7",
		"25/20", "13/0", "13/-1", "a/b", "13/7 6/4 6/3 6/2 6/1", "13/7(99999999999999999999)", "13/7/6", "13/7**", "bar/off/"} {
		if steps, err := Read(text); !errors.Is(err, ErrSteps) {
			t.Errorf("%q is read as %v, %v", text, steps, err)
		}
	}
	for a := 1; a <= Faces; a++ {
		for b := 1; b <= Faces; b++ {
			r, err := Thrown(a, b)
			if again, bad := ReadRoll(r.Text()); err != nil || bad != nil || again != r || r.High < r.Low {
				t.Errorf("%d and %d are %v, read as %v", a, b, r, again)
			}
		}
	}
	for _, text := range []string{"", "4-6", "7-1", "6-0", "6-4 ", "6 4", "64", "é-4"} {
		if r, err := ReadRoll(text); !errors.Is(err, ErrRoll) {
			t.Errorf("%q is read as %v", text, r)
		}
	}
}

// Text from a file is read or refused; it never stops the app.
func FuzzRead(f *testing.F) {
	f.Add("13/11(2) 6/4*")
	f.Add("6-4")
	f.Fuzz(func(t *testing.T, text string) {
		if steps, err := Read(text); err == nil && Text(steps) != text {
			t.Errorf("%q is read as %v", text, steps)
		}
		if r, err := ReadRoll(text); err == nil && r.Text() != text {
			t.Errorf("%q is read as %v", text, r)
		}
		_, _ = ReadCheckers(text)
	})
}
