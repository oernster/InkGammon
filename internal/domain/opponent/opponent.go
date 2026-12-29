// Package opponent is how the computer decides: which of the positions the rules found it plays to, whether it
// doubles, takes or accepts. It is handed the roll and never what comes after it. What is legal is not asked here.
package opponent

import (
	"slices"

	"inkgammon/internal/domain/cube"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
)

// Level is how well it plays. Each was measured against the one below it (TESTING.md).
type Level int

const (
	Beginner     Level = iota // a count of pips, points and blots, with large slips
	Intermediate              // the same count without them
	Advanced                  // the trained network, with small slips
	Expert                    // the same without them, looking a roll ahead
	Levels                    // the number of them
)

// Name is what a level is called.
func (l Level) Name() string {
	return [Levels]string{"Beginner", "Intermediate", "Advanced", "Expert"}[l]
}

// slips are the most by which a level misjudges the chance to win the match with a position.
var slips = [Levels]float64{Beginner: 0.25, Advanced: 0.05}

const (
	// looked is how many positions the Expert looks a roll ahead from and behind how much less chance to win the
	// match than the best one of them may seem to give at first.
	looked = 8
	behind = 0.08
)

// Mind is what decides: Trained is the network and Plain the count that needs none.
type Mind struct {
	Trained judge.Judge
	Plain   judge.Judge
	table   *cube.Table
}

// New is one.
func New(trained judge.Judge) *Mind { return &Mind{trained, judge.Plain{}, cube.NewTable()} }

// judge is who judges at a level.
func (m *Mind) judge(l Level) judge.Judge {
	if l < Advanced {
		return m.Plain
	}
	return m.Trained
}

// Task is a turn to choose: its ends, the game it is in and a number the slips come from.
type Task struct {
	Ends []gammon.End
	Game cube.Game
	Seed uint64
}

// Chooses answers which of the ends to play to. halted ends the look ahead early; the best so far is answered.
func (m *Mind) Chooses(l Level, t Task, halted func() bool) (int, error) {
	of, err := judge.After(m.judge(l), t.Ends)
	if err != nil {
		return 0, err
	}
	worth := make([]float64, len(of))
	for i, c := range of {
		worth[i] = m.table.Ends(t.Game, c) + slips[l]*share(t.Seed, i)
	}
	best := slices.Index(worth, slices.Max(worth))
	if l < Expert || len(of) == 1 {
		return best, nil
	}
	return m.ahead(t, worth, halted)
}

// ahead looks a roll ahead from the best few.
func (m *Mind) ahead(t Task, worth []float64, halted func() bool) (int, error) {
	order := make([]int, len(worth))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if worth[a] > worth[b] {
			return -1
		}
		return 1
	})
	best, most := order[0], -1.0
	for _, i := range order[:min(looked, len(order))] {
		if worth[order[0]]-worth[i] > behind {
			break
		}
		if t.Ends[i].Won() {
			return i, nil
		}
		w, whole, err := m.answered(t.Ends[i].Turned(), t.Game, halted)
		if err != nil {
			return 0, err
		}
		if !whole {
			break
		}
		if w > most {
			best, most = i, w
		}
	}
	return best, nil
}

// answered is what a position is worth to the side that left it once the other has played its best to each roll.
// It is not whole where it was halted.
func (m *Mind) answered(at gammon.Position, g cube.Game, halted func() bool) (worth float64, whole bool, err error) {
	theirs := g.Turned()
	for high := 1; high <= gammon.Faces; high++ {
		for low := 1; low <= high; low++ {
			if halted() {
				return 0, false, nil
			}
			roll, _ := gammon.Thrown(high, low)
			of, err := judge.After(m.Trained, gammon.Begin(at, roll).Ends())
			if err != nil {
				return 0, false, err
			}
			best := 0.0
			for _, c := range of {
				best = max(best, m.table.Ends(theirs, c))
			}
			ways := 2.0 // of the 36
			if roll.Double() {
				ways = 1
			}
			worth += ways / (gammon.Faces * gammon.Faces) * (1 - best)
		}
	}
	return worth, true, nil
}

// Doubles reports whether a side about to roll doubles; the game is as it sees it.
func (m *Mind) Doubles(l Level, at gammon.Position, g cube.Game) (bool, error) {
	c, err := judge.One(m.judge(l), at)
	return err == nil && m.table.Doubles(g, c), err
}

// Takes reports whether a double is taken that the side about to roll at a position offered; both are as that side
// sees them.
func (m *Mind) Takes(l Level, at gammon.Position, g cube.Game) (bool, error) {
	c, err := judge.One(m.judge(l), at)
	return err == nil && m.table.Takes(g, c), err
}

// Accepts reports whether losing a game at a level is accepted from the side that offers it: only where it can
// lose nothing worse.
func Accepts(offered gammon.Level, theirs gammon.Position) bool { return offered >= theirs.Risk() }

// share is a number from 0 to 1 that a seed gives the ith of several, always the same.
func share(seed uint64, i int) float64 {
	const step, one, two = 0x9e3779b97f4a7c15, 0xbf58476d1ce4e5b9, 0x94d049bb133111eb // of the splitmix64 generator
	z := seed + uint64(i+1)*step
	z = (z ^ z>>30) * one
	z = (z ^ z>>27) * two
	return float64((z^z>>31)>>11) / (1 << 53)
}
