package judge

import (
	"math"

	"inkgammon/internal/domain/gammon"
)

// Plain judges by a count of its own: the race, the points a side holds, its single checkers within reach, those
// caught behind a wall. Its weights were set by hand, so it is a modest player. It needs no file.
type Plain struct{}

// What each thing counts in pips.
const (
	onRoll     = 4.0  // half an average roll
	homePoint  = 4.5  // a point held in the home board
	outerPoint = 2.0  // one from there to the 11 point
	anchor     = 4.0  // one in the other's home board
	danger     = 0.55 // of the pips a checker that is hit would lose, for each chance of it
	caught     = 5.0  // a checker behind a wall, for each point of the wall over two
	waiting    = 6.0  // a checker on the bar, besides its pips
	stacked    = 0.9  // each checker over three on a point
	wasted     = 1.6  // each checker borne on to the lowest points in a race
	outer      = 11   // the last point that counts as outer
	wall       = 2    // points in a row that hold nobody yet
	many       = 3    // checkers on a point that are still of use
)

// How chances follow from the pips a side is ahead.
const (
	closeBy = 9.0 // the least number of pips that decide much
	spread  = 0.075
	reach   = 24.0 // what separates a gammon from a single game
	late    = 90.0 // pips still to go at which a gammon is an even matter
	rare    = 0.06 // of the gammons that become a backgammon
)

// Judge is the plain count for each position.
func (Plain) Judge(at []gammon.Position) []Chances {
	out := make([]Chances, len(at))
	for i, p := range at {
		if known, over := Known(p); over {
			out[i] = known
			continue
		}
		out[i] = plainly(p)
	}
	return out
}

func plainly(p gammon.Position) Chances {
	own, other := float64(p.Own.Pips()), float64(p.Other.Pips())
	ahead := other - own + onRoll
	if p.Contact() {
		ahead += standing(p) - standing(p.Turned())
	} else {
		ahead += waste(p.Other) - waste(p.Own)
	}
	win := curve(ahead / (closeBy + spread*min(own, other)))
	return parts(win, gammons(p.Other, own), gammons(p.Own, other))
}

// parts are the chances of a win and of how much of it is a gammon, then the same of what is lost.
func parts(win, won, given float64) Chances {
	lose := 1 - win
	return Chances{
		float32(win * (1 - won)), float32(win * won * (1 - rare)), float32(win * won * rare),
		float32(lose * (1 - given)), float32(lose * given * (1 - rare)), float32(lose * given * rare),
	}
}

func curve(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

// gammons is how much of the winner's games against a side are gammons, the winner having so many pips to go.
func gammons(loser gammon.Checkers, togo float64) float64 {
	if loser[gammon.Off] > 0 {
		return 0
	}
	outside := 0.0 // pips until the first checker can go off
	for at := gammon.Home + 1; at <= gammon.Bar; at++ {
		outside += float64(at-gammon.Home) * float64(loser[at])
	}
	return curve((outside - late + (late-togo)/2) / reach)
}

// waste is what a side loses in a race to checkers piled on its lowest points.
func waste(c gammon.Checkers) float64 {
	return wasted * float64(c[1]+c[2])
}

// standing is what the checkers of the side to move are worth beside the race.
func standing(p gammon.Position) (sum float64) {
	shut := 0
	for point := 1; point <= gammon.Points; point++ {
		n := p.Own[point]
		switch {
		case n >= 2 && point <= gammon.Home:
			sum += homePoint
			shut++
		case n >= 2 && point <= outer:
			sum += outerPoint
		case n >= 2 && point >= gammon.Facing(gammon.Home):
			sum += anchor
		case n == 1:
			sum -= danger * float64(gammon.Facing(point)) * shots(p, point)
		}
		sum -= stacked * float64(max(0, n-many))
	}
	// What keeps the other's checkers in: a wall in front of them, a home board closed to those on the bar.
	long := prime(p.Own)
	for at := gammon.Facing(gammon.Home); at <= gammon.Points; at++ {
		sum += caught * float64(p.Other[at]) * float64(max(0, long-wall)) / 2
	}
	return sum + float64(p.Other[gammon.Bar])*(waiting+float64(shut))
}

// prime is how many points in a row a side holds, among those before the other's home board.
func prime(c gammon.Checkers) (best int) {
	run := 0
	for point := 1; point <= gammon.Points-gammon.Home; point++ {
		if c[point] < 2 {
			run = 0
			continue
		}
		run++
		best = max(best, run)
	}
	return best
}

// shots is about how likely a single checker on a point is hit by the next roll.
func shots(p gammon.Position, point int) float64 {
	hits := 0.0
	for from := gammon.Facing(point) + 1; from <= gammon.Bar; from++ {
		if p.Other[from] > 0 {
			hits += near[min(from-gammon.Facing(point), len(near)-1)]
		}
	}
	return min(1, hits)
}

// near is how many rolls of 36 hit so many points away with nothing between, as a chance.
var near = [...]float64{0, 11. / 36, 12. / 36, 14. / 36, 15. / 36, 15. / 36, 17. / 36, 6. / 36, 6. / 36, 5. / 36, 3. / 36, 2. / 36, 3. / 36, 0}
