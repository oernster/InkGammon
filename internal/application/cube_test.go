package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/played"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// gives has whoever wins the opening roll lose the game at a level: the first player for 0.
func gives(k *sample.Kit, loser int, level gammon.Level) *sample.Kit {
	k.Rolls([]int{6, 1}[loser], []int{1, 6}[loser])
	return does(k, tap(gamedesk.Resign, 0), tap(Concede, int(level)), tap(Accept, 0))
}

func next(k *sample.Kit) *sample.Kit { return does(k, tap(NextGame, 0)) }

// FR-053 to FR-055 and FR-062.
func TestDoublingAndTaking(t *testing.T) {
	t.Parallel()
	k := begins()
	under(t, k, "The cube shows 64 while it counts 1.")
	has(t, k, false, Double)
	k.Turn(3, 1, "8/5 6/5")
	has(t, k, true, Double, Roll)
	k.Do(Double, 0)
	says(t, k, "Player 2 doubles, from 1 to 2. Does Player 1 take it?")
	under(t, k, "Taken, it shows 2 and lies with Player 1.")
	has(t, k, true, Take, Pass)
	has(t, k, false, Roll, Double)
	k.Restart()
	says(t, k, "Does Player 1 take it?")
	k.Do(Roll, 0)
	text(t, k, "double")
	k.Do(Take, 0)
	under(t, k, "The cube at 2 lies with Player 1, who alone may double next.")
	says(t, k, "Player 2: roll the dice.")
	k.Turn(6, 4, "24/14")
	has(t, k, true, Double)
	k.Do(Double, 0)
	says(t, k, "from 2 to 4")
	k.Do(Pass, 0)
	says(t, k, "Player 2 passes. Player 1 gets 2 points.")
	under(t, k, "Whoever passes loses what the game counted before the double.")
	if v := k.Table(); v.Info != "Game 1, 2 turns" || v.Plates[0].Tag != "won" || v.Plates[0].Under != "2 points of 5" {
		t.Errorf("%q, %+v", v.Info, v.Plates[0])
	}
}

// FR-056: at one point from the match the next game has no cube, the one after it has.
func TestTheCrawfordGameOnThePage(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, toThree))
	gives(k, 1, gammon.Gammon)
	says(t, k, "Player 2 resigned a gammon. Player 1 gets 2 points.")
	under(t, k, "The next is the Crawford game")
	next(k)
	k.Turn(1, 3, "8/5 6/5")
	under(t, k, "Player 1 is one point from the match, so this game alone has no cube.")
	has(t, k, false, Double)
	if v := k.Table(); v.Info != "Crawford game, casual" || v.Board.HasCube {
		t.Errorf("%q, %v", v.Info, v.Board.HasCube)
	}
	does(k, tap(gamedesk.Resign, 0), tap(Concede, int(gammon.Single)), tap(Accept, 0), tap(NextGame, 0))
	k.Turn(3, 1, "8/5 6/5")
	has(t, k, true, Double)

	k = begins(tap(SetLength, toThree))
	next(gives(k, 0, gammon.Gammon))
	k.Turn(1, 3, "8/5 6/5")
	under(t, k, "Player 2 is one point from the match")
}

// FR-059 and FR-060 between people.
func TestResigningOnThePage(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Turn(3, 1, "8/5 6/5")
	k.Do(Concede, int(gammon.Single)) // it was not asked for
	text(t, k, "8/5 6/5")
	k.Do(gamedesk.Resign, 0)
	says(t, k, "Player 2 resigns. How much?")
	under(t, k, "Player 1 is asked next and may refuse.")
	k.Do(gamedesk.Yes, 0) // it is answered by a level alone
	k.Do(Concede, 9)
	k.Do(gamedesk.No, 0)
	says(t, k, "Player 2: roll or offer to double.")
	does(k, tap(gamedesk.Resign, 0), tap(Concede, int(gammon.Backgammon)))
	says(t, k, "Player 2 resigns a backgammon. Does Player 1 accept?")
	k.Do(Refuse, 0)
	says(t, k, "Player 2: roll or offer to double.")
	does(k, tap(gamedesk.Resign, 0), tap(Concede, int(gammon.Backgammon)), tap(Accept, 0))
	says(t, k, "Player 1 gets 3 points")

	k = begins(tap(SetLength, oneGame))
	gives(k, 0, gammon.Single)
	says(t, k, "Player 2 wins: Player 1 resigned a single game.")
	if v := k.Table(); v.Info != "One game, casual" || v.Plates[1].Under != "167 pips" {
		t.Errorf("%q, %+v", v.Info, v.Plates[1])
	}

	// In a rated match nobody resigns while the sides may still meet.
	k = begins(tap(SetKind, 1))
	k.Rolls(3, 1)
	has(t, k, false, gamedesk.Resign, gamedesk.TryMove, gamedesk.TakeBack)
	k.Steps("8/5 6/5")
	k.Do(Done, 0)
	k.Rolls(6, 4)
	under(t, k, "In a rated match nobody can resign while the two sides may still meet.")
}

// FR-057, FR-058 and FR-084: a match to its end, with what it does to the ratings.
func TestAMatchToItsEnd(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetLength, toThree), tap(SetKind, 1))
	for !k.Last().Over() {
		if goesOn(t, k); !k.Last().Over() {
			next(k)
		}
	}
	v := k.Table()
	if !strings.Contains(v.Said, "wins the match, ") || !strings.Contains(strings.Join(v.Board.Legend, " "), "Both ratings changed.") {
		t.Errorf("%q over %q", v.Said, v.Board.Legend)
	}
	if e := k.Ends(); e.Winner < 0 || Check(k.Last()) != nil {
		t.Errorf("%+v, %v", e, Check(k.Last()))
	}
	k.Do(Roll, 0)
	k.Do(NextGame, 0)
	if !k.Last().Over() {
		t.Error("a finished match goes on")
	}
	id := k.Last().ID
	k.Do(gamedesk.Rematch, 0)
	if g := k.Last(); g.ID == id || g.Set.Length != 3 || !g.Rated || len(g.Moves) != 0 {
		t.Errorf("another match: %+v", g)
	}
	k.Do(gamedesk.Rematch, 0)
	if k.Last().ID != id+1 {
		t.Error("a match that goes on is begun again")
	}
}

// FR-057: how a game ended by bearing off is told, at each level and with the cube turned.
func TestHowAGameEnds(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for first := range 12 {
		k := begins(tap(SetLength, toFive))
		k.Next = []int{first%6 + 1, (first+1+first/6)%6 + 1}
		k.Do(Roll, 0)
		if first%2 == 0 {
			v := k.Table().Board
			roll, _ := gammon.Thrown(v.Dice[0].Value, v.Dice[1].Value)
			k.Moves(gammon.Text(gammon.Begin(v.At.For(v.Acts), roll).Ends()[0].Steps))
			does(k, tap(Double, 0), tap(Take, 0))
		}
		k.Thrown = first * 7
		goesOn(t, k)
		v := k.Table()
		if k.Last().Over() {
			continue
		}
		says := strings.Join(v.Board.Legend, " ")
		for _, what := range []string{"A gammon counts double", "A backgammon counts three times", "The cube stood at 2."} {
			seen[what] = seen[what] || strings.Contains(says, what)
		}
		if !strings.Contains(v.Board.Note, "Last turn: ") || !strings.Contains(v.Said, " wins") {
			t.Errorf("%q over %q", v.Said, v.Board.Note)
		}
	}
	if !seen["The cube stood at 2."] || !seen["A gammon counts double"] {
		t.Errorf("seen: %v", seen)
	}
}

// Points over the length are told as they were won; of many games the last twelve are named.
func TestTheEndOfALongMatch(t *testing.T) {
	t.Parallel()
	k := begins(append([]kit.Tap{tap(OtherLength, 0)}, slices.Repeat([]kit.Tap{tap(SetPoints, 1)}, 6)...)...)
	for i := range 12 {
		next(gives(k, i%2, gammon.Single))
	}
	for gives(k, 1, gammon.Backgammon); !k.Last().Over(); gives(k, 1, gammon.Backgammon) {
		next(k)
	}
	under(t, k, "The last 12 games: ")
	under(t, k, "Points over the length are shown as they were won.")
	under(t, k, "Casual: no rating changed.")
}

// FR-063 and FR-078: both have to agree to stop, else to take a double back.
func TestStoppingAndWithdrawing(t *testing.T) {
	t.Parallel()
	k := begins()
	if acts, _ := k.Extras(); len(acts) != 2 || acts[1] != Stop {
		t.Errorf("the menu has %v", acts)
	}
	k.Turn(3, 1, "8/5 6/5")
	k.Do(Double, 0)
	if acts, labels := k.Extras(); len(acts) != 3 || acts[1] != Withdraw || labels[1] != "Take the double back" {
		t.Errorf("the menu has %v", labels)
	}
	k.Do(Withdraw, 0)
	says(t, k, "Player 2 asks to take the double back. Player 1?")
	k.Do(gamedesk.No, 0)
	says(t, k, "Does Player 1 take it?")
	does(k, tap(Withdraw, 0), tap(gamedesk.Yes, 0))
	says(t, k, "Player 2: roll or offer to double.")
	k.Do(Stop, 0)
	says(t, k, "Both players have to agree.")
	k.Do(gamedesk.No, 0)
	if k.Last().Over() {
		t.Error("it is stopped")
	}
	does(k, tap(Stop, 0), tap(gamedesk.Yes, 0))
	says(t, k, "The match was stopped. Nobody won it.")
	under(t, k, "No rating changed, since it was stopped.")
	if e := k.Ends(); e.Winner != played.Nobody || !e.Void {
		t.Errorf("%+v", e)
	}
	if acts, _ := k.Extras(); len(acts) != 0 {
		t.Errorf("the menu of one that is over has %v", acts)
	}
	k.Do(gamedesk.Delete, 0)
	k.Do(gamedesk.Yes, 0)
}

// FR-079, FR-087 and what the shared questions say here.
func TestMadeCasualAndDeleted(t *testing.T) {
	t.Parallel()
	k := begins(tap(SetKind, 1))
	k.Turn(3, 1, "8/5 6/5")
	has(t, k, false, gamedesk.TakeBack)
	k.Do(gamedesk.MakeCasual, 0)
	says(t, k, "Make this match casual?")
	under(t, k, "It then changes no rating, which cannot be undone.")
	k.Do(gamedesk.Yes, 0)
	has(t, k, true, gamedesk.TakeBack)
	k.Restart()
	has(t, k, true, gamedesk.TakeBack)
	if k.Last().Rated {
		t.Error("it is still rated")
	}
	k.Do(gamedesk.Delete, 0)
	k.Do(gamedesk.No, 0)
	if len(k.Games.Kept) != 1 {
		t.Error("deleted by a No")
	}
	does(k, tap(gamedesk.Delete, 0), tap(gamedesk.Yes, 0))
	if len(k.Games.Kept) != 0 || k.Page() != gamedesk.Front {
		t.Error("it is still there")
	}
}

// FR-050, FR-052 and FR-008: whose numbers the points have, whose side is near, whether the page turns.
func TestWhoseNumbers(t *testing.T) {
	t.Parallel()
	k := begins()
	k.Turn(3, 1, "8/5 6/5")
	k.Rolls(6, 4)
	under(t, k, "The points are numbered for whoever is to move.")
	if b := k.Table().Board; b.Counts != match.Second || b.Near != match.First || b.Pale != match.Second {
		t.Errorf("%+v", b)
	}
	k.Do(gamedesk.SetTurning, 1)
	if !k.Turned() {
		t.Error("the page is not turned to whoever moves")
	}
}
