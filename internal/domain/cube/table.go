// Package cube works out what a game is worth to a match and whether to double, take or pass. Its table of chances
// to win a match from every score is computed here, from nothing but how often games end in a gammon.
//
// Two sides of equal strength are taken for granted. A game is worth the mean of two views of the cube, weighed by
// efficiency: that it brings its owner nothing more and that it can be turned at the very best moment. In the
// second a side doubles as soon as the other could as well pass, so between those moments the worth of a game runs
// in straight lines.
package cube

// Gammons is how much of the games between equal sides are won as a gammon or more, counted over games the
// app's own network played against itself (TESTING.md).
const Gammons = 0.276

const (
	// longest is the most points a match goes to.
	longest = 25
	// efficiency is how much of what a cube could bring at best it brings in play.
	efficiency = 0.68
	even       = 0.5
)

// Score is how far each side is from winning the match, the one asked about first. Crawford is whether the game
// without a cube has been played, else is being played.
type Score struct {
	Own, Other int
	Crawford   bool
}

// Table answers the chance to win a match from each score.
type Table struct {
	// open is with the cube in play and nobody a point from the end; last what a side so many points short has
	// against one that is a point short, in the Crawford game and after it.
	open        [longest + 1][longest + 1]float64
	during, now [longest + 1]float64
}

// NewTable works it out.
func NewTable() *Table {
	t := &Table{}
	past := func(away int) float64 {
		if away <= 0 {
			return 1
		}
		return t.now[away]
	}
	t.now[1], t.during[1] = even, even
	for away := 2; away <= longest; away++ {
		t.during[away] = even * ((1-Gammons)*past(away-1) + Gammons*past(away-2))
		// The side behind doubles at once. The other passes where that costs it less.
		t.now[away] = min(past(away-1), even*((1-Gammons)*past(away-2)+Gammons*past(away-4)))
	}
	for sum := 4; sum <= 2*longest; sum++ {
		for own := max(2, sum-longest); own <= min(longest, sum-2); own++ {
			g := Game{Score: Score{Own: own, Other: sum - own}, Value: 1, Holder: Middle}
			t.open[own][sum-own] = t.Worth(g, Prospects{Win: even, Gammon: Gammons, Lost: Gammons})
		}
	}
	return t
}

// Match is the chance to win the match before a game at a score.
func (t *Table) Match(s Score) float64 {
	switch {
	case s.Own <= 0:
		return 1
	case s.Other <= 0:
		return 0
	case s.Own == 1 && s.Other == 1:
		return even
	case s.Own == 1:
		return 1 - t.Match(s.turned())
	case s.Other > 1:
		return t.open[s.Own][s.Other]
	case s.Crawford:
		return t.now[s.Own]
	}
	return t.during[s.Own]
}

func (s Score) turned() Score { return Score{s.Other, s.Own, s.Crawford} }

// after is the score once one side has won so many points.
func (s Score) after(points int, won bool) Score {
	if won {
		s.Own -= points
	} else {
		s.Other -= points
	}
	return s
}
