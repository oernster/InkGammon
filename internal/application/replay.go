package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// moment is a place in a match that is played through: after so many turns of a game, else its end where no turn
// brought that.
type moment struct {
	game, turn int
	end        bool
}

// moments are all of a match in order.
func moments(m match.Match) (out []moment) {
	for i, g := range m.Games() {
		for n := range len(g.Turns) + 1 {
			out = append(out, moment{game: i, turn: n})
		}
		if g.Result != nil && g.Result.How != match.Borne {
			out = append(out, moment{i, len(g.Turns), true})
		}
	}
	return out
}

// at is the moment of the match that shows and the game it is in.
func (t *Desk) at() (moment, match.Game) {
	of := moments(t.m)
	at := of[min(t.S.Step, len(of)-1)]
	return at, t.m.Games()[at.game]
}

// score is what each side had once so many games were over.
func score(m match.Match, games int) (s [2]int) {
	for _, g := range m.Games()[:games] {
		if g.Result != nil {
			s[g.Result.Winner] += g.Result.Points
		}
	}
	return s
}

// replay is a page of a match played through.
func (t *Desk) replay(v *Table) {
	at, game := t.at()
	g, b := t.Sit.Game(), &v.Board
	of := t.points(g, score(t.m, at.game))
	*b = Board{At: match.Board{gammon.Start().Own, gammon.Start().Own}, Near: match.Side(g.Set.Near), Pale: match.Side(g.Set.Pale), Counts: near(g),
		Cube: match.Cube{Value: 1, Owner: match.None}, HasCube: t.m.Length > match.Shortest && !game.Crawford}
	v.Steps, v.Step = len(moments(t.m))-1, t.S.Step
	v.Said = fmt.Sprintf("After turn %d of %d.", at.turn, len(game.Turns))
	if at.turn == 0 {
		v.Said = "Before the first roll."
	} else {
		last := game.Turns[at.turn-1]
		b.At, b.Cube, b.Dice, b.Marks = last.After, last.Cube, thrown(last.Roll, last.Roll.Dice(), last.By), moved(last)
		b.Counts, b.Note = t.counts(last.By.Other()), t.told(last, "")
		v.Plates[last.By].Tag = "moved"
	}
	if at.turn < len(game.Turns) { // a cube taken before the next turn shows from here on
		b.Cube = game.Turns[at.turn].Cube
	}
	if r := game.Result; r != nil {
		v.Beside = fmt.Sprintf("%s won game %d, a %s.", t.Spoken(g, int(r.Winner)), at.game+1, r.Level.Name())
		if at.end || at.turn == len(game.Turns) && r.How == match.Borne {
			v.Said, v.Beside, of = t.brought(g, *r), "", t.points(g, score(t.m, at.game+1))
			b.Cube.Value = r.Cube
			for i := range v.Plates {
				v.Plates[i].Tag = ""
			}
			v.Plates[r.Winner].Tag = won
		}
	}
	if v.Step == v.Steps {
		v.Said, v.Beside = t.result(g), t.counted(g)
	}
	v.Info = fmt.Sprintf("Game %d of %d, %s", at.game+1, len(t.m.Games()), gamedesk.Counts(g))
	if g.Set.Length == match.One {
		v.Info = "One game, " + gamedesk.Counts(g)
	}
	t.seats(v, b.At, of)
	b.Legend = t.cube(*b)
	v.Tools = []gamedesk.Act{gamedesk.GoHome, gamedesk.GoGames, GoTurns, gamedesk.Notes}
	for step, m := range moments(t.m) {
		if m.turn == 0 && !m.end && (m.game == at.game-1 || m.game == at.game+1) {
			v.Buttons = append(v.Buttons, gamedesk.Button{Label: fmt.Sprintf("Game %d", m.game+1), Act: gamedesk.Step, At: step})
		}
	}
}

// brought is how a game ended with the points it gave.
func (t *Desk) brought(g Game, r match.Result) string {
	wins, loses := t.Spoken(g, int(r.Winner)), t.Spoken(g, int(r.Winner.Other()))
	gives := points(r.Points)
	if g.Set.Length == match.One {
		gives = ""
	}
	switch {
	case r.How == match.Passed:
		return fmt.Sprintf("%s passes. %s gets %s.", loses, wins, gives)
	case r.How == match.Resigned && gives == "":
		return fmt.Sprintf("%s wins: %s resigned a %s.", wins, loses, r.Level.Name())
	case r.How == match.Resigned:
		return fmt.Sprintf("%s resigned a %s. %s gets %s.", loses, r.Level.Name(), wins, gives)
	}
	says := wins + " wins"
	if r.Level > gammon.Single {
		says += " a " + r.Level.Name()
	}
	if gives != "" {
		says += ": " + gives
	}
	return says + "."
}

// result is how a match ended.
func (t *Desk) result(g Game) string {
	if g.End.Winner == played.Nobody {
		return "The match was stopped. Nobody won it."
	}
	wins, loses := t.Spoken(g, g.End.Winner), t.Spoken(g, 1-g.End.Winner)
	of := t.m.Score()
	switch {
	case g.End.Reason == played.TimeUp:
		return fmt.Sprintf("%s wins: %s ran out of time.", wins, loses)
	case g.Set.Length == match.One:
		return t.brought(g, *t.m.Game().Result)
	}
	return fmt.Sprintf("%s wins the match, %d to %d.", wins, of[g.End.Winner], of[1-g.End.Winner])
}

// counted is what a match that ended did to the ratings, else why it did nothing.
func (t *Desk) counted(g Game) string {
	switch {
	case g.Counts():
		return "Both ratings changed."
	case g.End.Void:
		return "No rating changed, since it was stopped."
	case hasMachine(g):
		return "Matches against the computer change no rating."
	}
	return "Casual: no rating changed."
}

func hasMachine(g Game) bool { return gamedesk.Machine(g) != gamedesk.None }
