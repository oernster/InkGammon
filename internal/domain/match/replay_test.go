package match

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"inkgammon/internal/domain/gammon"
)

// Each action is read from its text as it was.
func TestTextsOfActions(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"opening 5-3", "opening 3-5", "opening 4-4", "6-4", "13/7 6/4*", "bar/21(2)", gammon.NoStep, "double", "take", "pass", "withdraw",
		"player 1 resigns a single game", "player 2 resigns a backgammon", "accept", "refuse", "back to turn 12", "next game", "stopped"} {
		a, err := Read(text)
		if err != nil || Text(a) != text {
			t.Errorf("%q is read as %+v, %v", text, a, err)
		}
	}
	for _, text := range []string{"", "Double", "double ", "opening", "opening 7-1", "opening 53", "4-6", "back to turn ", "back to turn 012", "back to turn x", "player 3 resigns a gammon", "player 1 resigns a draw", "resign"} {
		if a, err := Read(text); err == nil {
			t.Errorf("%q is read as %+v", text, a)
		}
	}
}

// What cannot be read again is not done.
func TestActionsWithoutAText(t *testing.T) {
	t.Parallel()
	m, _ := New(Options{Length: 5})
	rolls := after(t, Options{Length: 5}, five)
	for _, c := range []struct {
		m Match
		a Action
	}{
		{m, Action{Kind: Opens, Dice: [2]int{7, 1}}},
		{rolls, Action{Kind: Rolls, Roll: gammon.Roll{High: 4, Low: 6}}},
		{rolls, Action{Kind: Rolls}},
		{rolls, Action{Kind: Resigns, Side: None, Level: gammon.Single}},
		{rolls, Action{Kind: Stops + 1}},
	} {
		if _, err := c.m.Play(c.a); err == nil {
			t.Errorf("%+v is done", c.a)
		}
	}
	if m.Can(Stops + 1) {
		t.Error("something unknown can be done")
	}
}

// FR-026, FR-037: a turn is whole, one without a step too.
func TestTurnsThatAreRefused(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, "opening 6-1")
	if err := refused(t, m, "13/7"); !errors.Is(err, ErrTurn) {
		t.Errorf("one die of two: %v", err)
	}
	for _, text := range []string{"13/8 8/7", "13/7* 8/7", "13/7 8/7 6/5"} {
		if err := refused(t, m, text); !errors.Is(err, gammon.ErrStep) {
			t.Errorf("%s: %v", text, err)
		}
	}
	if err := refused(t, m, gammon.NoStep); !errors.Is(err, ErrTurn) {
		t.Errorf("no step: %v", err)
	}
	shut, err := gammon.Set("bar1 6x5 5x3", "6x2 5x2 4x2 3x2 2x2 1x2")
	if err != nil {
		t.Fatal(err)
	}
	m = after(t, Options{Length: 5}, five+", 6-6")
	m.board = board(shut, Second)
	if m = then(t, m, gammon.NoStep, "3-1"); len(m.Game().Book) != 3 || m.Turn() != First {
		t.Errorf("shut out: %v", m.Game().Book)
	}
}

func TestAReplayNamesWhatIsWrong(t *testing.T) {
	t.Parallel()
	for name, texts := range map[string][]string{"action 1": {"6-4"}, "action 2": {"opening 6-1", "rubbish"}, "action 3": {"opening 6-1", "13/7 8/7", "7-7"}} {
		m, err := Replay(Options{Length: 5}, texts)
		if err == nil || err.Error()[:len(name)] != name || m.made != len(texts)-1 {
			t.Errorf("%v: %v after %d", texts, err, m.made)
		}
	}
}

// history is a game with three turns made and a fourth rolled.
const history = "opening 6-4, 24/18 18/14, 3-1, 8/5 6/5, 5-5, 13/8(2) 8/3(2), 2-1"

// FR-074, FR-076, FR-077.
func TestTheSameRollsAgain(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, history+", 13/11* 6/5, 4-2")
	turns, first := m.Returns()
	if len(turns) != 4 || first != 1 || turns[1].Move != 2 || turns[1].Roll.Text() != "3-1" {
		t.Errorf("the way back leads to %d turns from %d", len(turns), first)
	}
	back := then(t, m, "back to turn 2")
	if back.Phase() != Rolled || back.Turn() != Second || back.Roll().Text() != "3-1" || back.Board() != turns[1].Before || back.MayDouble() || len(back.Game().Book) != 5 {
		t.Errorf("back at %s", back.Roll().Text())
	}
	back = then(t, back, "13/10 10/9")
	for i, text := range []string{"5-5", "2-1", "4-2"} {
		due, ok := back.Due()
		if !ok || due.Text() != text || back.Turn() != sides[i%2] {
			t.Fatalf("turn %d has %v", i+3, due)
		}
		if err := refused(t, back, "6-6"); !errors.Is(err, ErrDice) {
			t.Errorf("other dice for turn %d: %v", i+3, err)
		}
		back = then(t, back, text)
		if turn := back.Game(); len(turn.Turns) != i+2 || back.moved != back.made-1 {
			t.Errorf("turn %d is another", i+3)
		}
		back = then(t, back, gammon.Text(back.Begins().Ends()[0].Steps))
	}
	if due, ok := back.Due(); ok {
		t.Errorf("a new turn has %v already", due)
	}
	if len(back.Game().Book) != 5 {
		t.Errorf("the book is %v", back.Game().Book)
	}
	if _, ok := m.Due(); ok {
		t.Error("a roll is due although it is thrown")
	}
}

// FR-078, FR-079.
func TestNotPastTheCube(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, five+", 6-4, 13/7 24/20, double, take, 3-1, 24/21 21/20")
	if turns, first := m.Returns(); len(turns) != 1 || first != 3 {
		t.Errorf("%d turns from %d can be gone back to", len(turns), first)
	}
	for _, text := range []string{"back to turn 2", "back to turn 4", "back to turn 0"} {
		if err := refused(t, m, text); !errors.Is(err, ErrReturn) {
			t.Errorf("%s: %v", text, err)
		}
	}
	back := then(t, m, "back to turn 3")
	if back.Cube() != (Cube{2, Second}) || back.Turn() != First {
		t.Errorf("back with the cube %+v", back.Cube())
	}
	rated := after(t, Options{Length: 5, Rated: true}, five)
	if err := refused(t, rated, "back to turn 1"); !errors.Is(err, ErrNow) {
		t.Errorf("back in a rated match: %v", err)
	}
	if err := refused(t, then(t, rated, "double"), "withdraw"); !errors.Is(err, ErrNow) {
		t.Errorf("an offer withdrawn in a rated match: %v", err)
	}
	if !rated.Casual().Can(Returns) || rated.Casual().Rated {
		t.Error("no way back once it is casual")
	}
	if next := after(t, Options{Length: 5}, five+", double, pass, next game, opening 6-1"); next.Can(Returns) {
		t.Error("back into the game before")
	}
}

// chance is something that can be done, by chance. Every step of a turn is checked.
func chance(t testing.TB, r *rand.Rand, m Match) Action {
	die := func() int { return 1 + r.IntN(gammon.Faces) }
	seldom := func() bool { return r.IntN(40) == 0 }
	switch m.Phase() {
	case Opening:
		return Action{Kind: Opens, Dice: [2]int{die(), die()}}
	case Doubled:
		return Action{Kind: []Kind{Takes, Takes, Passes, Withdraws}[r.IntN(4)]}
	case Resigning:
		return Action{Kind: []Kind{Refuses, Accepts}[r.IntN(2)]}
	case GameOver:
		return Action{Kind: Continues}
	}
	if turns, first := m.Returns(); len(turns) > 0 && seldom() {
		return Action{Kind: Returns, Turn: first + r.IntN(len(turns))}
	}
	if m.MayResign() && r.IntN(400) == 0 {
		return Action{Kind: Resigns, Side: sides[r.IntN(2)], Level: gammon.Levels[r.IntN(3)]}
	}
	if m.MayDouble() && seldom() {
		return Action{Kind: Doubles}
	}
	if m.Phase() == ToRoll {
		if due, ok := m.Due(); ok {
			return Action{Kind: Rolls, Roll: due}
		}
		roll, _ := gammon.Thrown(die(), die())
		return Action{Kind: Rolls, Roll: roll}
	}
	turn := m.Begins()
	for steps := turn.Next(); len(steps) > 0; steps = turn.Next() {
		var err error
		if turn, err = turn.Step(steps[r.IntN(len(steps))]); err != nil {
			t.Fatal(err)
		}
		if err := turn.Position().Check(); err != nil {
			t.Fatal(err)
		}
	}
	return Action{Kind: Moves, Steps: turn.Made()}
}

// FR-031: 10,000 games by chance keep to 15 checkers a side after every step; every match made again from its
// texts is the same.
func TestRandomGamesKeepFifteen(t *testing.T) {
	t.Parallel()
	const seeds, each = 10, 1000
	for seed := range uint64(seeds) {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 2))
			for games := 0; games < each; {
				o := Options{Length: r.IntN(Longest + 1)}
				m, _ := New(o)
				var texts []string
				for m.Phase() != Over {
					a := chance(t, r, m)
					next, err := m.Play(a)
					if err != nil {
						t.Fatalf("%v: %v", texts, err)
					}
					m, texts = next, append(texts, Text(a))
				}
				again, err := Replay(o, texts)
				if err != nil || !reflect.DeepEqual(again, m) || again.Winner() == None {
					t.Fatalf("made again it is another match, %v: %v", err, texts)
				}
				if m.cube.Value > 2*Longest {
					t.Errorf("the cube came to %d", m.cube.Value)
				}
				games += len(m.Games())
			}
		})
	}
}

// Text from a file makes a match as far as the rules allow it; it never stops the app.
func FuzzReplay(f *testing.F) {
	f.Add("double", "13/7 8/7", 5)
	f.Add("back to turn 1", "player 1 resigns a gammon", 0)
	f.Fuzz(func(t *testing.T, one, two string, length int) {
		for _, text := range []string{one, two} {
			if a, err := Read(text); err == nil && Text(a) != text {
				t.Errorf("%q is read as %+v", text, a)
			}
		}
		_, _ = Replay(Options{Length: length}, slices.Concat([]string{"opening 6-1"}, []string{one, two, "6-4", two, one}))
	})
}
