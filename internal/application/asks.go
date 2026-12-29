package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/gamedesk"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// resigning fills in an offer to lose a game that waits for its answer.
func (t *Desk) resigning(v *Table) {
	g := t.Sit.Game()
	side, level := t.m.Resignation()
	loses, wins := t.Spoken(g, int(side)), t.Spoken(g, int(side.Other()))
	v.Said = fmt.Sprintf("%s resigns a %s. Does %s accept?", loses, level.Name(), wins)
	v.Plates[side.Other()].Tag = answers
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	if v.Live {
		v.Answers = []Answer{
			{Label: "Accept", Under: wins + " gets " + points(int(level)*t.m.Cube().Value), Act: Accept, Strong: true},
			{Label: "Refuse", Under: "the game goes on", Act: Refuse},
		}
	}
}

// question fills in what is asked with its answers.
func (t *Desk) question(v *Table) {
	g := t.Sit.Game()
	v.Board.Legend = t.cube(v.Board)
	switch t.Ask {
	case gamedesk.AskResign:
		t.concession(v)
	case gamedesk.AskBack:
		t.askedBack(v)
	case askWithdraw:
		by := int(t.m.Turn())
		v.Said = fmt.Sprintf("%s asks to take the double back. %s?", t.Spoken(g, by), t.Spoken(g, 1-by))
		v.Plates[1-by].Tag = answers
		v.Table.Answers("Agree", "Decline")
	case askStop:
		v.Said = "Stop this match for good? Both players have to agree."
		if hasMachine(g) {
			v.Said = "Stop this match for good?"
		}
		v.Board.Legend = []string{"It is kept as stopped, with no winner. No rating changes."}
		v.Table.Answers("Yes, stop it", "No, play on")
	default:
		t.Question(&v.Table)
		v.Board.Legend = nil
		if v.Beside != "" {
			v.Board.Legend, v.Beside = []string{v.Beside}, ""
		}
	}
}

// concession asks how much of the game is given up.
func (t *Desk) concession(v *Table) {
	g := t.Sit.Game()
	side := match.Side(t.Resigns())
	v.Said = t.Spoken(g, int(side)) + " resigns. How much?"
	for _, l := range gammon.Levels {
		name := l.Name()
		v.Answers = append(v.Answers, Answer{Label: strings.ToUpper(name[:1]) + name[1:], Under: points(int(l) * t.m.Cube().Value), Act: Concede, At: int(l)})
	}
	v.Answers = append(v.Answers, Answer{Label: "No, play on", Under: "nothing changes", Act: gamedesk.No})
	asked := t.Spoken(g, int(side.Other()))
	if hasMachine(g) {
		asked = "The computer"
	}
	v.Board.Legend = append([]string{asked + " is asked next and may refuse."}, v.Board.Legend...)
	v.Plates[side].Tag = moves
}

// askedBack asks whoever did not make a turn to agree that it is taken back.
func (t *Desk) askedBack(v *Table) {
	g, game := t.Sit.Game(), t.m.Game()
	turn := game.Turns[t.back-1]
	by := int(turn.By)
	roll := turn.Roll.Text()
	v.Said = fmt.Sprintf("%s asks to go back to their %s. %s?", t.Spoken(g, by), roll, t.Spoken(g, 1-by))
	v.Board.Note = "Back to " + roll + "."
	var after []string
	for _, r := range game.Book[t.back:] {
		after = append(after, r.Text())
	}
	switch n := len(after); {
	case n > mostNamed:
		v.Board.Note += fmt.Sprintf(" After it come the same %d rolls again.", n)
	case n > 1:
		v.Board.Note += " After it come " + among(after) + " again."
	case n == 1:
		v.Board.Note += " After it comes " + after[0] + " again."
	}
	v.Board.Legend = append([]string{"Taking back never changes the dice."}, v.Board.Legend...)
	v.Plates[1-by].Tag = answers
	v.Table.Answers("Agree", "Decline")
}

// mostNamed is how many rolls to come again are named one by one, else how many games of a match.
const mostNamed = 12

// outOfTime asks how a casual match goes on whose clock ran out.
func (t *Desk) outOfTime(v *Table) {
	g, late := t.Sit.Game(), t.Sit.Turn()
	loses, wins := t.Spoken(g, late), t.Spoken(g, 1-late)
	v.Said = fmt.Sprintf("%s ran out of time. How does it go on?", loses)
	v.Board.Legend = []string{fmt.Sprintf("In a casual match %s decides: the match is over or both play on without clocks.", wins)}
	v.Plates[1-late].Tag = answers
	v.Answers = []Answer{
		{Label: "End the match", Under: wins + " wins it", Act: TimeWins},
		{Label: "Play on", Under: "without clocks", Act: Untimed, Strong: true},
	}
}

// finals puts the last turn of a game under its board.
func (t *Desk) finals(b *Board) {
	turns := t.m.Game().Turns
	if len(turns) == 0 {
		return
	}
	last := turns[len(turns)-1]
	b.Dice = thrown(last.Roll, last.Roll.Dice(), last.By)
	b.Note = fmt.Sprintf("Last turn: %s: %s", last.Roll.Text(), gammon.Text(last.Steps))
}

// gameOver fills in the end of a game with the match going on.
func (t *Desk) gameOver(v *Table) {
	g, r, b := t.Sit.Game(), *t.m.Game().Result, &v.Board
	t.finals(b)
	loses := t.Spoken(g, int(r.Winner.Other()))
	v.Said = t.brought(g, r)
	b.Legend = nil
	switch {
	case r.How == match.Passed:
		b.Legend = append(b.Legend, "Whoever passes loses what the game counted before the double.")
	case r.How == match.Resigned:
	case r.Level == gammon.Gammon:
		b.Legend = append(b.Legend, fmt.Sprintf("A gammon counts double: %s has borne off no checker.", loses))
	case r.Level == gammon.Backgammon:
		b.Legend = append(b.Legend, fmt.Sprintf("A backgammon counts three times: %s has none off and one still on the bar or in the winner's home.", loses))
	case r.Cube > 1:
		b.Legend = append(b.Legend, fmt.Sprintf("The cube stood at %d.", r.Cube))
	}
	if t.m.CrawfordNext() {
		b.Legend = append(b.Legend, "The next is the Crawford game, played without the cube.")
	}
	v.Plates[r.Winner].Tag = won
	v.Tools = []gamedesk.Act{gamedesk.GoHome, GoTurns, gamedesk.Notes}
	v.Buttons = []gamedesk.Button{{Label: "Next game", Act: NextGame, Strong: true}}
}

// over fills in a match that has ended.
func (t *Desk) over(v *Table) {
	g, b := t.Sit.Game(), &v.Board
	t.finals(b)
	v.Said = t.result(g)
	var of []string
	for _, game := range t.m.Games() {
		if game.Result != nil {
			of = append(of, number(game.Result.Points))
		}
	}
	if n := len(of); n > 1 {
		b.Note = "The games: " + among(of) + " points"
		if n > mostNamed {
			b.Note = fmt.Sprintf("The last %d games: %s points", mostNamed, among(of[n-mostNamed:]))
		}
	}
	b.Legend = nil
	if s := t.m.Score(); g.Set.Length != match.One && max(s[0], s[1]) > g.Set.Length {
		b.Legend = []string{"Points over the length are shown as they were won."}
	}
	b.Legend = append(b.Legend, "The match is under Saved games. "+t.counted(g))
	if g.End.Winner >= 0 {
		v.Plates[g.End.Winner].Tag = won
	}
	v.Tools = []gamedesk.Act{gamedesk.GoHome, GoTurns, gamedesk.Notes}
	v.Buttons = []gamedesk.Button{{Label: "Another match", Act: gamedesk.Rematch, Strong: true}}
}

// trying fills in a turn tried apart from the match.
func (t *Desk) trying(v *Table) {
	b, turn, side := &v.Board, t.try.now, t.m.Turn()
	v.Title, v.Said = "Trying", "Trying: the match itself stands still."
	b.At, b.Live, b.Dice = boardOf(turn, side), true, t.dice(turn)
	t.seats(v, b.At, t.points(t.Sit.Game(), t.m.Score()))
	b.Legend = t.cube(*b)
	v.Plates[side].Tag = moves
	other := t.Spoken(t.Sit.Game(), int(side.Other()))
	for _, k := range t.try.kept {
		at := k.Position()
		single := 0
		for _, n := range at.Own[1:gammon.Bar] {
			if n == 1 {
				single++
			}
		}
		v.Tries = append(v.Tries, Tried{
			Steps: gammon.Text(k.Made()), Pips: fmt.Sprintf("%s: %d pips", other, at.Other.Pips()),
			Single: fmt.Sprintf("Your single checkers: %d", single), On: at == turn.Position(),
		})
	}
	v.Tools = []gamedesk.Act{gamedesk.LeaveTrying}
	switch {
	case turn.Complete():
		v.Tools = []gamedesk.Act{gamedesk.PlayTried, gamedesk.LeaveTrying}
		b.Legend = append([]string{"Tap a checker to try another turn; three are kept to compare."}, b.Legend...)
	default:
		if len(turn.Made()) > 0 {
			v.Tools = []gamedesk.Act{StepBack, gamedesk.LeaveTrying}
		}
		b.Marks = movable(turn, side, t.chosen)
		if t.chosen != gamedesk.None {
			b.Marks = append(b.Marks, goes(turn, side, t.chosen)...)
		}
	}
}

// TriedWith names the roll that turns are tried with.
func (t *Desk) TriedWith() string { return "Tried with " + t.m.Roll().Text() + ":" }
