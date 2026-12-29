package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/opponent"
)

// four is a match with four turns made.
func four() *sample.Kit {
	k := begins()
	k.Turn(3, 1, "8/5 6/5")
	k.Turn(6, 4, "24/14")
	k.Turn(5, 5, "13/3(2)")
	k.Turn(2, 1, "13/11 6/5")
	return k
}

// FR-074 to FR-077.
func TestBackToTheRoll(t *testing.T) {
	t.Parallel()
	k := four()
	does(k, tap(GoTurns, 0), tap(BackTo, 2))
	says(t, k, "Player 2 asks to go back to their 6-4. Player 1?")
	under(t, k, "Back to 6-4. After it come 5-5 and 2-1 again.")
	under(t, k, "Taking back never changes the dice.")
	writes := k.Games.Writes
	k.Do(gamedesk.No, 0)
	if k.Games.Writes != writes {
		t.Error("a refusal is written down")
	}
	k.Do(gamedesk.TakeBack, 0)
	under(t, k, "Back to 2-1.")
	k.Do(gamedesk.No, 0)
	does(k, tap(BackTo, 3))
	under(t, k, "After it comes 2-1 again.")
	does(k, tap(gamedesk.No, 0), tap(BackTo, 2), tap(gamedesk.Yes, 0))
	text(t, k, "back to turn 2")
	says(t, k, "Player 2 has 6-4")
	has(t, k, false, Double)
	thrown := k.Thrown
	k.Restart()
	k.Moves("24/18 13/9")
	for _, again := range []struct{ roll, turn string }{{"5-5", "13/3(2)"}, {"2-1", "13/10"}} {
		says(t, k, "this turn has its "+again.roll+" from before.")
		does(k, tap(GoTurns, 0))
		if rows := k.Turns(20, 20).Rows; rows[len(rows)-1].Steps != "from before a turn was taken back, comes again" {
			t.Errorf("%+v", rows)
		}
		does(k, tap(LeaveTurns, 0), tap(Roll, 0))
		text(t, k, again.roll)
		k.Steps(again.turn)
		k.Do(Done, 0)
	}
	if k.Thrown != thrown {
		t.Errorf("%d dice for rolls there were", k.Thrown-thrown)
	}
	k.Do(Roll, 0)
	if k.Thrown != thrown+2 {
		t.Error("a new turn has no new dice")
	}
}

// FR-078 and FR-074: not past the cube; a turn there is none of; one that cannot be saved.
func TestNotPastTheCube(t *testing.T) {
	t.Parallel()
	k := four()
	does(k, tap(Double, 0), tap(Take, 0))
	has(t, k, false, gamedesk.TakeBack)
	k.Do(gamedesk.TakeBack, 0)
	k.Do(BackTo, 1)
	says(t, k, "Player 1: roll the dice.")
	k = four()
	k.Do(BackTo, 9)
	says(t, k, "Player 1: roll or offer to double.")
	does(k, tap(gamedesk.TakeBack, 0))
	k.Games.Err = errDisk
	k.Do(gamedesk.Yes, 0)
	says(t, k, "could not be saved")
	k.Games.Err = nil
	does(k, tap(Stop, 0), tap(gamedesk.Yes, 0), tap(gamedesk.TakeBack, 0))
	says(t, k, "The match was stopped.")

	// Of very many rolls only the number is told.
	k = begins(tap(SetLength, oneGame))
	k.Turn(3, 1, "8/5 6/5")
	for range 14 {
		k.Do(Roll, 0)
		v := k.Table()
		if v.Buttons != nil && v.Buttons[0].Act == Done {
			k.Do(Done, 0)
			continue
		}
		roll, _ := gammon.Thrown(v.Board.Dice[0].Value, v.Board.Dice[1].Value)
		k.Moves(gammon.Text(gammon.Begin(v.Board.At.For(v.Board.Acts), roll).Ends()[0].Steps))
	}
	k.Do(BackTo, 1)
	under(t, k, "After it come the same 14 rolls again.")
}

// The computer always agrees; its own turns are not gone back to.
func TestTheComputerAgrees(t *testing.T) {
	t.Parallel()
	k := against(opponent.Beginner)
	k.Turn(3, 1, "8/5 6/5")
	k.Thinks()
	k.Thinks()
	if n := len(k.Last().Moves); n != 4 {
		t.Fatalf("%d things done: %s", n, k.Text())
	}
	does(k, tap(BackTo, 2)) // the computer's
	says(t, k, "Player 1: roll")
	k.Do(gamedesk.TakeBack, 0)
	text(t, k, "back to turn 1")
	says(t, k, "Player 1 threw 3")
}

// FR-080 and FR-081.
func TestTryingATurn(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Turn(3, 1, "8/5 6/5")
	k.Rolls(6, 4)
	writes := k.Games.Writes
	k.Do(gamedesk.TryMove, 0)
	says(t, k, "Trying: the match itself stands still.")
	has(t, k, true, gamedesk.LeaveTrying)
	has(t, k, false, gamedesk.PlayTried)
	k.Do(gamedesk.PlayTried, 0) // nothing is tried yet
	k.Steps("24/18")
	has(t, k, true, StepBack)
	k.Do(Point, 13)
	if len(signs(k, Chosen)) != 1 {
		t.Error("nothing is chosen")
	}
	k.Do(Point, 9)
	has(t, k, true, gamedesk.PlayTried)
	for _, another := range []string{"24/14", "8/2 6/2", "13/7 13/9"} {
		k.Steps(another)
	}
	k.Do(StartAgain, 0)
	k.Steps("13/9 13/7") // where one of them ends
	v := k.Table()
	if len(v.Tries) != 3 || !strings.Contains(v.Tries[1].Steps, "8/2 6/2") || !v.Tries[2].On || v.Tries[2].Pips != "Player 1: 163 pips" {
		t.Errorf("%+v", v.Tries)
	}
	if !strings.HasPrefix(v.Tries[1].Single, "Your single checkers: ") || k.TriedWith() != "Tried with 6-4:" {
		t.Errorf("%+v, %q", v.Tries[1], k.TriedWith())
	}
	k.Do(ShowTry, 1)
	if !k.Table().Tries[1].On {
		t.Error("it does not show")
	}
	k.Do(ShowTry, 7)
	k.Do(gamedesk.LeaveTrying, 0)
	if len(k.Table().Tries) != 0 || k.Games.Writes != writes {
		t.Error("trying changed the match")
	}
	says(t, k, "Player 2 has 6-4. Tap a checker.")
	k.Do(gamedesk.TryMove, 0)
	k.Steps("8/2 6/2")
	k.Do(gamedesk.PlayTried, 0)
	under(t, k, "8/2 6/2")
	has(t, k, true, Done)
	k.Do(gamedesk.TryMove, 0) // too late: steps are made
	if k.Page() != gamedesk.Play || k.Games.Writes != writes {
		t.Error("it is tried once more")
	}
	k.Do(ShowTry, 0)
	k.Do(Done, 0)
	text(t, k, "8/2 6/2")
}

// A turn is tried from the bar as well, where the checker is picked up by itself.
func TestTryingFromTheBar(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, oneGame))
	k.Turn(1, 6, "8/2 24/23")
	k.Turn(2, 4, "8/4 24/22")
	k.Turn(1, 6, "24/18 23/22")
	k.Turn(2, 4, "6/2 6/4")
	k.Turn(1, 4, "22/18 2/1*")
	k.Rolls(6, 5)
	k.Do(gamedesk.TryMove, 0)
	if got := signs(k, Chosen); len(got) != 1 || got[0] != gammon.Bar {
		t.Errorf("chosen: %v", got)
	}
}
