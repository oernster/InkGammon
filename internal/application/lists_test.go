package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// plays is a match given up at a level by a seat, which decides it.
func plays(k *sample.Kit, loser int, level gammon.Level, of ...kit.Tap) {
	k.Chooses(of...)
	gives(k, loser, level)
}

// row is a line of a table: played, won, lost and points.
func row(t *testing.T, v gamedesk.PlayerView, table int, name string, want ...int) {
	t.Helper()
	for _, r := range v.Tables[table].Rows {
		if r.Name == name {
			if !slices.Equal(r.Of, want) {
				t.Errorf("%s: %v, not %v", name, r.Of, want)
			}
			return
		}
	}
	t.Errorf("no line for %s: %+v", name, v.Tables[table].Rows)
}

// FR-082 to FR-085.
func TestResultsOfAPlayer(t *testing.T) {
	t.Parallel()
	k := sample.New()
	for range 2 { // a third player and a fourth, written by hand
		k.Do(gamedesk.AddPlayer, 0)
		k.Named(ink.Words{Strokes: []ink.Stroke{{}}})
		k.Do(gamedesk.KeepName, 0)
	}
	plays(k, 1, gammon.Gammon, tap(SetLength, toOne))
	plays(k, 0, gammon.Backgammon)
	plays(k, 1, gammon.Single, tap(SetLength, oneGame))
	plays(k, 1, gammon.Single, tap(gamedesk.SeatAnother, 1), tap(gamedesk.OpenPlayer, 3))
	plays(k, 1, gammon.Single, tap(gamedesk.SeatAnother, 1), tap(gamedesk.OpenPlayer, 4))
	plays(k, 0, gammon.Backgammon, tap(gamedesk.SeatMachine, 1))
	plays(k, 1, gammon.Single, tap(gamedesk.SeatGuest, 1))
	k.Chooses(tap(gamedesk.SeatNamed, 1), tap(gamedesk.SeatAnother, 1), tap(gamedesk.OpenPlayer, 2))
	does(k, tap(Stop, 0), tap(gamedesk.Yes, 0))

	k.Do(gamedesk.GoPlayers, 0)
	if e := k.Everyone(9).Of; e[0].Played != "8 matches: 5 won, 2 lost, 1 stopped" || e[2].Played != "1 match: 0 won, 1 lost" || e[0].Rating != "1200" {
		t.Errorf("%+v", e)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	v := k.Player()
	row(t, v, 0, "Player 2", 4, 2, 1, 3) // points as they were won: 2 and 1
	row(t, v, 0, "Player 3", 1, 1, 0, 1)
	row(t, v, 0, "Together", 7, 5, 1, 6)
	row(t, v, 1, "Beginner", 1, 0, 1, 0)
	row(t, v, 1, "Expert", 0, 0, 0, 0)
	if !strings.Contains(v.Says, "Games won 5 and lost 2; of those won 1 gammon and 0 backgammons.") || !strings.Contains(v.Says, "0 rated so far") {
		t.Errorf("%q", v.Says)
	}
	label := func() string { return k.Player().Buttons[len(k.Player().Buttons)-1].Label }
	for i, want := range []string{"Every length", "One game", "Match to 1", "Every length"} {
		if i > 0 {
			k.Do(NarrowLength, 0)
		}
		if label() != want {
			t.Errorf("the button says %q, not %q", label(), want)
		}
		if want == "Match to 1" {
			row(t, k.Player(), 0, "Together", 2, 1, 1, 2)
		}
	}
	k.Do(gamedesk.OpenPlayer, 2)
	if v = k.Player(); !strings.Contains(v.Says, "Games won 1 and lost 2; of those won 0 gammons and 1 backgammon.") {
		t.Errorf("%q", v.Says)
	}
	// FR-082: another name leaves the results where they were.
	does(k, tap(gamedesk.Rename, 0), tap(gamedesk.TypeName, 0))
	k.Types("A", false)
	k.Do(gamedesk.KeepName, 0)
	k.Do(gamedesk.OpenPlayer, 1)
	row(t, k.Player(), 0, "A", 4, 2, 1, 3)
}

// FR-083: a pass gives no gammon, whatever stood on the board.
func TestAPassCountsNoGammon(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, toOne+1))
	k.Turn(3, 1, "8/5 6/5")
	does(k, tap(Double, 0), tap(Take, 0))
	k.Turn(6, 4, "24/18 13/9")
	does(k, tap(Double, 0), tap(Pass, 0), tap(NextGame, 0))
	k.Turn(3, 1, "8/5 6/5")
	does(k, tap(gamedesk.Resign, 0), tap(Concede, 1), tap(Accept, 0))
	does(k, tap(gamedesk.GoPlayers, 0), tap(gamedesk.OpenPlayer, 1))
	if v := k.Player(); !strings.Contains(v.Says, "of those won 0 gammons and 0 backgammons") {
		t.Errorf("%q", v.Says)
	}
}

// FR-084: 1200 beats 1200, given once however often the app starts.
func TestARatingIsGivenOnce(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetKind, 1), tap(SetLength, toOne))
	goesOn(t, k)
	for range 3 {
		k.Restart()
	}
	k.Do(gamedesk.GoPlayers, 0)
	e := k.Everyone(9).Of
	won := k.Ends().Winner
	if e[won].Rating != "1216" || e[1-won].Rating != "1184" || e[won].Rated != "1 rated" {
		t.Errorf("%+v", e)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	if v := k.Player(); len(v.Ratings) != 2 || v.Title != "Local rating" || !strings.Contains(v.Says, "1 rated so far") {
		t.Errorf("%+v", v)
	}
}

// FR-086: the list with its ways to narrow it.
func TestSavedGames(t *testing.T) {
	t.Parallel()
	k := sample.New()
	plays(k, 1, gammon.Single, tap(SetLength, oneGame)) // 1: Player 1 won
	k.Chooses(tap(SetLength, toFive))                   // 2: goes on at 0 to 1
	k.Turn(3, 1, "8/5 6/5")
	does(k, tap(Double, 0), tap(Pass, 0))
	k.Chooses(tap(gamedesk.SeatMachine, 0), tap(OtherLength, 0), tap(SetPoints, 1)) // 3: to 6, stopped
	does(k, tap(Stop, 0), tap(gamedesk.Yes, 0))
	k.Chooses(tap(gamedesk.SeatNamed, 0), tap(gamedesk.SeatGuest, 1), tap(SetLength, toOne)) // 4
	gives(k, 0, gammon.Single)
	k.Chooses(tap(gamedesk.SeatNamed, 1), tap(SetKind, 1)) // 5: rated
	rows := does(k, tap(gamedesk.GoGames, 0)).Desk.Games(9).Rows
	said := func(of []ink.Words) (s string) {
		for _, w := range of {
			s += w.Typed
		}
		return s
	}
	for i, want := range []string{
		"Unfinished, 0 to 0; Player 1 against Player 2; Match to 1, game 1, rated",
		"Guest won, 1 to 0; Player 1 against Guest; Match to 1, casual, 1 game",
		"Stopped, 0 to 0; Player 2 against Computer, Beginner; Match to 6, casual, 1 game",
		"Unfinished, 0 to 1; Player 1 against Player 2; Match to 5, game 1, casual",
		"Player 1 won; Player 1 against Player 2; One game, casual",
	} {
		if got := said(rows[i].How) + "; " + said(rows[i].Who) + "; " + rows[i].What; got != want {
			t.Errorf("row %d is %q, not %q", i, got, want)
		}
	}
	if b := k.Shown(rows[3].Game); !b.HasCube || b.At == (match.Board{}) || k.Shown(rows[4].Game).HasCube {
		t.Errorf("%+v", b)
	}
	const player, opponent, length, kind = 0, 1, 2, 3
	count := func(want int, none string, taps ...int) {
		t.Helper()
		k.Do(gamedesk.GoGames, 0)
		for _, by := range taps {
			k.Do(gamedesk.Narrow, by)
		}
		if v := k.Desk.Games(2); v.Of != want || v.None != none {
			t.Errorf("%v lists %d matches, %q", taps, v.Of, v.None)
		}
	}
	count(5, "")
	count(4, "", player)
	count(4, "", opponent)
	count(1, "", opponent, opponent)
	count(1, "", opponent, opponent, opponent)
	count(1, "", length)
	count(2, "", length, length)
	count(0, "No games to 3 points", length, length, length)
	count(1, "", length, length, length, length, length, length, length, length)
	for i, n := range []int{2, 2, 1, 4, 1} {
		count(n, "", slices.Repeat([]int{kind}, i+1)...)
	}
	// Reading a finished one plays nothing on.
	k.Do(gamedesk.OpenGame, 1)
	writes := k.Games.Writes
	does(k, tap(Roll, 0), tap(NextGame, 0), tap(gamedesk.TakeBack, 0), tap(Point, 8))
	if k.Games.Writes != writes || k.Page() != gamedesk.Replay {
		t.Error("a finished match is played on")
	}
}

// FR-088: the last board is the one kept at the end; every step in between shows something.
func TestTurnByTurn(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, toFive))
	k.Turn(3, 1, "8/5 6/5")
	does(k, tap(Double, 0), tap(Take, 0))
	goesOn(t, k)
	for !k.Last().Over() {
		next(k)
		k.Rolls(3, 1)
		if k.Table().Board.HasCube { // else it is the Crawford game
			k.Moves("8/5 6/5")
			does(k, tap(Double, 0), tap(Pass, 0))
			continue
		}
		goesOn(t, k)
	}
	last := k.Table().Board.At
	id := k.Last().ID
	does(k, tap(gamedesk.GoGames, 0), tap(gamedesk.OpenGame, id))
	v := k.Table()
	if v.Step != v.Steps || v.Board.At != last || !strings.Contains(v.Said, "wins the match") || v.Beside != "Casual: no rating changed." {
		t.Errorf("step %d of %d: %q, %q", v.Step, v.Steps, v.Said, v.Beside)
	}
	cubes, beside := map[int]bool{}, 0
	for v.Step > 0 {
		k.Do(gamedesk.Step, v.Step-1)
		v = k.Table()
		cubes[v.Board.Cube.Value] = true
		if v.Said == "" || v.Info == "" {
			t.Fatalf("step %d says nothing", v.Step)
		}
		if strings.Contains(v.Beside, " won game ") {
			beside++
		}
	}
	says(t, k, "Before the first roll.")
	if !cubes[1] || !cubes[2] || beside == 0 || len(v.Buttons) != 1 || v.Buttons[0].Label != "Game 2" {
		t.Errorf("cubes %v, %d besides, %+v", cubes, beside, v.Buttons)
	}
	k.Do(gamedesk.Step, 1)
	if v = k.Table(); v.Plates[0].Tag != "moved" || v.Board.Note == "" {
		t.Errorf("%+v", v.Plates)
	}
	k.Do(gamedesk.Step, v.Buttons[0].At)
	k.Do(GoTurns, 0)
	if v := k.Turns(20, 20); v.Info != "Player 1 against Player 2, game 2" || v.Taps {
		t.Errorf("%+v", v)
	}
	k.Do(LeaveTurns, 0)
	if k.Page() != gamedesk.Replay {
		t.Error("it leads elsewhere")
	}

	// One game that was passed or given up has its end as a step of its own.
	k = begins(tap(SetLength, oneGame))
	k.Turn(3, 1, "8/5 6/5")
	k.Rolls(6, 4)
	does(k, tap(gamedesk.Resign, 0), tap(Concede, 1), tap(Accept, 0), tap(GoTurns, 0))
	if v := k.Turns(9, 9); v.Rows[1].Steps != "not used" || v.Info != "Player 1 against Player 2" {
		t.Errorf("%+v", v)
	}
	does(k, tap(LeaveTurns, 0), tap(gamedesk.GoGames, 0), tap(gamedesk.OpenGame, 1), tap(gamedesk.Step, 1))
	if v := k.Table(); v.Info != "One game, casual" || v.Beside != "Player 1 won game 1, a single game." || v.Said != "After turn 1 of 1." {
		t.Errorf("%q, %q, %q", v.Info, v.Beside, v.Said)
	}
	// A match stopped before its first roll.
	k = begins()
	does(k, tap(Stop, 0), tap(gamedesk.Yes, 0), tap(gamedesk.GoGames, 0), tap(gamedesk.OpenGame, 1))
	says(t, k, "Nobody won it.")
}

// A side called by its colour where its name is written by hand.
func TestANameByHandInASentence(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	k.Do(gamedesk.SeatAnother, 1)
	if s := k.Everyone(4).Title; s != "Who plays pale?" {
		t.Errorf("%q", s)
	}
	k.Do(gamedesk.AddPlayer, 0)
	k.Named(ink.Words{Strokes: []ink.Stroke{{}}})
	k.Do(gamedesk.KeepName, 0)
	k.Chooses(tap(gamedesk.SeatAnother, 0), tap(gamedesk.OpenPlayer, 3))
	k.Rolls(3, 1)
	says(t, k, "Dark threw 3")
}
