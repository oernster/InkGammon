package match

import (
	"errors"
	"fmt"
	"slices"

	"inkgammon/internal/domain/gammon"
)

// Why an action cannot be done.
var (
	ErrNow    = errors.New("this cannot be done now")
	ErrDice   = errors.New("this turn has its roll already")
	ErrTurn   = errors.New("this is no complete turn")
	ErrReturn = errors.New("there is no way back to that turn")
)

// at are the phases in which the actions of one phase alone can be done.
var at = map[Kind]Phase{
	Opens: Opening, Rolls: ToRoll, Moves: Rolled, Takes: Doubled, Passes: Doubled, Withdraws: Doubled,
	Accepts: Resigning, Refuses: Resigning, Continues: GameOver,
}

// Can reports whether an action of a kind can be done now, whatever else it says.
func (m Match) Can(k Kind) bool {
	switch k {
	case Doubles:
		return m.MayDouble()
	case Resigns:
		return m.MayResign()
	case Returns:
		turns, _ := m.Returns()
		return len(turns) > 0
	case Withdraws:
		return m.phase == Doubled && !m.Rated
	case Stops:
		return m.phase != Over
	}
	phase, ok := at[k]
	return ok && m.phase == phase
}

// Play is the match after an action; the error says why it cannot be done. What is done can always be read
// again from its text.
func (m Match) Play(a Action) (Match, error) {
	if _, err := Read(Text(a)); err != nil {
		return m, err
	}
	return m.play(a)
}

func (m Match) play(a Action) (Match, error) {
	if !m.Can(a.Kind) {
		return m, fmt.Errorf("%w: %s", ErrNow, Text(a))
	}
	next := m
	if !m.alone {
		next.games = slices.Clone(m.games)
	}
	if err := next.does(a); err != nil {
		return m, fmt.Errorf("%w: %s", err, Text(a))
	}
	next.made++
	return next, nil
}

func (m *Match) does(a Action) error {
	switch a.Kind {
	case Opens:
		return m.opens(a.Dice)
	case Rolls:
		return m.rolls(a.Roll)
	case Moves:
		return m.moves(a.Steps)
	case Doubles:
		m.phase = Doubled
	case Takes:
		m.cube = Cube{m.Offered(), m.turn.Other()}
		m.phase, m.fixed = ToRoll, len(m.game().Turns)
	case Passes:
		m.ends(m.turn, gammon.Single, Passed)
	case Withdraws:
		m.phase = ToRoll
	case Resigns:
		m.resigner, m.level, m.before, m.phase = a.Side, a.Level, m.phase, Resigning
	case Accepts:
		m.ends(m.resigner.Other(), m.level, Resigned)
	case Refuses:
		m.phase = m.before
	case Returns:
		return m.returns(a.Turn)
	case Continues:
		*m = m.set()
	case Stops:
		m.phase, m.turn = Over, None
	}
	return nil
}

// Offered is what the cube would count once doubled.
func (m Match) Offered() int { return 2 * m.cube.Value }

// game is the one being played, to be changed.
func (m *Match) game() *Game { return &m.games[len(m.games)-1] }

// add is a list with one more, the old one left as it is for whoever holds it.
func add[T any](m *Match, list []T, one T) []T {
	if !m.alone {
		list = slices.Clip(list)
	}
	return append(list, one)
}

// opens is the opening roll: the higher die begins with both. The same die twice is thrown again.
func (m *Match) opens(dice [2]int) error {
	roll, _ := gammon.Thrown(dice[First], dice[Second])
	g := m.game()
	if roll.Double() {
		g.Ties = add(m, g.Ties, roll)
		return nil
	}
	m.turn = First
	if dice[Second] > dice[First] {
		m.turn = Second
	}
	return m.rolls(roll)
}

// rolls gives this turn its roll. One the book has already cannot be another.
func (m *Match) rolls(roll gammon.Roll) error {
	g := m.game()
	if n := len(g.Turns); n == len(g.Book) {
		g.Book = add(m, g.Book, roll)
	} else if g.Book[n] != roll {
		return ErrDice
	}
	m.phase, m.moved = Rolled, m.made
	return nil
}

// moves makes a turn.
func (m *Match) moves(steps []gammon.Step) error {
	done, err := m.Begins().Follow(steps)
	if err != nil {
		return err
	}
	if !done.Complete() {
		return ErrTurn
	}
	g, after := m.game(), board(done.Position(), m.turn)
	g.Turns = add(m, g.Turns, &Turn{By: m.turn, Roll: m.Roll(), Steps: done.Made(), Before: m.board, After: after, Cube: m.cube, Move: m.moved})
	m.board = after
	if done.Position().Won() {
		m.ends(m.turn, done.Position().Other.Lost(), Borne)
		return nil
	}
	m.phase, m.turn = ToRoll, m.turn.Other()
	return nil
}

// ends gives a game to a side.
func (m *Match) ends(winner Side, level gammon.Level, how How) {
	points := int(level) * m.cube.Value
	m.game().Result = &Result{Winner: winner, Level: level, How: how, Cube: m.cube.Value, Points: points}
	m.score[winner] += points
	m.phase, m.turn = GameOver, None
	if m.wins(winner) {
		m.phase = Over
	}
}

// returns goes back to the moment after the roll of a turn. The book keeps all rolls.
func (m *Match) returns(number int) error {
	turns, first := m.Returns()
	i := number - first
	if i < 0 || i >= len(turns) {
		return ErrReturn
	}
	was, g := turns[i], m.game()
	g.Turns = g.Turns[:number-1]
	m.board, m.cube, m.turn, m.moved, m.phase = was.Before, was.Cube, was.By, was.Move, Rolled
	return nil
}

// Replay is a match made again from the texts of its actions, as far as they can be done; the error names the
// first that cannot.
func Replay(o Options, texts []string) (made Match, err error) {
	m, err := New(o)
	if err != nil {
		return m, err
	}
	m.alone = true
	defer func() { made.alone = false }()
	for i, text := range texts {
		a, err := Read(text)
		if err == nil {
			m, err = m.play(a)
		}
		if err != nil {
			return m, fmt.Errorf("action %d: %w", i+1, err)
		}
	}
	return m, nil
}
