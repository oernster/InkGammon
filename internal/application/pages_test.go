package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/gameclock"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

func on(of []gamedesk.Choice) string {
	for _, c := range of {
		if c.On {
			return c.Name.Typed
		}
	}
	return ""
}

// FR-012, FR-013 and FR-017.
func TestANewGame(t *testing.T) {
	t.Parallel()
	k := sample.New()
	if v := k.Front(); v.Open != nil || v.Games != "" || v.Players != "2 names, local ratings" {
		t.Errorf("the front page: %+v", v)
	}
	k.Do(gamedesk.GoNew, 0)
	v := k.Setup()
	if on(v.Seats[0].Who) != "Player 1" || on(v.Seats[1].Who) != "Player 2" || on(v.Lengths) != "5" || on(v.Colours) != "As above" ||
		on(v.Clocks) != "None" || on(v.Kinds) != "Casual" || v.Each.Value != "" || v.Points.Value != "" || v.Stands != "" ||
		v.BoardAct != gamedesk.SetTurning || on(v.Boards) != "The board stays as it is" {
		t.Errorf("a new game offers %+v", v)
	}
	k.Do(SetKind, 1)
	k.Do(gamedesk.SeatMachine, 1)
	v = k.Setup()
	if l := v.Seats[1].Levels; len(l) != int(opponent.Levels) || on(l) != "Beginner" || len(v.Kinds) != 1 || v.BoardAct != SetFar || v.Stands != "" {
		t.Errorf("against the computer it offers %+v", v)
	}
	does(k, tap(SetFar, 1), tap(gamedesk.Start, 0))
	if g := k.Last(); g.Rated || g.Set.Near != 1 {
		t.Errorf("%+v", g)
	}
	k.Chooses(tap(gamedesk.SeatMachine, 0), tap(gamedesk.SeatNamed, 1), tap(SetFar, 0))
	if g := k.Last(); g.Set.Near != 1 || k.Table().Plates[0].Under != "Beginner, 0 of 5" {
		t.Errorf("the computer in the first seat: %+v", g)
	}
	// It is filled in as last chosen.
	k.Do(gamedesk.GoNew, 0)
	k.Restart()
	if on(k.Setup().Seats[0].Who) != "Computer" {
		t.Error("what was chosen is lost")
	}
}

// FR-014 and FR-015.
func TestTheLengths(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, oneGame))
	k.Turn(3, 1, "8/5 6/5")
	has(t, k, false, Double)
	if k.Last().Set.Length != match.One || k.Table().Board.HasCube {
		t.Errorf("%+v", k.Last().Set)
	}
	k.Do(gamedesk.GoNew, 0)
	k.Do(OtherLength, 0)
	if d := k.Setup().Points; d.Value != "1" || d.Down || !d.Up || on(k.Setup().Lengths) != "Other" {
		t.Errorf("%+v", d)
	}
	for range 30 {
		k.Do(SetPoints, 1)
	}
	if d := k.Setup().Points; d.Value != "25" || !d.Down || d.Up {
		t.Errorf("%+v", d)
	}
	k.Do(SetPoints, 0)
	k.Do(gamedesk.Start, 0)
	if k.Last().Set.Length != 24 || k.Table().Plates[0].Under != "0 points of 24" {
		t.Errorf("%+v, %q", k.Last().Set, k.Table().Plates[0].Under)
	}
}

// FR-016.
func TestColoursDoNotDecide(t *testing.T) {
	t.Parallel()
	for colours, pale := range map[Colours]int{AsAbove: 1, Swapped: 0} {
		k := begins(tap(SetColours, int(colours)))
		k.Rolls(2, 5)
		if v := k.Table(); int(v.Board.Pale) != pale || v.Board.Acts != match.Second {
			t.Errorf("colours %d: pale %d, %d starts", colours, v.Board.Pale, v.Board.Acts)
		}
	}
	k, seen := sample.New(), map[int]bool{}
	for range 6 {
		k.Chooses(tap(SetColours, int(ByChance)))
		seen[k.Last().Set.Pale] = true
	}
	if len(seen) != 2 {
		t.Errorf("chance gave %v", seen)
	}
}

// FR-017: a match that cannot start says why and does not.
func TestMatchesThatCannotStart(t *testing.T) {
	t.Parallel()
	for want, taps := range map[string][]kit.Tap{
		"computer plays one side": {tap(gamedesk.SeatMachine, 0), tap(gamedesk.SeatMachine, 1)},
		"guest cannot":            {tap(gamedesk.SeatGuest, 1), tap(SetKind, 1)},
	} {
		k := begins(taps...)
		if s := k.Setup().Stands; !strings.Contains(s, want) || len(k.Games.Kept) != 0 || k.Page() != gamedesk.New {
			t.Errorf("%s: %q with %d matches", want, s, len(k.Games.Kept))
		}
	}
}

// FR-070: both figures of the clock can be changed.
func TestChoosingAClock(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(SetClock, 1)
	if v := k.Setup(); v.Each.Value != "2 min" || v.Free.Value != "12 s" || on(v.Clocks) != "Each has a clock" {
		t.Errorf("%+v, %+v", v.Each, v.Free)
	}
	for range 9 {
		k.Do(SetEach, 0)
		k.Do(SetFree, 1)
	}
	if v := k.Setup(); v.Each.Value != "1 min" || v.Each.Down || v.Free.Value != "30 s" || v.Free.Up {
		t.Errorf("%+v, %+v", v.Each, v.Free)
	}
	does(k, tap(SetLength, oneGame), tap(gamedesk.Start, 0))
	if c := k.Last().Clock; c != (gameclock.Setting{Kind: gameclock.Free, Base: time.Minute, Extra: 30 * time.Second}) {
		t.Errorf("%+v", c)
	}
}

// FR-001, FR-018 and what a match waits for on the front page.
func TestUnfinishedGamesStay(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, oneGame))
	line := func(at int, want string) {
		t.Helper()
		if v := k.Front(); v.Open == nil || v.Turn[at] != want {
			t.Errorf("the front page says %q, not %q", v.Turn, want)
		}
	}
	line(0, "One game")
	line(1, "The opening roll is next")
	k.Rolls(3, 1)
	line(1, "Player 1 to play 3-1")
	k.Chooses(tap(SetLength, toFive))
	k.Turn(3, 1, "8/5 6/5")
	line(0, "Match to 5, game 1")
	line(1, "0 points to 0")
	line(2, "Player 2 to roll")
	if v := k.Front(); v.More != "1 more unfinished match" || v.Games != "2 kept" {
		t.Errorf("%+v", v)
	}
	k.Do(Double, 0)
	line(2, "Player 1 to answer")
	k.Do(Pass, 0)
	line(1, "0 points to 1")
	line(2, "The next game is to begin")
	k.Chooses()
	if v := k.Front(); v.More != "2 more unfinished matches" {
		t.Errorf("%q", v.More)
	}
	for id, want := range map[int]string{1: "Player 1 has 3-1", 2: "Player 1 passes", 3: "Each side throws one die"} {
		does(k, tap(gamedesk.GoGames, 0), tap(gamedesk.OpenGame, id))
		if id == 1 {
			want = "Player 1 threw 3"
		}
		says(t, k, want)
	}
}

// all is how many checkers a side has on the board and off it.
func all(of gammon.Checkers) (n int) {
	for _, c := range of {
		n += int(c)
	}
	return n
}

// FR-009: each page's board stands, its roll can be played where one lies on it.
func TestEveryLessonIsPlayed(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoHow, 0)
	_, _, pages := k.Lesson()
	roads, cubes := 0, 0
	for page := range pages {
		k.Do(gamedesk.Turn, page)
		l, at, _ := k.Lesson()
		if at != page || l.Title == "" || l.Says == "" || l.Under == "" {
			t.Errorf("page %d is %+v", page, l)
		}
		for side, own := range l.Board.At {
			if n := all(own); n != gammon.Each {
				t.Errorf("%s: %d checkers of side %d", l.Title, n, side)
			}
		}
		if len(l.Board.Dice) > 0 && len(l.Board.Marks) == 0 {
			t.Errorf("%s: nothing can be done with the dice", l.Title)
		}
		if l.Road {
			roads++
		}
		if l.Board.HasCube {
			cubes++
		}
	}
	if roads != 1 || cubes != 1 {
		t.Errorf("%d roads, %d cubes", roads, cubes)
	}
}

// FR-090 and FR-094.
func TestLooksAndDice(t *testing.T) {
	t.Parallel()
	k := sample.New()
	does(k, tap(gamedesk.GoLooks, 0), tap(gamedesk.SetLook, int(HighContrast)))
	if _, dice := k.Looks(); on(dice) != "Spots" || k.Figures() {
		t.Error("a new install has digits on its dice")
	}
	k.Do(SetFigures, 1)
	k.Restart()
	of, dice := k.Looks()
	if len(of) != int(Looks) || k.Look() != HighContrast || !k.Figures() || on(dice) != "Figures" || k.Page() != gamedesk.Looks {
		t.Errorf("%+v, %+v, look %d", of, dice, k.Look())
	}
	b := Sample()
	if all(b.At[0]) != gammon.Each || all(b.At[1]) != gammon.Each || len(b.Dice) != 2 || !b.HasCube {
		t.Errorf("%+v", b)
	}
}

// FR-011: each sign has its words, no two the same.
func TestEverySignHasItsKey(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for s := range Signs {
		if says := s.Says(); says == "" || seen[says] {
			t.Errorf("sign %d says %q", s, says)
		} else {
			seen[says] = true
		}
	}
}
