// Package training teaches a network by letting it play itself and measures how strong one player is against
// another. The app itself never does either: the commands train and strength do.
package training

import (
	"math"
	"math/rand/v2"
	"sync"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/network"
)

// Player chooses one of the positions a turn can end in.
type Player func(ends []gammon.End) gammon.End

// By plays what a judge gives the most points, without a cube.
func By(j judge.Judge) Player {
	return func(ends []gammon.End) gammon.End {
		best, most := 0, float32(math.Inf(-1))
		of, _ := judge.After(j, ends)
		for i, c := range of {
			if v := c.Points(); v > most {
				best, most = i, v
			}
		}
		return ends[best]
	}
}

// die is a throw.
func die(r *rand.Rand) int { return 1 + r.IntN(gammon.Faces) }

// opening is a first roll, in which the dice differ.
func opening(r *rand.Rand) gammon.Roll {
	for {
		if roll, _ := gammon.Thrown(die(r), die(r)); !roll.Double() {
			return roll
		}
	}
}

// play is a game of two players by dice of chance: the first of them starts. The positions are those in which each
// was about to roll; end is how it came out for the one who would have rolled next.
func play(r *rand.Rand, players [2]Player) network.Lesson {
	at, roll := gammon.Start(), opening(r)
	var l network.Lesson
	for turn := 0; ; turn++ {
		end := players[turn%2](gammon.Begin(at, roll).Ends())
		if at = end.Turned(); end.Won() {
			l.End, _ = judge.Known(at)
			return l
		}
		l.At = append(l.At, at)
		roll, _ = gammon.Thrown(die(r), die(r))
	}
}

// Network is what is taught, Plain what it is measured against.
type Network = network.Network

var Plain = judge.Plain{}

// Begin is the network of a file, else a new one with so many hidden units.
func Begin(file []byte, hidden int, seed uint64) (*Network, error) {
	if file != nil {
		return network.Read(file)
	}
	return network.New(hidden, rand.New(rand.NewPCG(seed, 0)).Float64), nil
}

// Course is how a network is taught: in each round every worker plays and learns from so many games by itself;
// then all of them go on from their mean. How far a step moves the weights falls evenly from First to Last.
type Course struct {
	Workers, Games     int
	First, Last, Trust float32
	Seed               uint64
}

// Teach takes a network through a course. gone hears of it after each round and answers how much of the course is
// over, from 0 to 1.
func Teach(n *Network, c Course, gone func(round int, n *Network) float64) *Network {
	over := 0.0
	for round := 0; over < 1; round++ {
		rate := c.First + (c.Last-c.First)*float32(over)
		out := make([]*network.Network, c.Workers)
		var all sync.WaitGroup
		for w := range out {
			all.Go(func() {
				r := rand.New(rand.NewPCG(c.Seed+uint64(round), uint64(w)))
				own := n.Copy()
				self := By(own)
				for range c.Games {
					own.Learn(play(r, [2]Player{self, self}), rate, c.Trust)
				}
				out[w] = own
			})
		}
		all.Wait()
		n = network.Mean(out)
		over = gone(round, n)
	}
	return n
}

// Result is what the first of two players made of so many games.
type Result struct {
	Games, Won int
	// Gammons are those that ended in a gammon or more, whoever won.
	Gammons int
	// Points are the mean of a game without a cube, Error its standard error.
	Points, Error float64
}

// Two are players by two judges that several workers may share.
func Two(one, other judge.Judge) func() (Player, Player) {
	return func() (Player, Player) { return By(one), By(other) }
}

// Measure plays pairs of games by the same dice, each player starting one of them. of answers two players anew for
// each worker, so that neither has to be shared.
func Measure(pairs, workers int, seed uint64, of func() (one, other Player)) Result {
	sums := make([]float64, pairs)
	won, gammons := make([]int, pairs), make([]int, pairs)
	var all sync.WaitGroup
	for w := range workers {
		all.Go(func() {
			one, other := of()
			for i := w; i < pairs; i += workers {
				for first, seats := range [][2]Player{{one, other}, {other, one}} {
					l := play(rand.New(rand.NewPCG(seed, uint64(i))), seats)
					end := l.End
					// The end is told for the one who would roll next: after an even number of positions the second.
					if len(l.At)%2 == first {
						end = end.Turned()
					}
					sums[i] += float64(end.Points()) / 2
					won[i] += int(end.Win())
					gammons[i] += int(end[1] + end[2] + end[4] + end[5])
				}
			}
		})
	}
	all.Wait()
	return summed(sums, won, gammons)
}

func summed(sums []float64, won, gammons []int) Result {
	n := float64(len(sums))
	var r Result
	for i, s := range sums {
		r.Points += s / n
		r.Won += won[i]
		r.Gammons += gammons[i]
	}
	var apart float64
	for _, s := range sums {
		apart += (s - r.Points) * (s - r.Points)
	}
	r.Games, r.Error = 2*len(sums), math.Sqrt(apart/max(1, n-1)/n)
	return r
}
