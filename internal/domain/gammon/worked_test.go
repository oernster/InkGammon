package gammon

import (
	"slices"
	"strings"
	"testing"
)

const theStart = opening + " | " + opening

// begun is a turn written as the requirements do: the side to move, the other side and the roll.
func begun(t *testing.T, text string) Turn {
	t.Helper()
	parts := strings.Split(text, " | ")
	p, err := Set(parts[0], parts[1])
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReadRoll(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	return Begin(p, r)
}

func made(t *testing.T, from Turn, text string) Turn {
	t.Helper()
	steps, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	out, err := from.Follow(steps)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return out
}

// worked are the positions of Appendix A.1 by their number, with one turn to each final position.
var worked = map[int]struct {
	at   string
	ends int
	ways []string
}{
	1:  {theStart + " | 3-1", 16, nil},
	2:  {"24x1 13x1 | 22x2 16x2 5x2 | 6-4", 1, []string{"24/18 18/14"}},
	3:  {"24x1 | 11x2 | 6-4", 1, []string{"24/18"}},
	4:  {"24x1 | 11x2 7x2 | 6-4", 1, []string{"24/20"}},
	5:  {"24x1 | 13x2 6x2 | 3-3", 1, []string{"24/21 21/18 18/15"}},
	6:  {"24x1 | 7x2 5x2 | 6-4", 1, []string{NoStep}},
	7:  {"bar2 13x3 6x5 | 13x5 6x2 5x2 4x2 3x2 1x2 | 4-2", 1, []string{"bar/23"}},
	8:  {"bar1 13x2 6x5 | 24x2 13x5 6x3 | 6-4", 2, []string{"bar/21 21/15", "bar/21 13/7"}},
	9:  {"bar1 | 13x5 8x2 6x2 | 6-2", 1, []string{"bar/23"}},
	10: {"bar1 6x5 5x3 | 6x2 5x2 4x2 3x2 2x2 1x2 | 6-6", 1, []string{NoStep}},
	11: {"bar2 13x3 6x5 | 13x5 6x2 5x2 1x2 | 3-3", 4, []string{"bar/22(2) 13/10(2)", "bar/22(2) 13/10 10/7", "bar/22(2) 13/10 6/3", "bar/22(2) 6/3(2)"}},
	12: {"13x1 | 13x2 | 5-1", 1, []string{"13/8 8/7"}},
	13: {"13x1 | 24x2 17x2 13x2 | 5-1", 1, []string{NoStep}},
	14: {"10x1 6x2 | 24x2 20x1 | 5-2", 3, []string{"10/5* 6/4", "10/5* 5/3", "10/8 8/3"}},
	15: {"6x2 4x2 1x1 | 1x2 | 6-4", 2, []string{"6/off 4/off", "6/off 6/2"}},
	16: {"4x2 2x1 | 1x2 | 6-5", 1, []string{"4/off(2)"}},
	17: {"6x1 3x2 | 1x2 | 5-4", 2, []string{"6/1 3/off", "6/2 3/off"}},
	18: {"6x1 5x1 | 24x2 | 6-4", 1, []string{"6/2 5/off"}},
	19: {"8x1 6x2 5x2 | 1x2 | 6-5", 3, []string{"8/2 6/1", "8/2 5/off", "8/3 6/off"}},
	20: {"4x1 3x1 2x1 | 1x2 | 2-1", 5, []string{"4/2 3/2", "4/2 2/1", "3/1 2/1", "3/2 2/off", "4/3 2/off"}},
	21: {"bar1 3x2 | 6x2 5x2 | 3-2", 1, []string{"bar/22 3/1"}},
	22: {"1x1 | 6x5 | 6-5", 1, []string{"1/off"}},
	23: {"3x1 | 6x5 | 3-2", 1, []string{"3/off"}},
	24: {"2x2 | 6x5 | 5-5", 1, []string{"2/off(2)"}},
	25: {"6x1 4x1 | 23x1 1x2 | 4-1", 4, []string{"6/2* 4/3", "6/2* 2/1", "6/5 4/off", "6/5 5/1"}},
	26: {theStart + " | 6-6", 11, nil},
	27: {"bar1 | 13x2 | 2-1", 1, []string{"bar/24 24/22"}},
	28: {"24x1 | 11x2 5x1 | 6-4", 1, []string{"24/18"}},
}

// FR-023 to FR-030.
func TestTheWorkedPositions(t *testing.T) {
	t.Parallel()
	for number, c := range worked {
		turn := begun(t, c.at)
		ends := turn.Ends()
		if len(ends) != c.ends {
			t.Errorf("P-%02d: %d final positions, want %d", number, len(ends), c.ends)
		}
		var want []Position
		for _, way := range c.ways {
			done := made(t, turn, way)
			if !done.Complete() {
				t.Errorf("P-%02d: %s is no complete turn", number, way)
			}
			want = append(want, done.Position())
		}
		for _, e := range ends {
			if c.ways != nil && !slices.Contains(want, e.Position) {
				t.Errorf("P-%02d: there is %s too", number, Text(e.Steps))
			}
			if again, err := turn.Follow(e.Steps); err != nil || !again.Complete() || again.Position() != e.Position {
				t.Errorf("P-%02d: %s does not lead to its end: %v", number, Text(e.Steps), err)
			}
		}
	}
}

// What the worked positions say must not be done: FR-026, FR-027 and P-08, P-18, P-28.
func TestTheStepsThatAreBarred(t *testing.T) {
	t.Parallel()
	for number, steps := range map[int][]string{2: {"13/7", "13/9", "24/20"}, 3: {"24/20"}, 4: {"24/18"}, 8: {"13/7", "bar/19"}, 18: {"6/off", "5/1"}, 28: {"24/20*"}} {
		turn := begun(t, worked[number].at)
		for _, text := range steps {
			step, _ := Read(text)
			if left, err := turn.Follow(step); err == nil || len(left.Made()) != 0 {
				t.Errorf("P-%02d: %s can be made", number, text)
			}
		}
	}
}

// P-23: a game may be won with one die or with two.
func TestAGameWonEarly(t *testing.T) {
	t.Parallel()
	turn := begun(t, worked[23].at)
	for _, way := range []string{"3/off", "3/1 1/off"} {
		if done := made(t, turn, way); !done.Complete() || !done.Position().Won() || done.Next() != nil {
			t.Errorf("%s does not win", way)
		}
	}
	if made(t, turn, "3/1").Complete() {
		t.Error("the turn may end before the game is won")
	}
}

// FR-026: the table A.2.
func TestTheRollsFromTheStart(t *testing.T) {
	t.Parallel()
	for high, row := range [][]int{{42}, {15, 75}, {16, 17, 73}, {14, 18, 17, 52}, {8, 8, 9, 9, 4}, {10, 14, 14, 14, 7, 11}} {
		for low, want := range row {
			r, err := Thrown(low+1, high+1)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(Begin(Start(), r).Ends()); got != want {
				t.Errorf("%s has %d final positions, want %d", r.Text(), got, want)
			}
		}
	}
}

// The table A.5: rolls of 36 that hit a blot so many points away.
func TestHitting(t *testing.T) {
	t.Parallel()
	for i, want := range []int{11, 12, 14, 15, 15, 17, 6, 6, 5, 3, 2, 3, 0, 0, 1, 1, 0, 1, 0, 1, 0, 0, 0} {
		p := Position{Own: Checkers{Off: Each - 1, Points: 1}, Other: Checkers{Off: Each - 1}}
		p.Other[i+2] = 1
		if got := rolls(p, func(e End) bool { return e.Other[Bar] > 0 }); got != want {
			t.Errorf("%d away: %d rolls hit, want %d", i+1, got, want)
		}
	}
}

// rolls is how many of the 36 have an end as wanted.
func rolls(p Position, wanted func(End) bool) (n int) {
	for a := 1; a <= Faces; a++ {
		for b := 1; b <= Faces; b++ {
			r, _ := Thrown(a, b)
			if slices.ContainsFunc(Begin(p, r).Ends(), wanted) {
				n++
			}
		}
	}
	return n
}

// The tables A.6 and A.7: rolls that enter and rolls that bear off the last.
func TestEnteringAndBearingOff(t *testing.T) {
	t.Parallel()
	for shut, want := range [][3]int{{36, 36, 36}, {35, 35, 25}, {32, 32, 16}, {27, 27, 9}, {20, 20, 4}, {11, 11, 1}, {0, 0, 0}} {
		other := Checkers{Off: Each}
		for p := 1; p <= shut; p++ {
			other[p], other[Off] = 2, other[Off]-2
		}
		one := Position{Own: Checkers{Off: Each - 1, Bar: 1}, Other: other}
		two := Position{Own: Checkers{Off: Each - 2, Bar: 2}, Other: other}
		got := [3]int{
			rolls(one, func(e End) bool { return e.Own[Bar] == 0 }),
			rolls(two, func(e End) bool { return e.Own[Bar] < 2 }),
			rolls(two, func(e End) bool { return e.Own[Bar] == 0 }),
		}
		if got != want {
			t.Errorf("%d points closed: %v rolls enter, want %v", shut, got, want)
		}
	}
	for own, want := range map[string]int{"1x1": 36, "1x2": 36, "6x1": 27, "2x2": 26, "3x1 2x1": 25, "5x1 2x1": 19, "4x1 3x1": 17, "6x1 1x1": 15} {
		p, err := Set(own, "1x2")
		if err != nil {
			t.Fatal(err)
		}
		if got := rolls(p, func(e End) bool { return e.Won() }); got != want {
			t.Errorf("%s: %d rolls bear off all, want %d", own, got, want)
		}
	}
}
