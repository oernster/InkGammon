// Package gammon is the rules of one turn of backgammon: where the checkers stand, what a roll allows and what
// a game that is won counts. The cube, the score and the games of a match are the match package's.
//
// Begin lays out a turn from a position and its roll. Movable and Targets say what can be tapped, Step makes a
// step, Back takes it back and Complete says when the turn may end; WhyNot, WhyNotTo and WhyStuck say in words
// why something cannot be done. Ends are all final positions of the roll, each with a turn that leads there:
// what a computer opponent chooses from. Dice are handed in; nothing here throws them.
//
// Only what the rules allow as a whole can be made: a step after which fewer dice could be used than the roll
// allows is never offered.
package gammon

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// The places of a side's checkers, counted from its own side: its points are 1 to 24.
const (
	Off    = 0
	Home   = 6 // the highest point of the home board
	Points = 24
	Bar    = Points + 1
)

const (
	// Each is how many checkers a side has.
	Each = 15
	// closing is how many checkers close a point to the other side.
	closing = 2
)

// Checkers are how many a side has on each of its places.
type Checkers [Bar + 1]int8

// Position is where all checkers stand, seen by the side to move: Own are its, Other the other side's, each
// counted from that side.
type Position struct{ Own, Other Checkers }

// opening is how each side starts.
const opening = "24x2 13x5 8x3 6x5"

// ErrPosition is a position there cannot be.
var ErrPosition = errors.New("there is no such position")

// Start is the position every game starts from.
func Start() Position {
	p, _ := Set(opening, opening)
	return p
}

// Set is the position of two sides as ReadCheckers reads them.
func Set(own, other string) (p Position, err error) {
	if p.Own, err = ReadCheckers(own); err != nil {
		return Position{}, err
	}
	if p.Other, err = ReadCheckers(other); err != nil {
		return Position{}, err
	}
	return p, p.Check()
}

// ReadCheckers reads a side such as "24x2 13x5 bar1"; those not named are off.
func ReadCheckers(text string) (Checkers, error) {
	c := Checkers{Off: Each}
	for _, word := range strings.Fields(text) {
		point, count, apart := strings.Cut(word, "x")
		at, badPoint := strconv.Atoi(point)
		if waits, ok := strings.CutPrefix(word, barName); ok {
			at, count, apart, badPoint = Bar, waits, true, nil
		}
		n, bad := strconv.Atoi(count)
		if !apart || badPoint != nil || bad != nil || at <= Off || at > Bar || n < 1 || n > int(c[Off]) {
			return Checkers{}, fmt.Errorf("%w: %q", ErrPosition, word)
		}
		c[at] += int8(n)
		c[Off] -= int8(n)
	}
	return c, nil
}

// Check is why a position cannot be: a side has not its 15, both hold one point or both are all off.
func (p Position) Check() error {
	for _, side := range []Checkers{p.Own, p.Other} {
		sum := 0
		for place, n := range side {
			if n < 0 {
				return fmt.Errorf("%w: %d on %s", ErrPosition, n, name(place))
			}
			sum += int(n)
		}
		if sum != Each {
			return fmt.Errorf("%w: %d checkers", ErrPosition, sum)
		}
	}
	for point := 1; point <= Points; point++ {
		if p.Own[point] > 0 && p.Other[Facing(point)] > 0 {
			return fmt.Errorf("%w: both on %d", ErrPosition, point)
		}
	}
	if p.Won() && p.Turned().Won() {
		return fmt.Errorf("%w: both are off", ErrPosition)
	}
	return nil
}

// Facing is a side's point as the other side counts it.
func Facing(point int) int { return Bar - point }

// Turned is the position as the other side sees it.
func (p Position) Turned() Position { return Position{p.Other, p.Own} }

// Won reports whether the side to move has borne off all its checkers.
func (p Position) Won() bool { return p.Own[Off] == Each }

// Contact reports whether some checker of each side still has to pass one of the other's.
func (p Position) Contact() bool { return p.Own.Highest()+p.Other.Highest() > Bar }

// Pips are the points a side still has to go.
func (c Checkers) Pips() (sum int) {
	for place, n := range c {
		sum += place * int(n)
	}
	return sum
}

// Highest is the place furthest from home a checker stands on; Off with none in play.
func (c Checkers) Highest() int {
	at := Bar
	for at > Off && c[at] == 0 {
		at--
	}
	return at
}

// Level is what kind of game was won and how often it counts the cube.
type Level int

const (
	Single Level = iota + 1
	Gammon
	Backgammon
)

// Levels are all of them, the least first.
var Levels = []Level{Single, Gammon, Backgammon}

// Name is what a level is called.
func (l Level) Name() string {
	return [...]string{Single: "single game", Gammon: "gammon", Backgammon: "backgammon"}[l]
}

// Lost is what a side with these checkers loses once the other has won: no checker off is a gammon; one of
// them still on the bar or in the winner's home board makes it a backgammon.
func (c Checkers) Lost() Level {
	switch {
	case c[Off] > 0:
		return Single
	case c.Highest() >= Facing(Home):
		return Backgammon
	}
	return Gammon
}

// Risk is the most the side to move can still lose. A side with a checker off has saved the gammon. While the
// two may still meet any checker can be sent back.
func (p Position) Risk() Level {
	if p.Own[Off] == 0 && p.Contact() {
		return Backgammon
	}
	return p.Own.Lost()
}
