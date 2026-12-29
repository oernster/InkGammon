package application_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/played"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/match"
)

// FR-002: it opens where it was, with the steps of a turn not confirmed.
func TestOpensWhereItWas(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Turn(3, 1, "8/5 6/5")
	k.Rolls(6, 4)
	k.Steps("24/18")
	k.Restart()
	says(t, k, "Player 2 has the 4 left")
	under(t, k, "24/18")
	k.Do(gamedesk.GoHow, 0)
	k.Restart()
	if k.Page() != gamedesk.How {
		t.Errorf("page %v", k.Page())
	}
	// Steps that belong to another turn or are none are let go of.
	for _, laid := range []Laid{{Match: 1, Game: 1, Turn: 1, Steps: "24/18"}, {Match: 1, Game: 1, Turn: 0, Steps: "24/18"}, {Match: 1, Game: 1, Turn: 1, Steps: "24-18"}} {
		k = begins()
		k.Turn(3, 1, "8/5 6/5")
		k.Rolls(6, 4)
		k.State.State.Laid = laid
		k.Restart()
		want := "Player 2 has 6-4"
		if laid.Turn == 1 && laid.Steps == "24/18" {
			want = "Player 2 has the 4 left"
		}
		says(t, k, want)
	}
}

// NFR-DATA: a state of nonsense is put right; one that cannot be read is said.
func TestAStateOfNonsense(t *testing.T) {
	t.Parallel()
	k := begins()
	n := k.Write()
	_ = n.Saving()()
	if len(k.Books.Of) != 1 {
		t.Error("the notes are not kept")
	}
	n.Take(notebook.Tools{Tool: notebook.Rubs})
	if k.State.State.Tools == nil {
		t.Error("the tools in hand are not remembered")
	}
	k.State.Err = errDisk
	k.Restart()
	if k.Page() != gamedesk.Front || k.Note() == "" {
		t.Error("nothing says that the state could not be read")
	}
	k.State.Err = nil
	k.State.State = State{State: gamedesk.State{Page: gamedesk.Replay, Game: 44, Look: 9, List: -4}, Length: 77}
	k.State.State.Setup = Setup{Length: 99}
	k.Restart()
	if k.Page() != gamedesk.Front || k.Look() != Wood || on(k.Setup().Lengths) != "5" {
		t.Error("a state of nonsense is taken as it is")
	}
	k.Do(gamedesk.OpenPlayer, 1)
	if len(k.Player().Buttons) != 2 {
		t.Errorf("%+v", k.Player().Buttons)
	}
}

// FR-005 on what a file could hold that the rules never came to.
func TestMatchesTheRulesDoNotKnow(t *testing.T) {
	t.Parallel()
	of := func(end *played.End, moves ...string) Game {
		g := Game{Start: played.Start[Set]{Set: Set{Length: match.One, Pale: 1}, Seats: []played.Seat{{Player: 1}, {Player: 2}}}, End: end}
		for _, m := range moves {
			g.Moves = append(g.Moves, played.Move{Text: m})
		}
		return g
	}
	gone := []string{"opening 3-1", "8/5 6/5", "player 2 resigns a single game", "accept"}
	for i, good := range []Game{
		of(nil), of(nil, "opening 3-1", "8/5 6/5"), of(&played.End{Winner: 0}, gone...),
		of(&played.End{Winner: 1, Reason: played.TimeUp}, "opening 3-1"),
	} {
		if err := Check(good); err != nil {
			t.Errorf("match %d is refused: %v", i, err)
		}
	}
	level, pale, near, long, three := of(nil), of(nil), of(nil), of(nil), of(nil)
	level.Seats[0].Level = 9
	pale.Set.Pale = 2
	near.Set.Near = -1
	long.Set.Length = 99
	three.Seats = append(three.Seats, played.Seat{Player: 3})
	machines := of(nil)
	machines.Seats = []played.Seat{{Who: played.Machine}, {Who: played.Machine}}
	for i, bad := range []Game{
		level, pale, near, long, three, machines, of(nil, "3-1"), of(nil, "opening 3-1", "8/4"), of(nil, "x"), of(nil, gone...),
		of(&played.End{Winner: 1}, gone...), of(&played.End{Winner: 1}, "opening 3-1"),
		of(&played.End{Winner: played.Nobody, Reason: played.TimeUp}, "opening 3-1"),
	} {
		if Check(bad) == nil {
			t.Errorf("match %d is taken: %v", i, bad.Texts())
		}
	}
}

// FR-003 and FR-033: whatever is done is written before it shows, so the app killed at any moment goes on the same.
func TestSavedBeforeShown(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Next = []int{3, 1, 6, 4, 5, 5}
	acts := []struct {
		do func(*sample.Kit)
	}{
		{func(k *sample.Kit) { k.Do(Roll, 0) }}, {func(k *sample.Kit) { k.Steps("8/5") }}, {func(k *sample.Kit) { k.Do(StepBack, 0) }},
		{func(k *sample.Kit) { k.Steps("8/5 6/5") }}, {func(k *sample.Kit) { k.Do(Done, 0) }}, {func(k *sample.Kit) { k.Do(Double, 0) }},
		{func(k *sample.Kit) { k.Do(Take, 0) }}, {func(k *sample.Kit) { k.Do(Roll, 0) }}, {func(k *sample.Kit) { k.Moves("24/18 13/9") }},
		{func(k *sample.Kit) { k.Do(gamedesk.Resign, 0); k.Do(Concede, 2) }}, {func(k *sample.Kit) { k.Do(Refuse, 0) }},
	}
	for i, a := range acts {
		a.do(k)
		was := k.Table()
		thrown := k.Thrown
		k.Restart()
		now := k.Table()
		if now.Said != was.Said || now.Board.At != was.Board.At || now.Board.Cube != was.Board.Cube || k.Thrown != thrown {
			t.Errorf("after act %d it said %q, started again %q", i, was.Said, now.Said)
		}
	}
	k.Clock.Pass(time.Second)
}
