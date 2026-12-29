package network

import (
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
)

// Lesson is what a network learns from: how a game played by itself went.
type Lesson struct {
	// At are the positions in which each side was about to roll, one after another, the sides by turns.
	At []gammon.Position
	// End are the chances as the game ended, for the side that would have rolled next.
	End judge.Chances
}

// Learn moves the weights so that each position is judged a little more as the next one of its game was, the
// last as the game ended (temporal difference learning). rate is how far they move. trust, from 0 to 1, is how
// much of the end itself reaches back beyond the next position.
func (n *Network) Learn(l Lesson, rate, trust float32) {
	t := thought{hidden: make([]float32, n.hidden)}
	next := l.End
	for i := len(l.At) - 1; i >= 0; i-- {
		aim := next.Turned()
		is := n.think(&t, l.At[i])
		n.move(&t, is, aim, rate)
		for k := range next {
			next[k] = trust*aim[k] + (1-trust)*is[k]
		}
	}
}

// move is one step down the slope of the error in one position.
func (n *Network) move(t *thought, is, aim judge.Chances, rate float32) {
	var off [judge.Outcomes]float32
	for k := range off {
		off[k] = rate * (aim[k] - is[k])
		n.last[k] += off[k]
	}
	back := make([]float32, n.hidden)
	for j, v := range t.hidden {
		if v == 0 {
			continue
		}
		row := n.out[j*judge.Outcomes:][:judge.Outcomes]
		for k := range off {
			back[j] += off[k] * row[k]
			row[k] += off[k] * v
		}
		n.first[j] += back[j]
	}
	for _, f := range t.facts {
		row := n.in[f.at*n.hidden:][:len(back)]
		for j, b := range back {
			row[j] += f.is * b
		}
	}
}

// Copy is one that learns apart from this. Mean is the mean of several of the same size.
func (n *Network) Copy() *Network { return Mean([]*Network{n}) }

func Mean(of []*Network) *Network {
	out := empty(of[0].hidden)
	share := 1 / float32(len(of))
	for _, n := range of {
		for i, list := range n.lists() {
			to := out.lists()[i]
			for j, v := range list {
				to[j] += share * v
			}
		}
	}
	return out
}
