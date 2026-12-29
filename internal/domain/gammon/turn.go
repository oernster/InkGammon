package gammon

import (
	"errors"
	"fmt"
	"slices"
)

// ErrStep is a step the rules do not allow at that moment.
var ErrStep = errors.New("this step is not allowed")

// Turn is a turn being made: a roll, the position it began in and the steps made so far. It is never changed:
// each step answers another.
type Turn struct {
	Roll Roll
	at   Position
	made []Step
	// both is whether two different dice can both be used; where not, only is the one that has to be.
	both   bool
	only   int
	left   []int // the dice not used yet
	before *Turn
}

// Begin is a turn before its first step.
func Begin(p Position, r Roll) Turn {
	t := Turn{Roll: r, at: p, left: r.Dice()}
	if !r.Double() {
		t.both = p.follows(r.High, r.Low) || p.follows(r.Low, r.High)
		if t.only = r.Low; p.any(r.High) {
			t.only = r.High
		}
	}
	return t
}

// any reports whether a die has a step, follows whether another has one after it.
func (p Position) any(die int) bool {
	for range p.steps(die) {
		return true
	}
	return false
}

func (p Position) follows(first, then int) bool {
	for _, after := range p.steps(first) {
		if after.any(then) {
			return true
		}
	}
	return false
}

// kinds is how many different dice there are among those left, each at the place of its number.
func kinds(dice []int) int {
	if len(dice) == 2 && dice[0] != dice[1] {
		return 2
	}
	return min(1, len(dice))
}

// without are the dice left once the one at i of kinds is used.
func without(dice []int, i int) []int {
	if i == 0 {
		return dice[1:]
	}
	return dice[:i]
}

// option is a step that leads to a complete turn, with the position and the dice after it.
type option struct {
	Step
	at   Position
	left []int
}

// options are the steps that can be made now, each once. Where either die takes a checker off, the larger does:
// whichever is left then takes off the highest of the others.
func (t Turn) options() (out []option) {
	for i := range kinds(t.left) {
		for step, after := range t.at.steps(t.left[i]) {
			known := slices.ContainsFunc(out, func(o option) bool { return o.Step == step })
			if left := without(t.left, i); !known && t.completes(after, t.left[i], left) {
				out = append(out, option{step, after, left})
			}
		}
	}
	return out
}

// completes reports whether a step by a die that leaves a position and dice can be part of a complete turn.
// Only the first of two different dice can spoil one: of a double all orders use as many, since what is closed
// stays closed. A step that wins the game needs no other.
func (t Turn) completes(after Position, die int, left []int) bool {
	switch {
	case t.Roll.Double(), len(left) == 0, after.Won():
		return true
	case t.both:
		return after.any(left[0])
	}
	return die == t.only
}

// with is the turn after an option.
func (t Turn) with(o option) Turn {
	return Turn{Roll: t.Roll, at: o.at, made: append(slices.Clip(t.made), o.Step), both: t.both, only: t.only, left: o.left, before: &t}
}

// Position is where the checkers stand now, Made are the steps made so far.
func (t Turn) Position() Position { return t.at }
func (t Turn) Made() []Step       { return t.made }

// Left are the dice not used yet, whether or not they can be.
func (t Turn) Left() []int { return t.left }

// Next are the steps that can be made now, the furthest checker first within each die.
func (t Turn) Next() (out []Step) {
	for _, o := range t.options() {
		out = append(out, o.Step)
	}
	return out
}

// Complete reports whether the turn may end here: no further step can be made.
func (t Turn) Complete() bool { return len(t.options()) == 0 }

// Step is the turn after a step.
func (t Turn) Step(s Step) (Turn, error) {
	for _, o := range t.options() {
		if o.Step == s {
			return t.with(o), nil
		}
	}
	return t, fmt.Errorf("%w: %s", ErrStep, s.Text())
}

// Follow is the turn after steps, as far as the rules allow them; the error names the first they do not.
func (t Turn) Follow(steps []Step) (Turn, error) {
	for _, s := range steps {
		next, err := t.Step(s)
		if err != nil {
			return t, err
		}
		t = next
	}
	return t, nil
}

// Back is the turn without its last step, Again without any.
func (t Turn) Back() Turn {
	if t.before == nil {
		return t
	}
	return *t.before
}

func (t Turn) Again() Turn {
	for t.before != nil {
		t = *t.before
	}
	return t
}

// End is a position a roll can lead to, seen by the side that moved, with one turn that leads there.
type End struct {
	Position
	Steps []Step
}

// met tells one moment of a turn from another: the dice left are so many, the first of them die.
type met struct {
	at        Position
	die, left int
}

// Ends are the different positions in which the turn can end from here, always in the same order. Their steps
// are the whole turn's, those already made included.
func (t Turn) Ends() (out []End) {
	been, ended := map[met]bool{}, map[Position]bool{}
	var walk func(Turn)
	walk = func(t Turn) {
		options := t.options()
		if len(options) == 0 && !ended[t.at] {
			ended[t.at] = true
			out = append(out, End{t.at, t.made})
		}
		for _, o := range options {
			m := met{at: o.at, left: len(o.left)}
			if m.left > 0 {
				m.die = o.left[0]
			}
			if !been[m] {
				been[m] = true
				walk(t.with(o))
			}
		}
	}
	walk(t)
	return out
}
