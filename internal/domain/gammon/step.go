package gammon

import (
	"errors"
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// Faces is how many a die has.
const Faces = 6

// twice is how often a double plays each of its two dice.
const twice = 2

// Why a text is not read.
var (
	ErrRoll  = errors.New("there is no such roll")
	ErrSteps = errors.New("these are no steps")
)

// Roll is two dice, the higher first.
type Roll struct{ High, Low int }

// Thrown is the roll of two dice.
func Thrown(a, b int) (Roll, error) {
	if min(a, b) < 1 || max(a, b) > Faces {
		return Roll{}, fmt.Errorf("%w: %d and %d", ErrRoll, a, b)
	}
	return Roll{max(a, b), min(a, b)}, nil
}

// Double reports whether both dice are the same.
func (r Roll) Double() bool { return r.High == r.Low }

// Dice are the steps a roll gives, the larger first: two of them, four for a double.
func (r Roll) Dice() []int {
	if r.Double() {
		return []int{r.High, r.High, r.High, r.High}
	}
	return []int{r.High, r.Low}
}

// Text is a roll as it is written, such as 6-4; ReadRoll reads it again.
func (r Roll) Text() string { return fmt.Sprintf("%d-%d", r.High, r.Low) }

// ReadRoll reads a roll whose higher die stands first.
func ReadRoll(text string) (Roll, error) {
	a, b, err := ReadDice(text)
	if err != nil || a < b {
		return Roll{}, fmt.Errorf("%w: %q", ErrRoll, text)
	}
	return Roll{a, b}, nil
}

// ReadDice reads two dice such as 3-5 in the order they are written.
func ReadDice(text string) (a, b int, err error) {
	if len(text) != len("6-4") || text[1] != '-' {
		return 0, 0, fmt.Errorf("%w: %q", ErrRoll, text)
	}
	a, b = int(text[0])-'0', int(text[2])-'0'
	_, err = Thrown(a, b)
	return a, b, err
}

// Step is one checker moved by one die. Hit is whether it sends a checker of the other side to the bar.
type Step struct {
	From, To int
	Hit      bool
}

// How places are written that have no number and a turn without a step.
const (
	barName = "bar"
	offName = "off"
	// NoStep is written for a turn whose roll allows none.
	NoStep  = "no step possible"
	hitSign = "*"
)

func name(place int) string {
	switch place {
	case Bar:
		return barName
	case Off:
		return offName
	}
	return strconv.Itoa(place)
}

// Text is a step as it is written: bar/21, 13/7*, 6/off.
func (s Step) Text() string {
	text := name(s.From) + "/" + name(s.To)
	if s.Hit {
		text += hitSign
	}
	return text
}

// Text is steps as they are written, one after another; the same one several times in a row is written once,
// as 13/11(2).
func Text(steps []Step) string {
	if len(steps) == 0 {
		return NoStep
	}
	var words []string
	for i := 0; i < len(steps); {
		n := 1
		for i+n < len(steps) && steps[i+n] == steps[i] {
			n++
		}
		word := steps[i].Text()
		if n > 1 {
			word += fmt.Sprintf("(%d)", n)
		}
		words, i = append(words, word), i+n
	}
	return strings.Join(words, " ")
}

// Read is the steps of a text that Text wrote, whether or not the rules allow them.
func Read(text string) ([]Step, error) {
	if text == NoStep {
		return nil, nil
	}
	var steps []Step
	for word := range strings.SplitSeq(text, " ") {
		one, n, ok := readStep(word)
		if !ok || len(steps)+n > twice*twice {
			return nil, fmt.Errorf("%w: %q", ErrSteps, word)
		}
		for range n {
			steps = append(steps, one)
		}
	}
	if Text(steps) != text {
		return nil, fmt.Errorf("%w: %q", ErrSteps, text)
	}
	return steps, nil
}

// readStep reads a step and how often it is made.
func readStep(word string) (s Step, times int, ok bool) {
	times = 1
	if one, more, several := strings.Cut(word, "("); several {
		n, err := strconv.Atoi(strings.TrimSuffix(more, ")"))
		if err != nil || n < 1 {
			return s, 0, false
		}
		word, times = one, n
	}
	word, s.Hit = strings.CutSuffix(word, hitSign)
	from, to, _ := strings.Cut(word, "/")
	var starts, lands bool
	s.From, starts = place(from)
	s.To, lands = place(to)
	return s, times, starts && lands
}

func place(text string) (int, bool) {
	switch text {
	case barName:
		return Bar, true
	case offName:
		return Off, true
	}
	n, err := strconv.Atoi(text)
	return n, err == nil && n > Off && n < Bar
}

// block is what keeps a checker from a step.
type block int

const (
	free    block = iota
	waiting       // another checker is on the bar
	closed        // the other side holds the point
	away          // not all are home, so none goes off
	behind        // the die is too large while a checker stands further back
)

// blocks is what keeps the checker on a place from a step by one die.
func (p Position) blocks(from, die int) block {
	to := from - die
	switch {
	case from != Bar && p.Own[Bar] > 0:
		return waiting
	case to > Off && p.Other[Facing(to)] >= closing:
		return closed
	case to > Off:
		return free
	case p.Own.Highest() > Home:
		return away
	case to < Off && p.Own.Highest() > from:
		return behind
	}
	return free
}

// steps are all that one die allows by itself, each with the position after it, the furthest checker first.
func (p Position) steps(die int) iter.Seq2[Step, Position] {
	return func(yield func(Step, Position) bool) {
		for from := Bar; from > Off; from-- {
			if p.Own[from] == 0 || p.blocks(from, die) != free {
				continue
			}
			if s := p.step(from, die); !yield(s, p.after(s)) {
				return
			}
		}
	}
}

func (p Position) step(from, die int) Step {
	to := max(Off, from-die)
	return Step{from, to, to > Off && p.Other[Facing(to)] > 0}
}

func (p Position) after(s Step) Position {
	p.Own[s.From]--
	p.Own[s.To]++
	if s.Hit {
		p.Other[Facing(s.To)]--
		p.Other[Bar]++
	}
	return p
}
