package application

import (
	"slices"

	"remarkablepro-common/application/gamedesk"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// mostTried is how many turns tried are kept to compare.
const mostTried = 3

// try is a copy of the turn, tried apart from the match, with the complete ones to compare.
type try struct {
	now  gammon.Turn
	kept []gammon.Turn
}

// makes is the turn a tap on the board belongs to and lay what keeps it; false where no tap does anything.
func (t *Desk) makes() (turn gammon.Turn, lay func(gammon.Turn), ok bool) {
	if t.S.Page == gamedesk.Trying {
		return t.try.now, t.tries, true
	}
	return t.turn, t.lays, t.acts(match.Moves)
}

// steps answers a tap that makes a step or takes one back.
func (t *Desk) steps(a gamedesk.Act, at int) {
	turn, lay, ok := t.makes()
	if !ok {
		return
	}
	switch a {
	case Point:
		t.point(turn, lay, at)
	case StepBack:
		lay(turn.Back())
	case StartAgain:
		lay(turn.Again())
	case PlayIt:
		if ends := turn.Ends(); len(turn.Made()) == 0 && len(ends) == 1 {
			turn, _ = turn.Follow(ends[0].Steps)
			lay(turn)
		}
	case ShowTry:
		if t.S.Page == gamedesk.Trying && at < len(t.try.kept) {
			t.try.now = t.try.kept[at]
		}
	}
}

// point answers a tap on a place: the checker there is chosen, else the chosen one goes there, else it is said why
// neither can be.
func (t *Desk) point(turn gammon.Turn, lay func(gammon.Turn), at int) {
	if t.S.Page == gamedesk.Trying && turn.Complete() { // another one is begun
		turn = turn.Again()
		t.try.now = turn
		t.picks()
	}
	if t.chosen == at {
		t.chosen = gamedesk.None
		t.picks()
		return
	}
	if t.chosen != gamedesk.None {
		for _, to := range turn.Targets(t.chosen) {
			if to.To == at {
				for _, s := range to.Steps {
					turn, _ = turn.Step(s)
				}
				lay(turn)
				return
			}
		}
	}
	switch {
	case slices.Contains(turn.Movable(), at):
		t.chosen = at
	case t.chosen != gamedesk.None:
		t.Says = turn.WhyNotTo(t.chosen, at)
	default:
		t.Says = turn.WhyNot(at)
	}
}

// lays keeps the steps of the turn before they show. What cannot be kept is not made.
func (t *Desk) lays(turn gammon.Turn) {
	was := t.s.Laid
	t.s.Laid = Laid{}
	if made := turn.Made(); len(made) > 0 {
		t.s.Laid = t.laid(gammon.Text(made))
	}
	if err := t.Remember(); err != nil {
		t.log.Printf("remembering a step: %v", err)
		t.s.Laid, t.Says = was, gamedesk.NotMade
		return
	}
	t.turn = turn
	t.chosen = gamedesk.None
	t.picks()
}

// tries shows a turn being tried; a complete one is kept to compare in place of the oldest.
func (t *Desk) tries(turn gammon.Turn) {
	t.try.now, t.chosen = turn, gamedesk.None
	t.picks()
	if !turn.Complete() || t.tried() >= 0 {
		return
	}
	t.try.kept = append(t.try.kept, turn)
	t.try.kept = t.try.kept[max(0, len(t.try.kept)-mostTried):]
}

// tried is which of the turns kept to compare ends where the one showing does; None for none.
func (t *Desk) tried() int {
	return slices.IndexFunc(t.try.kept, func(k gammon.Turn) bool { return k.Position() == t.try.now.Position() })
}

// picks chooses the checker on the bar by itself, since no other may move before it.
func (t *Desk) picks() {
	turn := t.turn
	if t.S.Page == gamedesk.Trying {
		turn = t.try.now
	}
	if turn.Position().Own[gammon.Bar] > 0 && len(turn.Movable()) > 0 {
		t.chosen = gammon.Bar
	}
}

// canTry reports whether the turn can be tried apart: in a casual match, before any step is made.
func (t *Desk) canTry() bool {
	return t.S.Page == gamedesk.Play && t.acts(match.Moves) && !t.m.Rated && len(t.turn.Made()) == 0 && !t.turn.Complete()
}
