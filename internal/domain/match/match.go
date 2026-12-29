// Package match is a match of backgammon from its first opening roll to its last point: whose turn it is, the
// cube, the score, the games and the book of rolls. What a roll allows is the gammon package's.
//
// New begins a match; Play answers it after an action or says why the action cannot be done. Phase and Acts say
// what is waited for and from whom; MayDouble, MayResign and Returns say what else may be offered. In the phase
// Rolled, Begins is the turn to be made. Dice are always handed in as part of an action. Due is the roll a turn
// has already, which is given to it again; only without one are dice thrown.
//
// Each action has a text. Replay makes the same match again from the texts alone: the dice stand in them, so
// nothing is thrown anew. A turn taken back stays among the texts, followed by "back to turn 12", so the rolls
// that had been thrown after it stay in the book.
package match

import (
	"errors"
	"fmt"

	"inkgammon/internal/domain/gammon"
)

// How long a match can be. One is a single game without a cube, whose points reach nothing.
const (
	One      = 0
	Shortest = 1
	Longest  = 25
)

// Options are what a match is begun with: Length is the points to win it, else One. A Rated match goes without
// taking back; it can be resigned only once the two sides have passed each other.
type Options struct {
	Length int
	Rated  bool
}

// Phase is what a match waits for.
type Phase int

const (
	Opening   Phase = iota // one die from each
	ToRoll                 // a roll, else a double
	Doubled                // an answer to a double
	Rolled                 // a turn
	Resigning              // an answer to a resignation
	GameOver               // the next game
	Over                   // nothing more
)

// Cube is what a game counts and who alone may double it next: None while it lies in the middle.
type Cube struct {
	Value int
	Owner Side
}

// Board is where the checkers of each side stand, counted from that side.
type Board [2]gammon.Checkers

// For is the board as a side sees it.
func (b Board) For(s Side) gammon.Position {
	return gammon.Position{Own: b[s], Other: b[s.Other()]}
}

// board is a position seen by a side, for both.
func board(p gammon.Position, s Side) (b Board) {
	b[s], b[s.Other()] = p.Own, p.Other
	return b
}

// Turn is one that was made: Before is the board at the roll and After the one it left. Move is which of the
// match's actions its roll is, from 0.
type Turn struct {
	By            Side
	Roll          gammon.Roll
	Steps         []gammon.Step
	Before, After Board
	Cube          Cube
	Move          int
}

// How is the way a game ended.
type How int

const (
	Borne    How = iota // the winner has all off
	Passed              // a double was not taken
	Resigned            // the loser gave up
)

// Result is how a game ended and what it brought: the level by the cube.
type Result struct {
	Winner Side
	Level  gammon.Level
	How    How
	Cube   int
	Points int
}

// Game is one game of a match. Book are its rolls by the number of their turn, from 0: it is longer than Turns
// where turns were taken back. Ties are the opening throws in which both dice were the same. Result is nil
// until the game has ended. What it and Turns point to is never changed.
type Game struct {
	Crawford bool
	Ties     []gammon.Roll
	Book     []gammon.Roll
	Turns    []*Turn
	Result   *Result
}

// Match is a match as its actions have left it. It is never changed: an action answers another.
type Match struct {
	Options
	games []Game // the last is the one being played
	score [2]int
	phase Phase
	board Board
	cube  Cube
	turn  Side // whose turn it is; None before the opening roll
	made  int  // how many actions there were
	moved int  // which of them the roll of this turn is
	fixed int  // how many turns of this game cannot be gone back to
	// resigner offers to lose a game at a level; until then the match was in the phase before.
	resigner Side
	level    gammon.Level
	before   Phase
	// alone is whether nobody else holds this match, so that its lists may grow where they are.
	alone bool
}

// ErrOptions is a length no match has.
var ErrOptions = errors.New("there is no match of that length")

// New is a match before its first opening roll.
func New(o Options) (Match, error) {
	if o.Length != One && (o.Length < Shortest || o.Length > Longest) {
		return Match{}, fmt.Errorf("%w: %d", ErrOptions, o.Length)
	}
	return Match{Options: o}.set(), nil
}

// set begins a game.
func (m Match) set() Match {
	m.games = append(m.games, Game{Crawford: m.CrawfordNext()})
	m.board = board(gammon.Start(), First)
	m.cube, m.phase, m.turn, m.fixed = Cube{1, None}, Opening, None, 0
	return m
}

// CrawfordNext reports whether the game after this one is the Crawford game: the first after a side has come to
// one point from the match. There is one in a match.
func (m Match) CrawfordNext() bool {
	for _, g := range m.games {
		if g.Crawford {
			return false
		}
	}
	short := m.Length - 1
	return short > 0 && max(m.score[First], m.score[Second]) == short
}

// Phase is what the match waits for.
func (m Match) Phase() Phase { return m.phase }

// Turn is whose turn it is, None before the opening roll and once a game is over.
func (m Match) Turn() Side { return m.turn }

// Acts is who has to do something: the other side where an offer waits for its answer, None where either may.
func (m Match) Acts() Side {
	switch m.phase {
	case Doubled:
		return m.turn.Other()
	case Resigning:
		return m.resigner.Other()
	}
	return m.turn
}

// Score is the points of each side, as they were won.
func (m Match) Score() [2]int { return m.score }

// Board is where the checkers stand; in the phase Rolled as they stood at the roll.
func (m Match) Board() Board { return m.board }

// Cube is what the game counts; HasCube reports whether there is one in it at all.
func (m Match) Cube() Cube    { return m.cube }
func (m Match) HasCube() bool { return m.Length > Shortest && !m.Game().Crawford }

// Game is the game being played, else the last one. Games are all of them.
func (m Match) Game() Game    { return m.games[len(m.games)-1] }
func (m Match) Games() []Game { return m.games }

// Winner is who won the match, None while it goes on and for good where it was stopped.
func (m Match) Winner() Side {
	if r := m.Game().Result; m.phase == Over && r != nil && m.wins(r.Winner) {
		return r.Winner
	}
	return None
}

// wins reports whether a side has the points it takes.
func (m Match) wins(s Side) bool { return m.score[s] >= max(Shortest, m.Length) }

// Resignation is who offers to lose the game at which level, in the phase Resigning.
func (m Match) Resignation() (Side, gammon.Level) { return m.resigner, m.level }

// Due is the roll this turn has from before a turn was taken back.
func (m Match) Due() (gammon.Roll, bool) {
	if g := m.Game(); m.phase == ToRoll && len(g.Book) > len(g.Turns) {
		return g.Book[len(g.Turns)], true
	}
	return gammon.Roll{}, false
}

// Roll is the roll of the turn to be made and Begins that turn, both in the phase Rolled alone.
func (m Match) Roll() gammon.Roll {
	g := m.Game()
	return g.Book[len(g.Turns)]
}

func (m Match) Begins() gammon.Turn { return gammon.Begin(m.board.For(m.turn), m.Roll()) }

// MayDouble reports whether the side whose turn it is may offer a double now: before its roll, with the cube in
// the middle or its own. Where the game would win it the match as it is, the cube is dead for it.
func (m Match) MayDouble() bool {
	return m.phase == ToRoll && m.HasCube() && m.cube.Owner != m.turn.Other() && m.score[m.turn]+m.cube.Value < m.Length
}

// MayResign reports whether a side may offer to lose the game now.
func (m Match) MayResign() bool {
	return (m.phase == ToRoll || m.phase == Rolled) && !(m.Rated && m.board.For(First).Contact())
}

// Returns are the turns that can be gone back to, the furthest back first. The number is that one's in the game.
// None lies before the last double that was taken.
func (m Match) Returns() (turns []*Turn, first int) {
	if !m.Rated && (m.phase == ToRoll || m.phase == Rolled) {
		turns = m.Game().Turns[m.fixed:]
	}
	return turns, m.fixed + 1
}

// Casual is the match no longer rated.
func (m Match) Casual() Match {
	m.Rated = false
	return m
}
