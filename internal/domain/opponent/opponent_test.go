package opponent

import (
	"errors"
	"slices"
	"testing"

	"inkgammon/internal/domain/cube"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/match"
)

func at(t *testing.T, own, other string) gammon.Position {
	t.Helper()
	p, err := gammon.Set(own, other)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func ends(t *testing.T, p gammon.Position, high, low int) []gammon.End {
	t.Helper()
	roll, err := gammon.Thrown(high, low)
	if err != nil {
		t.Fatal(err)
	}
	return gammon.Begin(p, roll).Ends()
}

func never() bool { return false }

var single = cube.Game{Value: 1, Holder: cube.Nobody, One: true}

// told is a judge made up for a test.
type told func(gammon.Position) judge.Chances

func (f told) Judge(at []gammon.Position) (out []judge.Chances) {
	for _, p := range at {
		out = append(out, f(p))
	}
	return out
}

// broken answers with nothing after so many good answers.
type broken struct{ after *int }

func (b broken) Judge(at []gammon.Position) []judge.Chances {
	if *b.after--; *b.after < 0 {
		return nil
	}
	return judge.Plain{}.Judge(at)
}

func TestLevelsAreNamed(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for l := range Levels {
		seen[l.Name()] = true
	}
	if len(seen) != int(Levels) || Beginner.Name() != "Beginner" || Expert.Name() != "Expert" {
		t.Errorf("%v", seen)
	}
}

// Every level answers one of the ends for every roll of the start; the same question has the same answer.
func TestEveryLevelChooses(t *testing.T) {
	t.Parallel()
	m := New(judge.Plain{})
	for l := range Levels {
		for high := 1; high <= gammon.Faces; high++ {
			of := ends(t, gammon.Start(), high, 1)
			task := Task{Ends: of, Game: single, Seed: 5}
			i, err := m.Chooses(l, task, never)
			again, _ := m.Chooses(l, task, never)
			if err != nil || i < 0 || i >= len(of) || again != i {
				t.Errorf("%s with %d-1: %d then %d, %v", l.Name(), high, i, again, err)
			}
		}
	}
}

// The Beginner slips where the Intermediate does not.
func TestSlips(t *testing.T) {
	t.Parallel()
	m := New(judge.Plain{})
	of := ends(t, gammon.Start(), 4, 2)
	chosen := map[Level]map[int]bool{Beginner: {}, Intermediate: {}, Advanced: {}}
	for l, by := range chosen {
		for seed := range uint64(100) {
			i, err := m.Chooses(l, Task{Ends: of, Game: single, Seed: seed}, never)
			if err != nil {
				t.Fatal(err)
			}
			by[i] = true
		}
	}
	if b, i, a := len(chosen[Beginner]), len(chosen[Intermediate]), len(chosen[Advanced]); i != 1 || b <= a {
		t.Errorf("%d turns by the Beginner, %d by the Intermediate, %d by the Advanced", b, i, a)
	}
}

// A turn that ends the game is taken without a look ahead.
func TestTheExpertEndsTheGame(t *testing.T) {
	t.Parallel()
	of := append([]gammon.End{{Position: gammon.Start()}}, ends(t, at(t, "1x2", "1x2"), 1, 1)...)
	i, err := New(judge.Plain{}).Chooses(Expert, Task{Ends: of, Game: single}, func() bool { t.Error("it looks ahead"); return false })
	if err != nil || i != 1 {
		t.Errorf("%d, %v", i, err)
	}
}

// What the Expert chooses is best against the replies: no other of the ends it weighs is worth more a roll ahead.
func TestTheBestAgainstTheReplies(t *testing.T) {
	t.Parallel()
	m := New(judge.Plain{})
	of := ends(t, gammon.Start(), 6, 4)
	i, err := m.Chooses(Expert, Task{Ends: of, Game: single}, never)
	if err != nil {
		t.Fatal(err)
	}
	mine, whole, err := m.answered(of[i].Turned(), single, never)
	if err != nil || !whole {
		t.Fatal(whole, err)
	}
	glance, _ := m.Chooses(Advanced-1, Task{Ends: of, Game: single}, never)
	first, _, _ := m.answered(of[glance].Turned(), single, never)
	if mine < first {
		t.Errorf("%v is chosen where the first glance gives %v", mine, first)
	}
}

// FR-068: halted at once or in the middle, it answers the best so far.
func TestHalted(t *testing.T) {
	t.Parallel()
	m := New(judge.Plain{})
	task := Task{Ends: ends(t, gammon.Start(), 3, 1), Game: single}
	glance, _ := m.Chooses(Intermediate, task, never)
	if i, err := m.Chooses(Expert, task, func() bool { return true }); err != nil || i != glance {
		t.Errorf("%d, %v; the first glance is %d", i, err, glance)
	}
	asked := 0
	if i, err := m.Chooses(Expert, task, func() bool { asked++; return asked > 30 }); err != nil || i != glance {
		t.Errorf("after one position: %d, %v", i, err)
	}
}

// FR-065: a judge that fails is told of, whenever it does.
func TestAJudgeThatFails(t *testing.T) {
	t.Parallel()
	task := Task{Ends: ends(t, gammon.Start(), 3, 1), Game: single}
	for _, after := range []int{0, 1, 5} {
		m := New(broken{&after})
		if _, err := m.Chooses(Expert, task, never); !errors.Is(err, judge.ErrJudge) {
			t.Errorf("%v", err)
		}
	}
	none := 0
	m := New(broken{&none})
	if yes, err := m.Doubles(Expert, gammon.Start(), single); yes || err == nil {
		t.Error("it doubles on nothing")
	}
	if yes, err := m.Takes(Expert, gammon.Start(), single); yes || err == nil {
		t.Error("it takes on nothing")
	}
}

// FR-067: it passes at a chance of 5% where 25% is needed and takes at 40%.
func TestTheComputerAndTheCube(t *testing.T) {
	t.Parallel()
	far := cube.Game{Score: cube.Score{Own: 11, Other: 11}, Value: 1, Holder: cube.Middle}
	for win, takes := range map[float32]bool{.95: false, .6: true} {
		m := New(told(func(gammon.Position) judge.Chances { return judge.Chances{win, 0, 0, 1 - win} }))
		if got, err := m.Takes(Expert, gammon.Start(), far); err != nil || got != takes {
			t.Errorf("the other wins %v: taken %v, %v", win, got, err)
		}
	}
	for win, doubles := range map[float32]bool{.5: false, .75: true} {
		m := New(told(func(gammon.Position) judge.Chances { return judge.Chances{win, 0, 0, 1 - win} }))
		if got, err := m.Doubles(Advanced, gammon.Start(), far); err != nil || got != doubles {
			t.Errorf("at %v it doubles: %v, %v", win, got, err)
		}
	}
}

// FR-060: with none off and contact only a backgammon will do; with one off a single game.
func TestWhatResignationIsAccepted(t *testing.T) {
	t.Parallel()
	for own, least := range map[string]gammon.Level{"24x2 13x5 8x3 6x5": gammon.Backgammon, "24x1 6x13": gammon.Single} {
		theirs := at(t, own, "24x2 13x5 8x3 6x5")
		for _, l := range gammon.Levels {
			if got := Accepts(l, theirs); got != (l >= least) {
				t.Errorf("%s gives a %s: accepted %v", own, l.Name(), got)
			}
		}
	}
}

func TestStakes(t *testing.T) {
	t.Parallel()
	does := func(m match.Match, of ...match.Action) match.Match {
		for _, a := range of {
			next, err := m.Play(a)
			if err != nil {
				t.Fatal(err)
			}
			m = next
		}
		return m
	}
	five, err := match.New(match.Options{Length: 5})
	if err != nil {
		t.Fatal(err)
	}
	five = does(five, match.Action{Kind: match.Opens, Dice: [2]int{3, 1}})
	steps, err := gammon.Read("8/5 6/5")
	if err != nil {
		t.Fatal(err)
	}
	five = does(five, match.Action{Kind: match.Moves, Steps: steps}, match.Action{Kind: match.Doubles}, match.Action{Kind: match.Takes})
	want := cube.Game{Score: cube.Score{Own: 5, Other: 5}, Value: 2, Holder: cube.Own}
	if got := Stakes(five, match.First); got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
	if got := Stakes(five, match.Second); got != want.Turned() {
		t.Errorf("the other: %+v", got)
	}
	one, _ := match.New(match.Options{Length: match.One})
	if got := Stakes(one, match.First); !got.One || got.Holder != cube.Nobody {
		t.Errorf("a single game: %+v", got)
	}
}

// The numbers slips come from lie between 0 and 1 and are not all alike.
func TestShares(t *testing.T) {
	t.Parallel()
	var of []float64
	for i := range 1000 {
		of = append(of, share(9, i))
	}
	slices.Sort(of)
	if of[0] < 0 || of[999] >= 1 || of[250] > .35 || of[750] < .65 {
		t.Errorf("from %v to %v, quarters at %v and %v", of[0], of[999], of[250], of[750])
	}
}
