// Package versus plays the computer's levels against each other over whole matches, both ways with the same dice, to
// say how much stronger one is than another. Only the command strength uses it.
package versus

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sync"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// Trial is what is measured: Pairs of matches to Length points, by so many workers.
type Trial struct {
	Pairs, Length, Workers int
	Seed                   uint64
}

// Result is what the stronger of two levels made of it.
type Result struct {
	Level         opponent.Level
	Matches, Won  int
	Games, Gammon int
}

// Share is how much of the matches it won and Error the standard error of that.
func (r Result) Share() float64 { return float64(r.Won) / float64(r.Matches) }

func (r Result) Error() float64 {
	return math.Sqrt(r.Share() * (1 - r.Share()) / float64(r.Matches))
}

// String is the result in words. Matches by the same dice go together, so the error is a little more than it is.
func (r Result) String() string {
	return fmt.Sprintf("%s against %s: %d of %d matches won, %.1f%% (standard error %.1f); %d games, %.1f%% of them gammons",
		r.Level.Name(), (r.Level - 1).Name(), r.Won, r.Matches, 100*r.Share(), 100*r.Error(), r.Games, 100*float64(r.Gammon)/float64(r.Games))
}

// Enough reports whether the level is stronger beyond doubt: twice the standard error and more over half.
func (r Result) Enough() bool { return r.Share()-2*r.Error() > 0.5 }

// Ladder plays each level from one on against the one below it, telling of each. It answers whether every one is
// stronger beyond doubt.
func Ladder(m *opponent.Mind, from int, t Trial, tell func(Result)) bool {
	all := true
	for l := opponent.Level(max(1, from)); l < opponent.Levels; l++ {
		r := Of(m, l, t)
		tell(r)
		all = all && r.Enough()
	}
	return all
}

// Of plays a level against the one below it.
func Of(m *opponent.Mind, level opponent.Level, t Trial) Result {
	parts := make([]Result, t.Workers)
	var all sync.WaitGroup
	for w := range parts {
		all.Go(func() {
			for i := w; i < t.Pairs; i += t.Workers {
				for seat := range match.Side(2) {
					levels := [2]opponent.Level{level - 1, level - 1}
					levels[seat] = level
					done := Play(m, levels, t.Length, rand.New(rand.NewPCG(t.Seed, uint64(i))))
					p := &parts[w]
					p.Matches++
					if done.Winner() == seat {
						p.Won++
					}
					for _, g := range done.Games() {
						p.Games++
						if g.Result.Level > gammon.Single {
							p.Gammon++
						}
					}
				}
			}
		})
	}
	all.Wait()
	out := Result{Level: level}
	for _, p := range parts {
		out.Matches, out.Won, out.Games, out.Gammon = out.Matches+p.Matches, out.Won+p.Won, out.Games+p.Games, out.Gammon+p.Gammon
	}
	return out
}

// Play is a match between two levels by dice of chance.
func Play(m *opponent.Mind, levels [2]opponent.Level, length int, r *rand.Rand) match.Match {
	at, _ := match.New(match.Options{Length: length})
	for at.Phase() != match.Over {
		at, _ = at.Play(next(m, levels, at, r))
	}
	return at
}

func die(r *rand.Rand) int { return 1 + r.IntN(gammon.Faces) }

// next is what is done next. The judges are the app's own, whose answers are always sound.
func next(m *opponent.Mind, levels [2]opponent.Level, at match.Match, r *rand.Rand) match.Action {
	side := at.Turn()
	switch at.Phase() {
	case match.Opening:
		return match.Action{Kind: match.Opens, Dice: [2]int{die(r), die(r)}}
	case match.GameOver:
		return match.Action{Kind: match.Continues}
	case match.Doubled:
		if takes, _ := m.Takes(levels[side.Other()], at.Board().For(side), opponent.Stakes(at, side)); takes {
			return match.Action{Kind: match.Takes}
		}
		return match.Action{Kind: match.Passes}
	case match.Rolled:
		ends := at.Begins().Ends()
		i, _ := m.Chooses(levels[side], opponent.Task{Ends: ends, Game: opponent.Stakes(at, side), Seed: r.Uint64()}, func() bool { return false })
		return match.Action{Kind: match.Moves, Steps: ends[i].Steps}
	}
	if at.MayDouble() {
		if doubles, _ := m.Doubles(levels[side], at.Board().For(side), opponent.Stakes(at, side)); doubles {
			return match.Action{Kind: match.Doubles}
		}
	}
	roll, _ := gammon.Thrown(die(r), die(r))
	return match.Action{Kind: match.Rolls, Roll: roll}
}
