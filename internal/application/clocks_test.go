package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/opponent"
)

// timed is a match with clocks: ten minutes each, twelve seconds free in each turn.
func timed(of ...kit.Tap) *sample.Kit { return begins(append(of, tap(SetClock, 1))...) }

func clocks(t *testing.T, k *sample.Kit, first, second string) {
	t.Helper()
	if p := k.Table().Plates; p[0].Clock != first || p[1].Clock != second {
		t.Errorf("the clocks show %s and %s, not %s and %s", p[0].Clock, p[1].Clock, first, second)
	}
}

// FR-070: time by the length, so much of each turn free; a cube is thought over in the time of who answers.
func TestTheMatchClock(t *testing.T) {
	t.Parallel()
	k := timed()
	clocks(t, k, "10:00", "10:00")
	if k.Clocked() != 0 {
		t.Error("a clock runs before the opening roll")
	}
	k.Clock.Pass(time.Hour)
	k.Rolls(3, 1)
	k.Clock.Pass(5 * time.Second)
	k.Steps("8/5")
	k.Clock.Pass(10 * time.Second)
	k.Steps("6/5")
	k.Do(Done, 0)
	clocks(t, k, "9:57", "10:00")
	k.Clock.Pass(5 * time.Second)
	k.Do(Double, 0)
	clocks(t, k, "9:57", "10:00")
	k.Clock.Pass(22 * time.Second)
	k.Do(Take, 0)
	clocks(t, k, "9:47", "10:00")
	k.Clock.Pass(20 * time.Second)
	k.Rolls(6, 4)
	k.Moves("24/18 13/9")
	clocks(t, k, "9:47", "9:52")
	does(k, tap(gamedesk.TakeBack, 0), tap(gamedesk.Yes, 0))
	clocks(t, k, "9:47", "10:00") // as they were then
	if g := gives(timed(), 0, 2); g.Clocked() != 0 || g.Table().Plates[0].Clock != "10:00" {
		t.Error("a clock runs between games")
	}
}

// FR-071: a rated match is lost by it; in a casual one the other says how it goes on.
func TestTimeIsUp(t *testing.T) {
	t.Parallel()
	k := timed(tap(SetKind, 1), tap(SetLength, toOne))
	k.Turn(3, 1, "8/5 6/5")
	k.Passes(3 * time.Minute)
	says(t, k, "Player 1 wins: Player 2 ran out of time.")
	under(t, k, "Both ratings changed.")
	if e := k.Ends(); e.Reason != played.TimeUp || e.Winner != 0 {
		t.Errorf("%+v", e)
	}
	does(k, tap(gamedesk.GoGames, 0))
	if how := k.Desk.Games(9).Rows[0].How; how[1].Typed != " won on time, 0 to 0" {
		t.Errorf("the list says %v", how)
	}
	late := func() *sample.Kit {
		k := timed()
		k.Turn(3, 1, "8/5 6/5")
		k.Clock.Pass(11 * time.Minute)
		k.Do(Roll, 0) // too late
		says(t, k, "Player 2 ran out of time. How does it go on?")
		under(t, k, "In a casual match Player 1 decides")
		has(t, k, true, TimeWins, Untimed)
		return k
	}
	k = late()
	k.Restart()
	k.Do(TimeWins, 0)
	says(t, k, "Player 1 wins: Player 2 ran out of time.")
	k = late()
	k.Do(Untimed, 0)
	says(t, k, "Player 2: roll")
	clocks(t, k, "", "")
	k.Do(TimeWins, 0)
	k.Do(Untimed, 0)
	if k.Last().Over() || k.Last().Clock.Timed() {
		t.Errorf("%+v", k.Last())
	}
	// It runs out beneath a turn that is being tried.
	k = timed(tap(SetLength, toOne))
	k.Rolls(3, 1)
	k.Do(gamedesk.TryMove, 0)
	k.Passes(3 * time.Minute)
	if k.Page() != gamedesk.Play {
		t.Errorf("page %v", k.Page())
	}
}

// FR-072: what passed in a short sleep is counted; after a long one or a restart the clocks stand.
func TestAsleepWhileItRuns(t *testing.T) {
	t.Parallel()
	k := timed()
	k.Rolls(3, 1)
	k.Clock.Pass(40 * time.Second)
	k.Tick()
	k.Moves("8/5 6/5")
	clocks(t, k, "9:32", "10:00")
	k.Clock.Pass(time.Hour)
	if !k.Tick() {
		t.Error("nothing changed after an hour asleep")
	}
	says(t, k, "The clocks are stopped. The board is covered.")
	clocks(t, k, "9:32", "10:00")
	k.Do(Roll, 0)
	k.Do(gamedesk.TakeBack, 0)
	k.Do(gamedesk.Resume, 0)
	k.Restart()
	says(t, k, "The clocks are stopped.")
	k.Do(gamedesk.Resume, 0)
	says(t, k, "Player 2: roll")
	k.Do(gamedesk.Pause, 0)
	k.Clock.Pass(time.Hour)
	k.Do(gamedesk.Resume, 0)
	clocks(t, k, "9:32", "10:00")
}

// FR-073: once a minute, more often in the last one.
func TestHowOftenAClockIsDrawn(t *testing.T) {
	t.Parallel()
	k := timed(tap(SetLength, toOne))
	k.Rolls(3, 1)
	under(t, k, "Each threw one die")
	frames := 0
	for left := 132 * time.Second; left > 0; frames++ {
		wait := k.Clocked()
		if wait <= 0 || wait > time.Minute || left <= time.Minute && wait > 10*time.Second {
			t.Fatalf("with %v left the clock is drawn after %v", left, wait)
		}
		k.Clock.Pass(wait)
		k.Tick()
		left -= wait
	}
	if frames != 8 { // to 1:12, 1:00, each 10 seconds of the last minute with the end
		t.Errorf("%d frames", frames)
	}
	k = timed()
	k.Turn(3, 1, "8/5 6/5")
	under(t, k, "A clock that runs is shown anew once a minute")
	k.Do(gamedesk.SetTurning, 1)
	if !k.Turned() {
		t.Error("not turned")
	}
}

// The corner menu costs nobody time.
func TestTheClockStandsUnderTheMenu(t *testing.T) {
	t.Parallel()
	k := timed()
	k.Rolls(3, 1)
	k.Stands(true)
	if k.Clocked() != 0 {
		t.Error("it runs")
	}
	if k.Stands(false); k.Clocked() == 0 {
		t.Error("it does not go on")
	}
	if g := k.Last().Clock; g != (gameclock.Setting{Kind: gameclock.Free, Base: 10 * time.Minute, Extra: 12 * time.Second}) {
		t.Errorf("%+v", g)
	}
}

// The computer's time is its own; an answer that comes when its time is over loses by the clock.
func TestTheComputersClock(t *testing.T) {
	t.Parallel()
	k := against(opponent.Beginner, tap(SetClock, 1))
	k.Turn(3, 1, "8/5 6/5")
	k.Clock.Pass(20 * time.Second)
	k.Thinks()
	k.Thinks()
	clocks(t, k, "10:00", "9:52")
	if !strings.Contains(k.Table().Said, "Player 1: roll") {
		t.Error(k.Table().Said)
	}
}
