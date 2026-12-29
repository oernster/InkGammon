package sample

import (
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"

	"inkgammon/internal/application"
)

func TestTheKitPlaysAGame(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses(tap.On(gamedesk.SeatMachine, 1))
	k.Turn(3, 1, "8/5 6/5")
	done := 0 // its roll and its turn
	for k.Thinks() {
		done++
	}
	if done != 2 || len(k.Last().Moves) != 4 {
		t.Errorf("%d things done, last %q", done, k.Text())
	}
	k.Do(application.Roll, 0)
	if v := k.Table().Board.Dice; len(v) != 2 || k.Thrown != 6 {
		t.Errorf("%+v, %d thrown", v, k.Thrown)
	}
	k.Restart()
	if k.Page() != gamedesk.Play {
		t.Errorf("opened again at page %v", k.Page())
	}
}

// One on the bar is picked up by itself, so its step is one tap.
func TestTheKitEnters(t *testing.T) {
	t.Parallel()
	k := New()
	k.Chooses()
	k.Turn(4, 1, "13/9 6/5")
	k.Turn(4, 2, "24/20* 13/11")
	k.Rolls(4, 2)
	k.Steps("bar/21")
	if n := len(k.Table().Board.Dice); n != 2 || k.State.State.Laid.Steps != "bar/21" {
		t.Errorf("%q", k.State.State.Laid.Steps)
	}
}
