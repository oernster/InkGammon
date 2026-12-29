package cube

import (
	"math"
	"testing"

	"inkgammon/internal/domain/judge"
)

// single are the chances of a game without gammons.
func single(win float32) judge.Chances { return judge.Chances{win, 0, 0, 1 - win} }

func at(own, other int) Score { return Score{Own: own, Other: other} }

func near(t *testing.T, what string, got, want, by float64) {
	t.Helper()
	if math.Abs(got-want) > by {
		t.Errorf("%s is %.4f, not %.4f", what, got, want)
	}
}

func TestTheTableHoldsTogether(t *testing.T) {
	t.Parallel()
	table := NewTable()
	for own := 1; own <= longest; own++ {
		near(t, "an even score", table.Match(at(own, own)), even, 1e-9)
		for other := 1; other <= longest; other++ {
			for _, crawford := range []bool{false, true} {
				s := Score{own, other, crawford}
				here := table.Match(s)
				near(t, "both sides together", here+table.Match(s.turned()), 1, 1e-9)
				if own > 1 && other > 1 && !crawford && table.Match(s.after(1, true)) <= here {
					t.Errorf("%+v: a point is worth nothing", s)
				}
			}
		}
	}
	near(t, "a match won", table.Match(at(-2, 3)), 1, 0)
	near(t, "a match lost", table.Match(at(3, 0)), 0, 0)
	// By hand: half of the games are won, of which those that are no gammon lead to 1 and 1.
	near(t, "2 behind in the Crawford game", table.Match(at(2, 1)), even*((1-Gammons)*even+Gammons), 1e-9)
	near(t, "2 behind after it", table.Match(Score{2, 1, true}), even, 1e-9)
}

// FR-067.
func TestTakingAndPassing(t *testing.T) {
	t.Parallel()
	table := NewTable()
	g := Game{Score: at(longest, longest), Value: 1, Holder: Middle}
	for _, c := range []struct {
		others float32 // the chance of the side that answers
		takes  bool
	}{{0.05, false}, {0.15, false}, {0.3, true}, {0.4, true}} {
		if got := table.Takes(g, single(1-c.others)); got != c.takes {
			t.Errorf("with a chance of %v it takes: %v", c.others, got)
		}
	}
	// A point from the end whoever is behind has nothing to lose by a double that is taken.
	behind := Game{Score: Score{4, 1, true}, Value: 1, Holder: Middle}
	if !table.Doubles(behind, single(0.5)) {
		t.Error("the side behind does not double after the Crawford game")
	}
	// Three behind, a double costs the side that is a point from the end nothing: it may always take.
	if g := (Game{Score: Score{3, 1, true}, Value: 1, Holder: Middle}); table.cash(g, Prospects{Win: 0.5}) != 1 {
		t.Error("a double there is passed")
	}
	// With 2 to go each, the last roll: 1 in 4 is enough where the cube is dead once taken.
	last := Game{Score: at(2, 2), Value: 1, Holder: Middle}
	near(t, "the point from which to pass", table.cash(last, Prospects{Win: 0.5}), 1-table.Match(at(2, 1)), 1e-9)
}

func TestDoubling(t *testing.T) {
	t.Parallel()
	table := NewTable()
	g := Game{Score: at(9, 9), Value: 1, Holder: Middle}
	for _, c := range []struct {
		name string
		game Game
		at   judge.Chances
		want bool
	}{
		{"an even game", g, single(0.5), false},
		{"a clear lead", g, single(0.77), true},
		{"a game all but won", g, single(0.95), true},
		{"a gammon to play for", g, judge.Chances{0.2, 0.78, 0.01, 0.01}, false},
		{"a cube that is dead", Game{Score: at(2, 9), Value: 2, Holder: Own}, single(0.8), false},
	} {
		if got := table.Doubles(c.game, c.at); got != c.want {
			t.Errorf("%s: doubled %v", c.name, got)
		}
	}
}

// Whoever holds the cube is better off for it, never worse than with none in the game.
func TestWhoHoldsTheCube(t *testing.T) {
	t.Parallel()
	table := NewTable()
	for win := 0.0; win <= 1; win += 0.05 {
		p := Prospects{Win: win, Gammon: 0.2, Lost: 0.2}
		of := func(h Holder) float64 { return table.Worth(Game{Score: at(7, 5), Value: 2, Holder: h}, p) }
		if own, none, other := of(Own), of(Nobody), of(Other); own < none-1e-9 || other > none+1e-9 {
			t.Errorf("at %.2f: %.3f with it, %.3f without, %.3f against it", win, own, none, other)
		}
		g := Game{Score: at(7, 5), Value: 1, Holder: Middle}
		near(t, "both sides of a game", table.Worth(g, p)+table.Worth(g.Turned(), p.turned()), 1, 1e-9)
	}
	// Where nearly all is won or lost by gammons both may do well to double at once.
	for _, s := range []Score{at(2, 2), at(3, 2), at(4, 4), at(9, 3)} {
		for _, gammon := range []float64{0, 0.5, 1} {
			g := Game{Score: s, Value: 1, Holder: Middle}
			p := Prospects{Win: 0.5, Gammon: gammon, Lost: gammon}
			if w := table.Worth(g, p); w < 0 || w > 1 {
				t.Errorf("%+v with gammons of %v is worth %v", s, gammon, w)
			}
		}
	}
	near(t, "the last game", table.Worth(Game{Score: at(1, 1), Value: 1, Holder: Middle}, Prospects{Win: 0.3}), 0.3, 1e-9)
}

func TestWhatAGameIsWorthByItsEnds(t *testing.T) {
	t.Parallel()
	table := NewTable()
	c := judge.Chances{0.4, 0.18, 0.02, 0.3, 0.09, 0.01}
	near(t, "one game", table.Ends(Game{One: true}, c), 0.6, 1e-6)
	near(t, "a match to one point", table.Ends(Game{Score: at(1, 1), Value: 1}, c), 0.6, 1e-6)
	near(t, "a game that is lost", Of(judge.Chances{0, 0, 0, 1}).Gammon, 0, 0)
	p := Of(c)
	near(t, "the share of gammons won", p.Gammon, 1./3, 1e-6)
	near(t, "the share lost", p.Lost, 0.25, 1e-6)
}
