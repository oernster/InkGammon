package cube

import "inkgammon/internal/domain/judge"

// Holder is who may double next.
type Holder int

const (
	Middle Holder = iota // either
	Own
	Other
	Nobody // the game has no cube
)

func (h Holder) turned() Holder {
	switch h {
	case Own:
		return Other
	case Other:
		return Own
	}
	return h
}

// Game is a game of a match as one side sees it: the score, what the cube counts and who holds it. One is a game
// that is no part of a match, where winning is all.
type Game struct {
	Score  Score
	Value  int
	Holder Holder
	One    bool
}

// Turned is the game as the other side sees it.
func (g Game) Turned() Game {
	g.Score, g.Holder = g.Score.turned(), g.Holder.turned()
	return g
}

// Prospects are how likely a side is to win the game and how much of what it wins or loses is a gammon.
type Prospects struct{ Win, Gammon, Lost float64 }

// Of makes them of six chances, a backgammon counting as a gammon.
func Of(c judge.Chances) Prospects {
	win := float64(c.Win())
	share := func(of float32, all float64) float64 {
		if all <= 0 {
			return 0
		}
		return min(1, float64(of)/all)
	}
	return Prospects{win, share(c[1]+c[2], win), share(c[4]+c[5], 1-win)}
}

func (p Prospects) turned() Prospects { return Prospects{1 - p.Win, p.Lost, p.Gammon} }

// Ends is the chance to win the match with the game's six ends as likely as they are and the cube left alone.
func (t *Table) Ends(g Game, c judge.Chances) float64 {
	if g.One {
		return float64(c.Win())
	}
	sum := 0.0
	for i, chance := range c {
		won := i < judge.Outcomes/2
		level := i%(judge.Outcomes/2) + 1
		sum += float64(chance) * t.Match(g.Score.after(level*g.Value, won))
	}
	return sum
}

// won and lost are the chances to win the match once this game is one or the other, a share of such games being gammons.
func (t *Table) won(g Game, gammon float64) float64 {
	return (1-gammon)*t.Match(g.Score.after(g.Value, true)) + gammon*t.Match(g.Score.after(2*g.Value, true))
}

func (t *Table) lost(g Game, gammon float64) float64 {
	return (1-gammon)*t.Match(g.Score.after(g.Value, false)) + gammon*t.Match(g.Score.after(2*g.Value, false))
}

// passed is that chance once the other side has passed a double.
func (t *Table) passed(g Game) float64 { return t.Match(g.Score.after(g.Value, true)) }

// cash is the chance to win the game from which the other side does as well to pass, were the cube turned at the
// best of moments; 1 where it never does or where doubling brings nothing.
func (t *Table) cash(g Game, p Prospects) float64 {
	if g.Value >= g.Score.Own {
		return 1
	}
	taken := g.Turned()
	taken.Value, taken.Holder = 2*g.Value, Own
	theirs := p.turned()
	low, high := t.lost(taken, theirs.Lost), t.won(taken, theirs.Gammon)
	from := t.cash(taken, theirs)
	if from < 1 {
		high = t.passed(taken)
	}
	pass := 1 - t.passed(g)
	if low >= pass {
		return 1
	}
	return 1 - from*(pass-low)/(high-low)
}

// Worth is the chance to win the match with a game as it stands.
func (t *Table) Worth(g Game, p Prospects) float64 {
	low, high := t.lost(g, p.Lost), t.won(g, p.Gammon)
	dead := between(low, high, p.Win)
	from, to := 0.0, 1.0
	if g.Holder == Own || g.Holder == Middle {
		to = t.cash(g, p)
	}
	if g.Holder == Other || g.Holder == Middle {
		from = 1 - t.cash(g.Turned(), p.turned())
	}
	under, over := low, high // the match at those two places
	if from > 0 {
		under = 1 - t.passed(g.Turned())
	}
	if to < 1 {
		over = t.passed(g)
	}
	live := 0.0
	switch {
	case p.Win < from:
		live = between(low, under, p.Win/from)
	case p.Win > to:
		live = between(over, high, (p.Win-to)/(1-to))
	default:
		live = between(under, over, (p.Win-from)/(to-from))
	}
	return efficiency*live + (1-efficiency)*dead
}

func between(low, high, at float64) float64 { return low + (high-low)*at }

// taken is the game once a double of the side asked about has been taken.
func (g Game) taken() Game {
	g.Value, g.Holder = 2*g.Value, Other
	return g
}

// Doubles reports whether a side that may double does better to: the other then does what is worst for it. A side
// that wins more by playing on for a gammon does not.
func (t *Table) Doubles(g Game, c judge.Chances) bool {
	p := Of(c)
	return min(t.Worth(g.taken(), p), t.passed(g)) > t.Worth(g, p)
}

// Takes reports whether the other side does better to take a double of the side the chances are for.
func (t *Table) Takes(g Game, c judge.Chances) bool { return t.Worth(g.taken(), Of(c)) <= t.passed(g) }
