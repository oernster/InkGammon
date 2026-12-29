package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// sum is what a match kept comes to. A finished one never changes, so it is worked out once.
type sum struct {
	moves   int
	at      match.Match
	won     [2]int // games
	gammons [2]int // of these
	bigger  [2]int // the backgammons
}

func (t *Desk) sum(g Game) sum {
	if s, ok := t.sums[g.ID]; ok && s.moves == len(g.Moves) && s.at.Rated == g.Rated {
		return s
	}
	m, _ := match.Replay(options(g), g.Texts())
	s := sum{moves: len(g.Moves), at: m}
	for _, game := range m.Games() {
		if r := game.Result; r != nil {
			s.won[r.Winner]++
			// By a pass or a resignation the level is what was agreed on, so it counts as it was given.
			switch r.Level {
			case gammon.Gammon:
				s.gammons[r.Winner]++
			case gammon.Backgammon:
				s.bigger[r.Winner]++
			}
		}
	}
	t.sums[g.ID] = s
	return s
}

// Shown is the board a match of a list has come to.
func (t *Desk) Shown(g Game) Board {
	m := t.sum(g).at
	return Board{At: m.Board(), Near: match.Side(g.Set.Near), Pale: match.Side(g.Set.Pale), Counts: near(g), Cube: m.Cube(), HasCube: m.HasCube()}
}

// long is how far a match goes, in words.
func long(g Game) string {
	if g.Set.Length == match.One {
		return "One game"
	}
	return "Match to " + number(g.Set.Length)
}

// About is a match's length, kind and how far it is.
func (t *Desk) About(g Game) string {
	n := len(t.sum(g).at.Games())
	switch {
	case g.Set.Length == match.One:
		return long(g) + ", " + gamedesk.Counts(g)
	case g.Over():
		return fmt.Sprintf("%s, %s, %s", long(g), gamedesk.Counts(g), gamedesk.Many(n, "game"))
	}
	return fmt.Sprintf("%s, game %d, %s", long(g), n, gamedesk.Counts(g))
}

// row puts the score into a line of the list; the players are named with the person first.
func (t *Desk) row(r *gamedesk.Row[Set]) {
	g := r.Game
	score := t.sum(g).at.Score()
	first := person(g)
	far := ""
	if g.Set.Length != match.One {
		far = fmt.Sprintf(", %d to %d", score[first], score[1-first])
	}
	switch {
	case !g.Over():
		r.How = []words{gamedesk.Said("Unfinished" + far)}
	case g.End.Winner == played.Nobody:
		r.How = []words{gamedesk.Said("Stopped" + far)}
	default:
		w := g.End.Winner
		says := " won"
		if g.End.Reason == played.TimeUp {
			says += " on time"
		}
		if far != "" {
			says += fmt.Sprintf(", %d to %d", score[w], score[1-w])
		}
		r.How = []words{t.Sitter(g, w), gamedesk.Said(says)}
	}
}

// someone says of a player how their matches went.
func someone(s *gamedesk.Someone) {
	if y := s.All; y.Games > 0 {
		s.Played = fmt.Sprintf("%s: %d won, %d lost", gamedesk.Many(y.Games, "match"), y.Won, y.Lost)
		if y.Drawn > 0 {
			s.Played += fmt.Sprintf(", %d stopped", y.Drawn)
		}
	}
}

// narrowings are the ways to narrow the list of matches.
func narrowings() []gamedesk.Narrowing[Set] {
	type wanted = gamedesk.Wanted[Set]
	has := func(w played.Sitter) func(Game, int) bool {
		return func(g Game, _ int) bool {
			return slices.ContainsFunc(g.Seats, func(s played.Seat) bool { return s.Who == w })
		}
	}
	length := func(n int) func(Game, int) bool { return func(g Game, _ int) bool { return g.Set.Length == n } }
	by := []wanted{{Button: "Every length"}, {Button: "One game", After: " without a match", Wants: length(match.One)}}
	for _, n := range lengths[1:] {
		by = append(by, wanted{Button: points(n), After: " to " + points(n), Wants: length(n)})
	}
	by = append(by, wanted{Button: "Another", After: " of another length", Wants: func(g Game, _ int) bool { return !slices.Contains(lengths, g.Set.Length) }})
	return []gamedesk.Narrowing[Set]{
		{Under: "by player", Player: true},
		{Under: "by opponent", Choices: []wanted{
			{Button: "Anyone"},
			{Button: "People", After: " between people", Wants: func(g Game, _ int) bool { return !hasMachine(g) }},
			{Button: "A guest", After: " with a guest", Wants: has(played.Guest)},
			{Button: "Computer", After: " against the computer", Wants: has(played.Machine)},
		}},
		{Under: "by length", Choices: by},
		{Under: "by kind", Choices: []wanted{
			{Button: "Every kind"},
			{Button: "Unfinished", Before: "unfinished ", Wants: func(g Game, _ int) bool { return !g.Over() }},
			{Button: "Finished", Before: "finished ", Wants: func(g Game, _ int) bool { return g.Over() && !g.End.Void }},
			{Button: "Stopped", Before: "stopped ", Wants: func(g Game, _ int) bool { return g.Over() && g.End.Void }},
			{Button: "Casual", Before: "casual ", Wants: func(g Game, _ int) bool { return !g.Rated }},
			{Button: "Rated", Before: "rated ", Wants: func(g Game, _ int) bool { return g.Rated }},
		}},
	}
}

// Front is the front page.
func (t *Desk) Front() gamedesk.FrontView[Set] {
	v := t.Desk.Front(func(g Game) (of []string) {
		m := t.sum(g).at
		if of = append(of, long(g)); g.Set.Length != match.One {
			s := m.Score()
			first := person(g)
			of = []string{fmt.Sprintf("%s, game %d", long(g), len(m.Games())), fmt.Sprintf("%s to %d", points(s[first]), s[1-first])}
		}
		return append(of, t.waits(g, m))
	})
	if v.More != "" {
		more := len(t.Book.Games(func(g Game) bool { return !g.Over() })) - 1
		v.More = gamedesk.Many(more, "more unfinished match")
	}
	return v
}

// waits is what a match is waiting for.
func (t *Desk) waits(g Game, m match.Match) string {
	who := func(s match.Side) string { return t.Spoken(g, int(s)) }
	switch m.Phase() {
	case match.Opening:
		return "The opening roll is next"
	case match.ToRoll:
		return who(m.Acts()) + " to roll"
	case match.Rolled:
		return who(m.Acts()) + " to play " + m.Roll().Text()
	case match.GameOver:
		return "The next game is to begin"
	}
	return who(m.Acts()) + " to answer"
}

// nextLength is the next of the lengths a player's figures can be narrowed to: those played, then all of them.
func (t *Desk) nextLength() int {
	next := Every
	for _, g := range t.Book.Games(func(g Game) bool { return g.Over() && g.Has(t.Looked().ID) }) {
		if n := g.Set.Length + 1; n > t.s.Length && (next == Every || n < next) {
			next = n
		}
	}
	return next
}

// Player is the page of the player looked at.
func (t *Desk) Player() gamedesk.PlayerView {
	p := t.Looked()
	mine := t.Book.Games(func(g Game) bool {
		return g.Over() && g.Has(p.ID) && (t.s.Length == Every || g.Set.Length+1 == t.s.Length)
	})
	var all, gammons, bigger [2]int // of games won and lost
	points := map[int]int{}
	for _, g := range mine {
		s := t.sum(g)
		for i, seat := range g.Seats {
			if seat.Who != played.Named || seat.Player != p.ID {
				continue
			}
			points[g.ID] += s.at.Score()[i]
			all[0], all[1] = all[0]+s.won[i], all[1]+s.won[1-i]
			gammons[0], bigger[0] = gammons[0]+s.gammons[i], bigger[0]+s.bigger[i]
		}
	}
	count := func(name string, wanted func(played.Seat) bool) gamedesk.Figure {
		f := gamedesk.Figure{Name: name, Of: make([]int, len(heads))}
		for _, g := range mine {
			for i, seat := range g.Seats {
				if seat.Who != played.Named || seat.Player != p.ID || !wanted(g.Seats[1-i]) {
					continue
				}
				f.Of[0]++
				if f.Of[3] += t.sum(g).at.Score()[i]; g.Won(i) {
					f.Of[1]++
				} else if g.End.Winner != played.Nobody {
					f.Of[2]++
				}
			}
		}
		return f
	}
	v := t.PlayerView(func(Game) bool { return true })
	v.Title = "Local rating"
	v.Tables = []gamedesk.Figures{
		{Title: "Against people", Heads: heads, Rows: t.opponents(p, mine, count)},
		{Title: "Against the computer", Heads: heads},
	}
	for l := range opponent.Levels {
		v.Tables[1].Rows = append(v.Tables[1].Rows, count(l.Name(), func(s played.Seat) bool { return s.Who == played.Machine && s.Level == int(l) }))
	}
	v.Each = "match"
	v.Says = fmt.Sprintf("Worked out on this tablet from its own matches: %d rated so far. ", v.Rated)
	v.Says += fmt.Sprintf("Games won %d and lost %d; of those won %s and %s.", all[0], all[1], gamedesk.Many(gammons[0], "gammon"), gamedesk.Many(bigger[0], "backgammon"))
	if len(mine) > 0 || t.s.Length != Every {
		name := "Every length"
		if t.s.Length != Every {
			name = long(Game{Start: played.Start[Set]{Set: Set{Length: t.s.Length - 1}}})
		}
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: name, Act: NarrowLength})
	}
	return v
}

var heads = []string{"played", "won", "lost", "points"}

// mostRows is how many people a player's page has room for besides the line for all.
const mostRows = 2

// opponents are the figures against those played most, then against all people together.
func (t *Desk) opponents(p played.Player, mine []Game, count func(string, func(played.Seat) bool) gamedesk.Figure) (rows []gamedesk.Figure) {
	for _, o := range t.Book.Players() {
		name := o.Name.Typed
		if name == "" {
			name = "Player " + number(o.ID)
		}
		if f := count(name, func(s played.Seat) bool { return s.Who == played.Named && s.Player == o.ID }); o.ID != p.ID && f.Of[0] > 0 {
			rows = append(rows, f)
		}
	}
	slices.SortStableFunc(rows, func(a, b gamedesk.Figure) int { return b.Of[0] - a.Of[0] })
	rows = rows[:min(len(rows), mostRows)]
	return append(rows, count("Together", func(s played.Seat) bool { return s.Who != played.Machine }))
}
