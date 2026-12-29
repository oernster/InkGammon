package application

import (
	"slices"

	"remarkablepro-common/application/gamedesk"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// Sign is what a mark on the board says, each drawn in a shape of its own.
type Sign int

const (
	Can    Sign = iota // a checker that can move
	Chosen             // the one picked up
	To                 // where it can go
	Hit                // where it can go and hits
	From               // where one came from
	Came               // one that has just moved
	Signs              // the number of them
)

// Says is the key of a sign.
func (s Sign) Says() string {
	return [Signs]string{"can move", "chosen", "can go here", "can go here and hits", "came from here", "just moved"}[s]
}

// Mark is a sign at checker At of a pile, counted from the edge, on a side's own point.
type Mark struct {
	Sign  Sign
	Side  match.Side
	Point int
	At    int
}

// Die is one of a roll; Used is whether a step has taken it.
type Die struct {
	Value int
	Used  bool
	Side  match.Side
}

// Board is what is drawn of one: where all checkers stand, whose side is near, whose numbers the points have, which
// side has the pale checkers and what lies on it. Taps on a live one are counted by side Acts.
type Board struct {
	At                       match.Board
	Near, Counts, Pale, Acts match.Side
	Cube                     match.Cube
	HasCube, Live            bool
	Dice                     []Die
	Marks                    []Mark
	// Note is what is said right under it and Legend what else there is to know of it.
	Note   string
	Legend []string
}

// Pile is how many checkers of a point are drawn; a number tells of more.
const Pile = 5

// top is the outermost checker drawn on a point of a side and next the place over it, if there is one.
func top(of gammon.Checkers, p int) int  { return min(int(of[p]), Pile) - 1 }
func next(of gammon.Checkers, p int) int { return min(int(of[p]), Pile-1) }

// movable marks the checkers that can move but the one on a place.
func movable(turn gammon.Turn, side match.Side, without int) (out []Mark) {
	for _, p := range turn.Movable() {
		if p != without {
			out = append(out, Mark{Can, side, p, top(turn.Position().Own, p)})
		}
	}
	return out
}

// goes marks a checker picked up and where it can go.
func goes(turn gammon.Turn, side match.Side, from int) []Mark {
	own := turn.Position().Own
	out := []Mark{{Chosen, side, from, top(own, from)}}
	for _, to := range turn.Targets(from) {
		m := Mark{To, side, to.To, next(own, to.To)}
		if to.Hits() {
			m.Sign, m.At = Hit, 0
		}
		if to.To == gammon.Off {
			m.At = 0
		}
		out = append(out, m)
	}
	return out
}

// came marks where the steps of a turn ended.
func came(turn gammon.Turn, side match.Side) (out []Mark) {
	seen := map[int]bool{gammon.Off: true}
	for _, s := range turn.Made() {
		if own := turn.Position().Own; own[s.To] > 0 && !seen[s.To] {
			out = append(out, Mark{Came, side, s.To, top(own, s.To)})
		}
		seen[s.To] = true
	}
	return out
}

// moved marks what a turn that was made changed: where its checkers left and where they stand.
func moved(t *match.Turn) (out []Mark) {
	was, now := t.Before[t.By], t.After[t.By]
	for p := 1; p <= gammon.Bar; p++ {
		for i := range min(top(now, p)+1, max(0, int(now[p]-was[p]))) {
			out = append(out, Mark{Came, t.By, p, top(now, p) - i})
		}
		if was[p] > now[p] && p != gammon.Bar && t.After[t.By.Other()][gammon.Facing(p)] == 0 {
			out = append(out, Mark{From, t.By, p, next(now, p)})
		}
	}
	return out
}

// thrown are the dice of a roll, all but those left having been used.
func thrown(r gammon.Roll, left []int, side match.Side) (out []Die) {
	left = slices.Clone(left)
	for _, v := range r.Dice() {
		i := slices.Index(left, v)
		if i >= 0 {
			left = slices.Delete(left, i, i+1)
		}
		out = append(out, Die{v, i < 0, side})
	}
	return out
}

// board is an empty one of a match as it stands.
func (t *Desk) board(m match.Match) Board {
	set := t.Sit.Game().Set
	b := Board{At: m.Board(), Near: match.Side(set.Near), Pale: match.Side(set.Pale), Cube: m.Cube(), HasCube: m.HasCube(), Acts: m.Acts()}
	b.Counts = t.counts(m.Turn())
	return b
}

// counts is whose numbers the points have while it is a side's turn: its own, else a person's where the computer
// plays.
func (t *Desk) counts(turn match.Side) match.Side {
	g := t.Sit.Game()
	if turn == match.None || int(turn) == gamedesk.Machine(g) {
		return near(g)
	}
	return turn
}

// near is whose numbers a board has that nobody moves on: those of the side that is near, of the person's against the
// computer.
func near(g Game) match.Side {
	if hasMachine(g) {
		return match.Side(person(g))
	}
	return match.Side(g.Set.Near)
}

// crowded reports whether more checkers stand on a point than are drawn.
func crowded(b match.Board) bool {
	for _, side := range b {
		if slices.Max(side[1:]) > Pile {
			return true
		}
	}
	return false
}
