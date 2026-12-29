package judge

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"inkgammon/internal/domain/gammon"
)

func at(t *testing.T, own, other string) gammon.Position {
	t.Helper()
	p, err := gammon.Set(own, other)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// fixed answers the same to everything.
type fixed []Chances

func (f fixed) Judge([]gammon.Position) []Chances { return f }

// Table A.3 of the requirements: what a game that is over gives each side.
func TestAGameThatIsOver(t *testing.T) {
	t.Parallel()
	for other, want := range map[string]Chances{
		"14x1":      {1},
		"6x15":      {0, 1},
		"6x14 bar1": {0, 0, 1},
	} {
		p := at(t, "", other)
		if c, over := Known(p); !over || c != want {
			t.Errorf("%s: %v, %v", other, c, over)
		}
		if c, over := Known(p.Turned()); !over || c != want.Turned() {
			t.Errorf("%s from the other side: %v, %v", other, c, over)
		}
	}
	if c, over := Known(gammon.Start()); over || c != (Chances{}) {
		t.Errorf("the start is over: %v", c)
	}
}

func TestWhatChancesAre(t *testing.T) {
	t.Parallel()
	c := Chances{.4, .18, .02, .3, .09, .01}
	if w := c.Win(); math.Abs(float64(w)-.6) > 1e-6 {
		t.Errorf("won %v", w)
	}
	// FR-134's example: 0.4 + 0.36 + 0.06 - 0.3 - 0.18 - 0.03.
	if p := c.Points(); math.Abs(float64(p)-.31) > 1e-6 {
		t.Errorf("%v points", p)
	}
	nan := float32(math.NaN())
	for _, bad := range []Chances{{}, {.5}, {1.5, -.5}, {nan, 1}} {
		if bad.Sound() {
			t.Errorf("%v is taken for sound", bad)
		}
	}
	if !c.Sound() || !c.Turned().Sound() {
		t.Error("sound chances are refused")
	}
}

// Whatever stands on the board, the plain count gives chances: over games played at random to their ends.
func TestThePlainCountIsSound(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(1, 2))
	die := func() int { return 1 + r.IntN(gammon.Faces) }
	for range 40 {
		p := gammon.Start()
		for !p.Turned().Won() {
			roll, _ := gammon.Thrown(die(), die())
			ends := gammon.Begin(p, roll).Ends()
			of, err := After(Plain{}, ends)
			if err != nil {
				t.Fatal(err)
			}
			i := r.IntN(len(ends))
			if one, err := One(Plain{}, ends[i].Turned()); err != nil || !near4(one.Turned(), of[i]) {
				t.Fatalf("alone %v, %v; among others %v", one.Turned(), err, of[i])
			}
			p = ends[i].Turned()
		}
	}
}

func near4(a, b Chances) bool {
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > 1e-4 {
			return false
		}
	}
	return true
}

// The count prefers what a player knows to be better.
func TestWhatThePlainCountPrefers(t *testing.T) {
	t.Parallel()
	const start, race = "24x2 13x5 8x3 6x5", "5x5 4x5 3x5"
	for what, c := range map[string]struct{ good, against, bad, facing string }{
		"fewer pips in a race":        {race, race, "6x5 5x5 4x5", race},
		"a point made at home":        {"24x2 13x5 8x2 6x4 5x2", start, "24x2 13x5 8x3 6x3 5x1 4x1", start},
		"no wall of the other's":      {start, start, start, "24x2 13x3 8x3 6x3 7x2 5x2"},
		"few on the lowest in a race": {"4x5 3x5 2x5", race, "6x5 2x5 1x5", race},
	} {
		a, errA := One(Plain{}, at(t, c.good, c.against))
		b, errB := One(Plain{}, at(t, c.bad, c.facing))
		if errA != nil || errB != nil || a.Points() <= b.Points() {
			t.Errorf("%s: %v (%v) against %v (%v)", what, a, errA, b, errB)
		}
	}
	// Ten off on the other side leave no gammon to win.
	if c, err := One(Plain{}, at(t, "6x5 5x5 4x5", "6x5")); err != nil || c[1] != 0 || c[2] != 0 || c[4] == 0 {
		t.Errorf("%v, %v", c, err)
	}
}

// FR-065: an answer that cannot be is found out.
func TestAJudgeThatCannotBeRight(t *testing.T) {
	t.Parallel()
	roll, _ := gammon.Thrown(3, 1)
	ends := gammon.Begin(gammon.Start(), roll).Ends()
	for what, f := range map[string]fixed{"none": {}, "too few": {{1}}, "unsound": make(fixed, len(ends))} {
		if _, err := After(f, ends); !errors.Is(err, ErrJudge) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if _, err := One(fixed{}, gammon.Start()); !errors.Is(err, ErrJudge) {
		t.Errorf("one: %v", err)
	}
}
