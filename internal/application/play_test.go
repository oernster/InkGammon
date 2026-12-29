package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

var (
	tap     = kit.On
	errDisk = errors.New("no room")
)

// Which of the lengths are one game and matches to one, three and five points.
const oneGame, toOne, toThree, toFive = 0, 1, 2, 3

// begins is a match of two people after some choices.
func begins(of ...kit.Tap) *sample.Kit {
	k := sample.New()
	k.Chooses(of...)
	return k
}

func does(k *sample.Kit, of ...kit.Tap) *sample.Kit {
	k.Does(of...)
	return k
}

func says(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	if got := k.Table().Said; !strings.Contains(got, want) {
		t.Errorf("the page says %q, not %q", got, want)
	}
}

// under holds what stands under the board.
func under(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	b := k.Table().Board
	if got := b.Note + " " + strings.Join(b.Legend, " "); !strings.Contains(got, want) {
		t.Errorf("under the board stands %q, not %q", got, want)
	}
}

// text holds the last thing done in the match as it is kept.
func text(t *testing.T, k *sample.Kit, want string) {
	t.Helper()
	got := ""
	if moves := k.Last().Moves; len(moves) > 0 {
		got = moves[len(moves)-1].Text
	}
	if got != want {
		t.Errorf("done last: %q, not %q", got, want)
	}
}

func has(t *testing.T, k *sample.Kit, want bool, acts ...gamedesk.Act) {
	t.Helper()
	v := k.Table()
	for _, a := range acts {
		found := slices.Contains(v.Tools, a) ||
			slices.ContainsFunc(v.Buttons, func(b gamedesk.Button) bool { return b.Act == a }) ||
			slices.ContainsFunc(v.Answers, func(b Answer) bool { return b.Act == a })
		if found != want {
			t.Errorf("act %d is on the page: %v", a, found)
		}
	}
}

// signs are the places with a mark of a kind.
func signs(k *sample.Kit, s Sign) (out []int) {
	for _, m := range k.Table().Board.Marks {
		if m.Sign == s {
			out = append(out, m.Point)
		}
	}
	slices.Sort(out)
	return out
}

// goesOn plays the game that is open to its end by taps, each turn the one the plain count likes best.
func goesOn(t *testing.T, k *sample.Kit) *sample.Kit {
	t.Helper()
	mind := opponent.New(judge.Plain{})
	n := len(k.Last().Moves)
	for !k.Last().Over() {
		if m := k.Last().Moves; len(m) > n && len(k.Table().Buttons) > 0 && k.Table().Buttons[0].Act == NextGame {
			return k
		}
		if k.Do(Roll, 0); len(k.Table().Buttons) > 0 && k.Table().Buttons[0].Act == Done {
			k.Do(Done, 0) // no step is possible
			continue
		}
		b := k.Table().Board
		if len(b.Dice) == 0 {
			t.Fatalf("it stands still at %q", k.Table().Said)
		}
		roll, _ := gammon.Thrown(b.Dice[0].Value, b.Dice[1].Value)
		ends := gammon.Begin(b.At.For(b.Acts), roll).Ends()
		i, err := mind.Chooses(opponent.Intermediate, opponent.Task{Ends: ends}, nil)
		if err != nil {
			t.Fatal(err)
		}
		k.Moves(gammon.Text(ends[i].Steps))
	}
	return k
}

// FR-033, FR-040 to FR-046 and FR-005.
func TestStepsAndBack(t *testing.T) {
	t.Parallel()
	k := begins()
	says(t, k, "Each side throws one die")
	k.Rolls(3, 1)
	text(t, k, "opening 3-1")
	says(t, k, "Player 1 threw 3, Player 2 threw 1. Player 1 starts with 3-1.")
	if v := k.Table(); v.Brief != "Player 1 starts with 3-1." || v.Board.Dice[0].Side == v.Board.Dice[1].Side {
		t.Errorf("%q, %+v", v.Brief, v.Board.Dice)
	}
	if got := signs(k, Can); !slices.Equal(got, []int{6, 8, 13, 24}) {
		t.Errorf("%v can move", got)
	}
	k.Do(Point, 8)
	says(t, k, "Tap where the checker goes")
	if got := signs(k, To); !slices.Equal(got, []int{4, 5, 7}) || len(signs(k, Chosen)) != 1 {
		t.Errorf("it goes to %v", got)
	}
	k.Do(Point, 8) // let go of
	if len(signs(k, Chosen)) != 0 {
		t.Error("it is still chosen")
	}
	k.Do(Done, 0) // not complete
	k.Steps("8/5")
	says(t, k, "Player 1 has the 1 left")
	under(t, k, "This turn, 3-1: 8/5")
	has(t, k, true, StepBack)
	has(t, k, false, StartAgain, Done, gamedesk.TryMove)
	k.Restart()
	under(t, k, "8/5")
	k.Steps("6/5")
	says(t, k, "Both dice are used. Tap Done")
	has(t, k, true, Done, StepBack, StartAgain)
	if got := signs(k, Came); !slices.Equal(got, []int{5}) {
		t.Errorf("%v came", got)
	}
	k.Do(StepBack, 0)
	says(t, k, "has the 1 left")
	k.Steps("6/5")
	k.Do(StartAgain, 0)
	k.Do(PlayIt, 0) // there is more than one turn
	says(t, k, "Player 1 threw 3")
	text(t, k, "opening 3-1")
	k.Moves("8/5 6/5")
	text(t, k, "8/5 6/5")
	says(t, k, "Player 2: roll or offer to double.")
	under(t, k, "Last turn: Player 1, 3-1: 8/5 6/5")
	k.Do(Done, 0)
	k.Do(Point, 6)
	text(t, k, "8/5 6/5")
}

// Two steps of one checker by one tap; four of a double.
func TestSeveralSteps(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Rolls(6, 5)
	k.Do(Point, 24)
	k.Do(Point, 13)
	under(t, k, "24/18 18/13")
	k.Do(Done, 0)
	k.Rolls(2, 2)
	k.Steps("13/11")
	says(t, k, "Player 2 has 3 times 2 left")
	k.Steps("13/11 6/4(2)")
	says(t, k, "All four are used")
	k.Do(Done, 0)
	text(t, k, "13/11(2) 6/4(2)")
}

// FR-043 and FR-045: what cannot be is said, with why.
func TestWhyNot(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Rolls(3, 1)
	k.Do(Point, 12)
	if said := k.Table().Said; said == "" || k.Note() == "" {
		t.Error("nothing says why")
	}
	k.Do(Point, 24)
	if k.Note() != "" {
		t.Error("what was said before stays")
	}
	k.Do(Point, 2)
	if k.Note() == "" {
		t.Error("nothing says why it cannot go there")
	}
	// P-02 with other checkers beside: 6-5 where the smaller may not be played first from everywhere.
	k = begins(tap(SetLength, oneGame))
	k.Turn(1, 5, "24/23 23/18")
	k.Turn(1, 3, "8/5 6/5")
	k.Turn(6, 3, "24/18 13/10")
	k.Turn(6, 6, "24/18(2) 8/2(2)")
	k.Turn(4, 2, "8/4 6/4")
	k.Rolls(6, 5)
	k.Do(Point, gammon.Home)
	if v := k.Table(); !strings.Contains(v.Said, "/") || !strings.Contains(v.Board.Legend[0], "13/7 means") {
		t.Errorf("%q over %q", v.Said, v.Board.Legend)
	}
}

// FR-037, FR-047 and FR-048: no step at all, one way alone, a checker on the bar that is picked up by itself.
func TestOnlyOneWay(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, oneGame))
	for _, turn := range []struct {
		one, two int
		text     string
	}{
		{4, 5, "13/8 13/9"}, {4, 5, "13/8 13/9"}, {3, 4, "9/5 8/5"}, {5, 3, "8/3 6/3"}, {2, 5, "13/8 8/6"}, {5, 1, "9/4 4/3"},
		{5, 3, "8/3 6/3"}, {5, 5, "13/8(3) 8/3"}, {4, 4, "8/4(2) 6/2(2)"}, {5, 6, "24/18 8/3"}, {6, 6, "13/7* 13/7 7/1* 7/1"},
	} {
		k.Turn(turn.one, turn.two, turn.text)
	}
	k.Rolls(4, 2)
	says(t, k, "No step: every point of the home board is closed.")
	under(t, k, "has to enter before any other")
	has(t, k, true, Done)
	if k.Table().Board.Live {
		t.Error("the board answers taps where nothing can be done")
	}
	k.Do(Done, 0)
	text(t, k, "no step possible")

	k = begins(tap(SetLength, oneGame))
	k.Turn(1, 6, "8/2 24/23")
	k.Turn(2, 4, "8/4 24/22")
	k.Turn(1, 6, "24/18 23/22")
	k.Turn(2, 4, "6/2 6/4")
	k.Turn(1, 4, "22/18 2/1*")
	k.Rolls(5, 5)
	if got := signs(k, Chosen); !slices.Equal(got, []int{gammon.Bar}) {
		t.Errorf("%v is chosen", got)
	}
	says(t, k, "First enter the checker")
}

// FR-047: where there is one turn alone Play it lays it, still to be confirmed.
func TestPlayIt(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, oneGame))
	k.Turn(3, 1, "8/5 6/5")
	for _, turn := range []struct {
		one, two int
		text     string
	}{{4, 2, "8/4 6/4"}, {5, 3, "8/3 6/3"}, {6, 4, "24/14"}} {
		k.Rolls(turn.one, turn.two)
		steps := strings.Fields(turn.text)
		k.Moves(strings.Join(steps, " "))
	}
	for range 300 {
		k.Do(Roll, 0)
		v := k.Table()
		if slices.ContainsFunc(v.Buttons, func(b gamedesk.Button) bool { return b.Act == PlayIt }) {
			moves := len(k.Last().Moves)
			k.Do(PlayIt, 0)
			has(t, k, true, Done)
			if len(k.Last().Moves) != moves {
				t.Error("it is not left to be confirmed")
			}
			return
		}
		if k.Last().Over() {
			break
		}
		if v.Buttons != nil && v.Buttons[0].Act == Done {
			k.Do(Done, 0)
			continue
		}
		roll, _ := gammon.Thrown(v.Board.Dice[0].Value, v.Board.Dice[1].Value)
		k.Moves(gammon.Text(gammon.Begin(v.Board.At.For(v.Board.Acts), roll).Ends()[0].Steps))
	}
	t.Error("no turn was the only one")
}

// FR-034, FR-035, FR-036 and FR-004: a roll is saved before it shows; one that was not is told to nobody and falls
// the same when it is asked for again.
func TestARollThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Games.Err = errDisk
	k.Rolls(3, 1)
	says(t, k, "could not be written down")
	if v := k.Table(); len(v.Board.Dice) != 0 || strings.Contains(v.Said, "3") || k.Thrown != 2 {
		t.Errorf("%+v, %d thrown", v.Board.Dice, k.Thrown)
	}
	k.Games.Err = nil
	k.Next = []int{6, 6}
	k.Do(Roll, 0)
	text(t, k, "opening 3-1")
	if k.Thrown != 2 {
		t.Errorf("%d dice for one roll", k.Thrown)
	}
	k.Restart()
	k.Do(Roll, 0)
	k.Next = nil
	says(t, k, "Player 1 threw 3")
	k.Steps("8/5")
	k.State.Err = errDisk
	k.Steps("6/5")
	says(t, k, "could not be saved")
	under(t, k, "8/5")
	k.State.Err = nil
	k.Do(Point, 5) // the checker is still chosen
	k.Games.Err = errDisk
	k.Do(Done, 0)
	says(t, k, "could not be saved")
	k.Games.Err = nil
	k.Do(Done, 0)
	text(t, k, "8/5 6/5")
	k.Chooses()
	k.Do(gamedesk.GoHome, 0)
	for _, a := range []gamedesk.Act{Roll, Point, Done} {
		k.Do(a, 0) // with no match open
	}
	if k.Page() != gamedesk.Front {
		t.Error("a tap on nothing leads somewhere")
	}
}

// FR-021 and FR-039: equal opening dice are thrown again at once and stay in the book.
func TestTheBookOfRolls(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Next = []int{4, 4, 5, 5}
	k.Rolls(2, 6)
	k.Moves("24/18 18/16")
	k.Rolls(3, 1)
	does(k, tap(GoTurns, 0))
	v := k.Turns(20, 20)
	if len(v.Rows) != 4 || v.Rows[0].Roll != "4-4" || v.Rows[2].Number != "1" || v.Rows[2].Side != match.Second || v.Rows[3].Steps != "to be played" {
		t.Errorf("%+v", v.Rows)
	}
	if v.Info != "Player 1 against Player 2, game 1" || !v.Taps || v.Rows[2].Back != 1 {
		t.Errorf("%q, %v", v.Info, v.Taps)
	}
	if v = k.Turns(20, 3); v.Pages != 2 || v.Page != 1 || len(v.Rows) != 3 {
		t.Errorf("page %d of %d with %d", v.Page, v.Pages, len(v.Rows))
	}
	does(k, tap(gamedesk.Turn, 0))
	if v = k.Turns(20, 3); len(v.Rows) != 1 {
		t.Errorf("the first page has %d", len(v.Rows))
	}
	k.Restart()
	if k.Page() != TurnsPage {
		t.Error("the page of turns is not back")
	}
	k.Do(LeaveTurns, 0)
	if k.Page() != gamedesk.Play {
		t.Error("it leads elsewhere")
	}
	k.Do(GoTurns, 0)
	k.Games.Kept = nil
	k.Restart()
	if k.Page() != gamedesk.Front {
		t.Error("the turns of no match show")
	}
}
