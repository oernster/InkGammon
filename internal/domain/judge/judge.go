// Package judge says how likely each end of a game is from a position. It knows nothing of the cube or the score
// and never what is legal: it is asked about positions the rules found.
package judge

import (
	"errors"
	"math"

	"inkgammon/internal/domain/gammon"
)

// Outcomes is how many ends a game has: a single game, a gammon and a backgammon, won or lost.
const Outcomes = 6

// lost is where the ends that are lost begin.
const lost = Outcomes / 2

// Chances are those of each end, the three that are won first. They do not overlap and add up to 1.
type Chances [Outcomes]float32

// Judge says the chances in positions, each for the side about to roll. It is asked about many at once.
type Judge interface {
	Judge(at []gammon.Position) []Chances
}

// Turned are the chances of the other side.
func (c Chances) Turned() Chances { return Chances{c[3], c[4], c[5], c[0], c[1], c[2]} }

// Win is the chance to win at all.
func (c Chances) Win() float32 { return c[0] + c[1] + c[2] }

// Points are those a game without a cube is worth, from -3 to 3.
func (c Chances) Points() float32 { return c[0] + 2*c[1] + 3*c[2] - c[3] - 2*c[4] - 3*c[5] }

// Sound reports whether they are chances at all: none below 0 and all of them together 1.
func (c Chances) Sound() bool {
	const near = 1e-3
	sum := 0.0
	for _, one := range c {
		if !(one >= 0) { // also what is no number
			return false
		}
		sum += float64(one)
	}
	return math.Abs(sum-1) < near
}

// Known are the chances once either side has borne off its last checker.
func Known(p gammon.Position) (c Chances, over bool) {
	switch {
	case p.Won():
		c[p.Other.Lost()-gammon.Single] = 1
	case p.Turned().Won():
		c[lost+p.Own.Lost()-gammon.Single] = 1
	default:
		return c, false
	}
	return c, true
}

// ErrJudge is a judge whose answer cannot be right.
var ErrJudge = errors.New("the judge gave no sound chances")

// asks has a judge answer and refuses what cannot be: too few answers, else chances that are none.
func asks(j Judge, at []gammon.Position) ([]Chances, error) {
	out := j.Judge(at)
	if len(out) != len(at) {
		return nil, ErrJudge
	}
	for _, c := range out {
		if !c.Sound() {
			return nil, ErrJudge
		}
	}
	return out, nil
}

// One are the chances of the side about to roll in a single position.
func One(j Judge, at gammon.Position) (Chances, error) {
	out, err := asks(j, []gammon.Position{at})
	if err != nil {
		return Chances{}, err
	}
	return out[0], nil
}

// After are the chances of the side that moved in each position its turn can end in.
func After(j Judge, ends []gammon.End) ([]Chances, error) {
	at := make([]gammon.Position, len(ends))
	for i, e := range ends {
		at[i] = e.Turned()
	}
	out, err := asks(j, at)
	for i := range out {
		e := ends[i]
		if known, over := Known(e.Position); over {
			out[i] = known
			continue
		}
		out[i] = out[i].Turned()
	}
	return out, err
}
