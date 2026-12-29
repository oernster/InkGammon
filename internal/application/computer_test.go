package application_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	kit "remarkablepro-common/application/gamedesk/sample"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/application/training"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

func against(l opponent.Level, of ...kit.Tap) *sample.Kit {
	return begins(append([]kit.Tap{tap(gamedesk.SeatMachine, 1), tap(gamedesk.SeatLevel, int(opponent.Levels)+int(l))}, of...)...)
}

// told is a judge that gives the same chances of whatever it is asked.
type told judge.Chances

func (f told) Judge(at []gammon.Position) (out []judge.Chances) {
	for range at {
		out = append(out, judge.Chances(f))
	}
	return out
}

// badly is a judge that does as it is told.
type badly func(at []gammon.Position) []judge.Chances

func (f badly) Judge(at []gammon.Position) []judge.Chances { return f(at) }

func never() bool { return false }

// at once is a wait that is over, forever one that never is.
func atOnce(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- time.Time{}
	return c
}

func forever(time.Duration) <-chan time.Time { return nil }

// FR-064: it rolls as a person does, its roll is saved before it is handed over, its turn shows with its marks.
func TestTheComputersTurn(t *testing.T) {
	t.Parallel()
	k := against(opponent.Expert)
	if k.Thinks() {
		t.Fatal("it does something in the other's turn")
	}
	if v := k.Table(); v.Plates[1].Under != "Expert, 0 of 5" || !v.Live {
		t.Errorf("%+v", v.Plates[1])
	}
	k.Turn(3, 1, "8/5 6/5")
	says(t, k, "The computer is about to roll.")
	j, ok := k.Job()
	if !ok || j.Asks != Doubles || j.Roll != (gammon.Roll{}) || j.Level != opponent.Expert {
		t.Fatalf("%+v, %v", j, ok)
	}
	k.Next = []int{6, 2}
	k.Took(j, Decision{}, nil)
	text(t, k, "6-2")
	says(t, k, "The computer has 6-2 and is thinking.")
	has(t, k, true, gamedesk.MoveNow, gamedesk.TakeBack)
	k.Do(Point, 24)
	k.Do(Roll, 0)
	if j, ok = k.Job(); !ok || j.Asks != Turns || j.Roll.Text() != "6-2" || j.At != k.Table().Board.At.For(match.Second) {
		t.Fatalf("%+v, %v", j, ok)
	}
	k.Thinks()
	under(t, k, "Last turn: Computer, 6-2: ")
	if len(signs(k, Came)) == 0 {
		t.Error("its turn has no marks")
	}
	if rows := does(k, tap(GoTurns, 0)).Turns(9, 9).Rows; rows[1].Back != 0 || rows[0].Back != 1 {
		t.Errorf("%+v", rows)
	}
}

// FR-065: rubbish, silence, a breakdown, an answer to an older state and one the rules do not know.
func TestAnEngineThatFails(t *testing.T) {
	t.Parallel()
	silent := make(chan bool)
	t.Cleanup(func() { close(silent) })
	for what, c := range map[string]struct {
		judge badly
		after func(time.Duration) <-chan time.Time
	}{
		"rubbish":     {func([]gammon.Position) []judge.Chances { return nil }, forever},
		"a breakdown": {func([]gammon.Position) []judge.Chances { panic("boom") }, forever},
		"silence":     {func([]gammon.Position) []judge.Chances { <-silent; return nil }, atOnce},
	} {
		k := against(opponent.Expert)
		k.Turn(3, 1, "8/5 6/5")
		thinker := NewThinker(opponent.New(c.judge), c.after)
		for range 2 {
			j, _ := k.Job()
			d, err := thinker.Think(j, never)
			if err != nil || d.Fault == "" {
				t.Errorf("%s: %+v, %v", what, d, err)
			}
			k.Took(j, d, err)
			says(t, k, "The computer's judge failed: pips and single checkers alone decided.")
		}
		if n := len(k.Last().Moves); n != 4 || Check(k.Last()) != nil {
			t.Errorf("%s: %d things done, %v", what, n, Check(k.Last()))
		}
	}

	k := against(opponent.Expert)
	k.Turn(3, 1, "8/5 6/5")
	old, _ := k.Job()
	k.Do(gamedesk.TakeBack, 0)
	k.Took(old, Decision{Yes: true}, nil)
	text(t, k, "back to turn 1")
	k.Moves("24/20")
	j, _ := k.Job()
	k.Took(old, Decision{Yes: true}, nil)
	text(t, k, "24/21 21/20")
	k.Took(j, Decision{}, errDisk)
	says(t, k, "could not find a move")
	if _, ok := k.Job(); ok {
		t.Error("it goes on after a fault")
	}
	k.Do(gamedesk.TryAgain, 0)
	j, _ = k.Job()
	k.Took(j, Decision{}, nil)
	j, _ = k.Job()
	k.Took(j, Decision{Steps: []gammon.Step{{From: 1, To: 0}}}, nil)
	says(t, k, "could not be saved")
	if _, ok := k.Job(); ok {
		t.Error("it answers the same again")
	}
	k.Do(gamedesk.TryAgain, 0)
	k.Thinks()
	if Check(k.Last()) != nil || k.Table().Board.Acts != match.First {
		t.Errorf("%s: %v", k.Text(), Check(k.Last()))
	}
}

// FR-067: it doubles, takes and passes by its chances and the score.
func TestTheComputerAndTheCube(t *testing.T) {
	t.Parallel()
	k := against(opponent.Expert)
	k.Mind = opponent.New(told{.78, 0, 0, .22})
	k.Turn(3, 1, "8/5 6/5")
	k.Thinks()
	text(t, k, "double")
	says(t, k, "Computer doubles, from 1 to 2. Does Player 1 take it?")
	has(t, k, true, Take, Pass)
	if acts, _ := k.Extras(); len(acts) != 2 {
		t.Errorf("its double can be taken back: %v", acts)
	}
	for win, want := range map[float32]string{.95: "pass", .55: "take"} {
		k = against(opponent.Expert)
		k.Turn(3, 1, "8/5 6/5")
		k.Mind = opponent.New(told{.5, 0, 0, .5})
		k.Thinks()
		k.Thinks()
		k.Do(Double, 0)
		says(t, k, "Does Computer take it?")
		has(t, k, false, Take, Pass)
		k.Mind = opponent.New(told{win, 0, 0, 1 - win})
		k.Thinks()
		text(t, k, want)
	}
	// Once the cube is the other's it can only roll, which asks no judge.
	k.Turn(6, 5, "24/13")
	j, _ := k.Job()
	if j.Asks == Doubles && !k.Table().Board.HasCube {
		t.Errorf("%+v", j)
	}
	one := against(opponent.Expert, tap(SetLength, toOne))
	one.Turn(3, 1, "8/5 6/5")
	if j, _ = one.Job(); j.Asks != Rolls {
		t.Errorf("a match to one point: %+v", j)
	}
	if d, err := NewThinker(opponent.New(badly(nil)), forever).Think(j, never); err != nil || d.Yes || d.Fault != "" {
		t.Errorf("%+v, %v", d, err)
	}
}

// FR-059 and FR-060 against the computer, which asks for the worst that can still happen.
func TestResigningAgainstTheComputer(t *testing.T) {
	t.Parallel()
	k := against(opponent.Beginner)
	k.Rolls(3, 1)
	k.Do(gamedesk.Resign, 0)
	under(t, k, "The computer is asked next and may refuse.")
	k.Do(Concede, int(gammon.Single))
	says(t, k, "The computer refuses: it may still win a backgammon.")
	k.Do(gamedesk.Resign, 0)
	k.Do(Concede, int(gammon.Backgammon))
	says(t, k, "Player 1 resigned a backgammon. Computer gets 3 points.")
	next(k)
	does(k, tap(Stop, 0))
	if said := k.Table().Said; said != "Stop this match for good?" {
		t.Errorf("%q", said)
	}
	k.Do(gamedesk.Yes, 0)
	under(t, k, "since it was stopped")
	k = against(opponent.Beginner, tap(SetLength, oneGame))
	k.Rolls(3, 1)
	does(k, tap(gamedesk.Resign, 0), tap(Concede, int(gammon.Backgammon)))
	under(t, k, "Matches against the computer change no rating.")
	if v := k.Table(); v.Plates[1].Under != "Beginner" && !strings.HasPrefix(v.Plates[1].Under, "Beginner") {
		t.Errorf("%+v", v.Plates[1])
	}
}

// FR-065: a file that holds no network leaves the plain count to every level.
func TestAMindFromAFile(t *testing.T) {
	t.Parallel()
	net, err := training.Begin(nil, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := NewMind(net.File()); err != nil || m.Trained == (judge.Plain{}) {
		t.Errorf("%T, %v", m.Trained, err)
	}
	if m, err := NewMind([]byte("no network")); err == nil || m.Trained != (judge.Plain{}) {
		t.Errorf("%T, %v", m.Trained, err)
	}
}

// FR-068: halted at once it answers with a legal turn.
func TestPlayNow(t *testing.T) {
	t.Parallel()
	k := against(opponent.Expert)
	k.Turn(3, 1, "8/5 6/5")
	j, _ := k.Job()
	k.Took(j, Decision{}, nil)
	j, _ = k.Job()
	d, err := NewThinker(k.Mind, forever).Think(j, func() bool { return true })
	k.Took(j, d, err)
	if err != nil || d.Fault != "" || Check(k.Last()) != nil || k.Table().Board.Acts != match.First {
		t.Errorf("%+v, %v", d, err)
	}
}

// Whole matches of a person's taps against each level hold together to the last roll.
func TestMatchesAgainstEveryLevel(t *testing.T) {
	t.Parallel()
	for l := range opponent.Levels {
		k := against(l, tap(SetLength, toThree))
		for i := 0; !k.Last().Over() && i < 2000; i++ {
			if k.Thinks() {
				continue
			}
			v := k.Table()
			switch {
			case len(v.Answers) > 0:
				k.Do(Take, 0)
			case len(v.Buttons) > 0 && v.Buttons[0].Strong:
				k.Do(v.Buttons[0].Act, 0)
			default:
				roll, _ := gammon.Thrown(v.Board.Dice[0].Value, v.Board.Dice[1].Value)
				k.Moves(gammon.Text(gammon.Begin(v.Board.At.For(match.First), roll).Ends()[0].Steps))
			}
		}
		if err := Check(k.Last()); err != nil || !k.Last().Over() {
			t.Errorf("%s: %v, over %v", l.Name(), err, k.Last().Over())
		}
	}
}
