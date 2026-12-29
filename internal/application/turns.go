package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

type words = ink.Words

// lastPage is a page of the turns that is past any last one, which then shows.
const lastPage = 1 << 20

// TurnRow is a roll of a game with what was made of it. Back is the number of the turn to go back to by a tap, 0
// where there is no way back. Side is None for an opening throw of two equal dice.
type TurnRow struct {
	Number, Roll, Steps string
	Who                 words
	Side                match.Side
	Back                int
}

// TurnsView is a page of the turns of a game.
type TurnsView struct {
	Info  string
	Pale  match.Side
	Rows  []TurnRow
	Says  []string
	Page  int
	Pages int
	Taps  bool // whether a tap on some turn of the game goes back to it
}

// Turns are the rolls of the game that shows in their order, each with its turn: so many to a page, fewer where they
// answer taps. The last page is always a full one.
func (t *Desk) Turns(most, tapped int) TurnsView {
	g := t.Sit.Game()
	game, n := t.m.Game(), len(t.m.Games())
	if t.s.Replayed {
		at, of := t.at()
		game, n = of, at.game+1
	}
	v := TurnsView{Pale: match.Side(g.Set.Pale), Info: fmt.Sprintf("%s against %s, game %d", t.Spoken(g, 0), t.Spoken(g, 1), n)}
	if g.Set.Length == match.One {
		v.Info = fmt.Sprintf("%s against %s", t.Spoken(g, 0), t.Spoken(g, 1))
	}
	rows := t.rows(g, game)
	if v.Taps = slices.ContainsFunc(rows, func(r TurnRow) bool { return r.Back > 0 }); v.Taps {
		most = tapped
	}
	v.Pages = max(1, (len(rows)+most-1)/most)
	v.Page = min(t.S.List, v.Pages-1)
	to := len(rows) - (v.Pages-1-v.Page)*most
	v.Rows = rows[max(0, to-most):to]
	v.Says = []string{
		"13/8 is a step from point 13 to point 8, each player counting from their own side. A star is a hit; (2) means twice.",
		"Every roll of the game is kept here, before anybody sees it.",
	}
	if v.Taps {
		v.Says[1] += " Tap a turn to go back to it."
	}
	return v
}

func (t *Desk) rows(g Game, game match.Game) (rows []TurnRow) {
	for _, tie := range game.Ties {
		rows = append(rows, TurnRow{Who: gamedesk.Said("opening"), Roll: tie.Text(), Steps: "both the same, thrown again", Side: match.None})
	}
	var by match.Side
	for i, roll := range game.Book {
		r := TurnRow{Number: number(i + 1), Roll: roll.Text()}
		switch {
		case i < len(game.Turns):
			turn := game.Turns[i]
			by = turn.By
			if r.Steps = gammon.Text(turn.Steps); !t.s.Replayed && t.returns(i+1) {
				r.Back = i + 1
			}
		case i == len(game.Turns) && t.m.Phase() == match.Rolled:
			r.Steps, by = "to be played", t.m.Turn()
		default:
			if by = by.Other(); i == len(game.Turns) {
				by = t.m.Turn()
			}
			r.Steps = "from before a turn was taken back, comes again"
			if game.Result != nil {
				r.Steps = "not used"
			}
		}
		r.Side, r.Who = by, t.Sitter(g, int(max(by, 0)))
		rows = append(rows, r)
	}
	return rows
}
