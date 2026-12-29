// Package network is a small feed forward network that judges positions: one hidden layer, an input for each fact
// about where the checkers stand, an output for each end of a game.
//
// Its file is plain. The first line is "inkgammon network 1", the second "inputs hidden outputs" as three
// numbers. Then come the weights as 32 bit floating point numbers, the lowest byte first: for each input those to
// every hidden unit, the threshold of each hidden unit, for each hidden unit those to every output, the threshold
// of each output. Nothing follows.
//
// A hidden unit is its threshold with its weighted inputs, 0 where that is below 0. The outputs become chances by
// the exponential of each over the sum of all.
package network

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
)

const (
	title = "inkgammon network 1\n"
	// widest is the most hidden units a file may have, a guard against one that is damaged.
	widest = 1024
	number = 4 // bytes
)

// ErrFile is a file that holds no network this app can use.
var ErrFile = errors.New("this is no network")

// Network is one. Nothing changes it but learning.
type Network struct {
	hidden int
	// in are the weights from each input to every hidden unit, out those from each hidden unit to every output.
	in, first []float32
	out, last []float32
}

// New is a network that knows nothing: chance, which gives numbers from 0 to 1, sets its weights near 0.
func New(hidden int, chance func() float64) *Network {
	n := empty(hidden)
	about := func(list []float32, width float64) {
		for i := range list {
			list[i] = float32((2*chance() - 1) * width)
		}
	}
	about(n.in, 1/math.Sqrt(active))
	about(n.out, 1/math.Sqrt(float64(hidden)))
	return n
}

func empty(hidden int) *Network {
	return &Network{hidden, make([]float32, Inputs*hidden), make([]float32, hidden), make([]float32, hidden*judge.Outcomes), make([]float32, judge.Outcomes)}
}

// Hidden is how many hidden units there are.
func (n *Network) Hidden() int { return n.hidden }

// lists are all the weights in the order of the file.
func (n *Network) lists() [][]float32 { return [][]float32{n.in, n.first, n.out, n.last} }

// File is the network as a file; Read reads it again.
func (n *Network) File() []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s%d %d %d\n", title, Inputs, n.hidden, judge.Outcomes)
	for _, list := range n.lists() {
		_ = binary.Write(&b, binary.LittleEndian, list)
	}
	return b.Bytes()
}

// Read is the network of a file. Every length in it is checked before it is believed.
func Read(file []byte) (*Network, error) {
	rest, ok := bytes.CutPrefix(file, []byte(title))
	line, body, whole := bytes.Cut(rest, []byte("\n"))
	var inputs, hidden, outputs int
	if _, err := fmt.Sscanf(string(line), "%d %d %d", &inputs, &hidden, &outputs); err != nil || !ok || !whole {
		return nil, fmt.Errorf("%w: its first lines are others", ErrFile)
	}
	if inputs != Inputs || outputs != judge.Outcomes || hidden < 1 || hidden > widest {
		return nil, fmt.Errorf("%w: %d inputs, %d hidden, %d outputs", ErrFile, inputs, hidden, outputs)
	}
	n := empty(hidden)
	if want := number * (len(n.in) + len(n.first) + len(n.out) + len(n.last)); len(body) != want {
		return nil, fmt.Errorf("%w: %d bytes of weights, not %d", ErrFile, len(body), want)
	}
	for _, list := range n.lists() {
		for i := range list {
			list[i] = math.Float32frombits(binary.LittleEndian.Uint32(body))
			if v := float64(list[i]); math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("%w: a weight is no number", ErrFile)
			}
			body = body[number:]
		}
	}
	return n, nil
}

// thought is what the network works with for one position after another.
type thought struct {
	facts  []fact
	hidden []float32
}

// Judge says the chances in each position.
func (n *Network) Judge(at []gammon.Position) []judge.Chances {
	out := make([]judge.Chances, len(at))
	t := thought{hidden: make([]float32, n.hidden)}
	for i, p := range at {
		if known, over := judge.Known(p); over {
			out[i] = known
			continue
		}
		out[i] = n.think(&t, p)
	}
	return out
}

// think runs one position through the network and leaves what each part of it made in t.
func (n *Network) think(t *thought, p gammon.Position) judge.Chances {
	t.facts = facts(p, t.facts[:0])
	h := t.hidden
	copy(h, n.first)
	for _, f := range t.facts {
		row := n.in[f.at*n.hidden:][:len(h)]
		for j := range h {
			h[j] += f.is * row[j]
		}
	}
	sums := [judge.Outcomes]float32(n.last)
	for j, v := range h {
		if v <= 0 {
			h[j] = 0
			continue
		}
		row := n.out[j*judge.Outcomes:][:judge.Outcomes]
		for k := range sums {
			sums[k] += v * row[k]
		}
	}
	return shares(sums)
}

// shares makes chances of the outputs.
func shares(sums [judge.Outcomes]float32) (c judge.Chances) {
	top := sums[0]
	for _, v := range sums {
		top = max(top, v)
	}
	var all float32
	for i, v := range sums {
		c[i] = float32(math.Exp(float64(v - top)))
		all += c[i]
	}
	for i := range c {
		c[i] /= all
	}
	return c
}
