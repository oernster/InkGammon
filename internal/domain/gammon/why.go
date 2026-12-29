package gammon

import (
	"fmt"
	"slices"
	"strings"
)

// Target is a place a checker can go to now, with the steps that bring it there: several where it takes several dice.
type Target struct {
	To    int
	Steps []Step
}

// Hits reports whether a checker of the other side is hit where it lands.
func (t Target) Hits() bool { return t.Steps[len(t.Steps)-1].Hit }

// Movable are the places with a checker that can move now, the furthest first.
func (t Turn) Movable() (out []int) {
	for _, s := range t.Next() {
		if !slices.Contains(out, s.From) {
			out = append(out, s.From)
		}
	}
	slices.SortFunc(out, func(a, b int) int { return b - a })
	return out
}

// Targets are the places the checker on a place can go to now. One that several dice reach is there only where
// every way to it hits the same.
func (t Turn) Targets(from int) []Target {
	targets, _ := t.targets(from)
	return targets
}

// targets also answers the places left out because one way to them hits and another does not.
func (t Turn) targets(from int) (out []Target, apart []int) {
	type way struct {
		turn  Turn
		steps []Step
	}
	at := from
	ways := []way{{turn: t}}
	for i := 0; i < len(ways); i++ {
		w := ways[i]
		if len(w.steps) > 0 {
			at = w.steps[len(w.steps)-1].To
		}
		for _, s := range w.turn.Next() {
			if s.From != at || at == Off {
				continue
			}
			next, _ := w.turn.Step(s)
			steps := append(slices.Clip(w.steps), s)
			ways = append(ways, way{next, steps})
			known := slices.IndexFunc(out, func(o Target) bool { return o.To == s.To })
			switch {
			case known < 0:
				out = append(out, Target{s.To, steps})
			case len(out[known].Steps) > 1 && !slices.Equal(struck(out[known].Steps), struck(steps)):
				apart = append(apart, s.To)
			}
		}
	}
	return slices.DeleteFunc(out, func(o Target) bool { return slices.Contains(apart, o.To) }), apart
}

// struck are the points on which steps hit.
func struck(steps []Step) (out []int) {
	for _, s := range steps {
		if s.Hit {
			out = append(out, s.To)
		}
	}
	return out
}

// WhyNot says why the checker on a place cannot move now; it is empty where it can.
func (t Turn) WhyNot(from int) string {
	switch {
	case slices.Contains(t.Movable(), from):
		return ""
	case t.at.Won():
		return "The game is won."
	case len(t.Left()) == 0 && t.Roll.Double():
		return "All four are used."
	case len(t.Left()) == 0:
		return "Both dice are used."
	case from == Off:
		return "A checker that is off stays off."
	case from < Off || from > Bar || t.at.Own[from] == 0:
		return "None of your checkers is on " + the(from) + "."
	case from != Bar && t.at.Own[Bar] > 1:
		return "First enter the checkers that wait on the bar."
	case from != Bar && t.at.Own[Bar] == 1:
		return "First enter the checker that waits on the bar."
	}
	dice := t.Left()
	var says []string
	for i := range kinds(dice) {
		if t.at.blocks(from, dice[i]) == free {
			return t.barred(from, i)
		}
		if s := t.at.told(from, dice[i]); !slices.Contains(says, s) {
			says = append(says, s)
		}
	}
	return strings.Join(says, " ")
}

// WhyNotTo says why the checker on from cannot go to a place now; it is empty where it can.
func (t Turn) WhyNotTo(from, to int) string {
	if why := t.WhyNot(from); why != "" {
		return why
	}
	targets, apart := t.targets(from)
	switch {
	case slices.ContainsFunc(targets, func(o Target) bool { return o.To == to }):
		return ""
	case slices.Contains(apart, to):
		return fmt.Sprintf("One way to %d hits and another does not, so go one step at a time.", to)
	case to >= from || to < Off:
		return "A checker moves only towards your 1 point."
	}
	dice := t.Left()
	for i := range kinds(dice) {
		if max(Off, from-dice[i]) != to {
			continue
		}
		if t.at.blocks(from, dice[i]) == free {
			return t.barred(from, i)
		}
		return t.at.told(from, dice[i])
	}
	if to == Off {
		if t.at.Own.Highest() > Home {
			return notHome
		}
		return "No number left takes a checker off " + the(from) + "."
	}
	return fmt.Sprintf("No number left leads from %s to %d.", the(from), to)
}

// the is a place within a sentence.
func the(place int) string {
	if place == Bar {
		return "the bar"
	}
	return name(place)
}

const notHome = "No checker goes off before all are in the home board."

// told says what keeps the checker on a place from a step by a die that is not free to it. That another waits
// on the bar has been said before.
func (p Position) told(from, die int) string {
	switch p.blocks(from, die) {
	case closed:
		return fmt.Sprintf("The %d leads to %d, which is closed.", die, from-die)
	case behind:
		return fmt.Sprintf("A %d takes a checker off %d only while none stands behind it.", die, from)
	}
	return notHome
}

// barred says why a step allowed by itself, by the ith of the two dice, is not the first of a complete turn.
func (t Turn) barred(from, i int) string {
	if !t.both {
		return fmt.Sprintf("Only one of the numbers can be played, so it has to be the larger, the %d.", t.only)
	}
	dice := t.Left()
	step := t.at.step(from, dice[i])
	return fmt.Sprintf("After %s the %d could not be played. Both numbers have to be used.", step.Text(), without(dice, i)[0])
}

// WhyStuck says why no step can be made although dice are left; it is empty otherwise.
func (t Turn) WhyStuck() string {
	dice := t.Left()
	if len(dice) == 0 || t.at.Won() || len(t.Next()) > 0 {
		return ""
	}
	if len(t.made) > 0 && t.Roll.Double() {
		return fmt.Sprintf("No further %d can be played.", dice[0])
	}
	if len(t.made) > 0 {
		return fmt.Sprintf("The %d cannot be played.", dice[0])
	}
	shut := t.at.Own[Bar] > 0
	for die := 1; die <= Faces; die++ {
		shut = shut && t.at.blocks(Bar, die) == closed
	}
	switch {
	case shut:
		return "No step: every point of the home board is closed."
	case t.Roll.Double():
		return fmt.Sprintf("No step: the %d cannot be played.", dice[0])
	}
	return fmt.Sprintf("No step: neither the %d nor the %d can be played.", dice[0], dice[1])
}
