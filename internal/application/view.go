package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/gamedesk"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// Answer is a button with a line under its name.
type Answer struct {
	Label, Under string
	Act          gamedesk.Act
	At           int
	Strong       bool
}

// Tried is a turn tried, as it is compared with the others. On is the one the board shows.
type Tried struct {
	Steps, Pips, Single string
	On                  bool
}

// Table is a match's page: the match itself, a turn being tried in it or an ended one played through. Brief says
// the same as Said where there is less room.
type Table struct {
	gamedesk.Table
	Board   Board
	Brief   string
	Answers []Answer
	Tries   []Tried
}

// What is said on a plate of who acts, who has to answer and who won.
const (
	moves   = "to move"
	answers = "to answer"
	won     = "won"
)

// Table is the match's page as it stands.
func (t *Desk) Table() Table {
	g := t.Sit.Game()
	v := Table{Table: t.Desk.Table(func(Game, int) string { return "" }), Board: t.board(t.m)}
	for i := range v.Plates {
		v.Plates[i].Tag = ""
	}
	v.Info = t.info(g)
	t.seats(&v, v.Board.At, t.points(g, t.m.Score()))
	v.Tools = []gamedesk.Act{gamedesk.GoHome}
	switch {
	case t.S.Page == gamedesk.Replay:
		t.replay(&v)
	case t.S.Page == gamedesk.Trying:
		t.trying(&v)
	case g.Over():
		t.over(&v)
	case t.timedOut():
		t.outOfTime(&v)
	case g.Paused:
		t.Paused(&v.Table, "The board")
	case t.Ask != gamedesk.Nothing:
		t.question(&v)
	default:
		t.playing(&v)
	}
	if t.Says != "" {
		v.Said, v.Brief = t.Says, ""
		if strings.Contains(t.Says, "/") {
			v.Board.Legend = []string{"13/7 means from point 13 to point 7."}
		}
	}
	return v
}

// info is what match this is, under the title.
func (t *Desk) info(g Game) string {
	counts, games := gamedesk.Counts(g), len(t.m.Games())
	switch {
	case g.Set.Length == match.One:
		return "One game, " + counts
	case g.Over():
		return fmt.Sprintf("%s, %s match", gamedesk.Many(games, "game"), counts)
	case t.m.Phase() == match.GameOver:
		return fmt.Sprintf("Game %d, %s", games, gamedesk.Many(len(t.m.Game().Turns), "turn"))
	case t.m.Game().Crawford:
		return "Crawford game, " + counts
	}
	return fmt.Sprintf("Game %d, %s match", games, counts)
}

// points is the first line of each plate: how far each side is in the match, nothing in a single game.
func (t *Desk) points(g Game, of [2]int) (out [2]string) {
	for i, n := range of {
		switch {
		case g.Set.Length == match.One:
		case hasMachine(g):
			out[i] = fmt.Sprintf("%d of %d", n, g.Set.Length)
		default:
			out[i] = fmt.Sprintf("%s of %d", points(n), g.Set.Length)
		}
		if i == gamedesk.Machine(g) {
			out[i] = strings.TrimSuffix(t.Level(g, i)+", "+out[i], ", ")
		}
	}
	return out
}

// seats fills in the plates of a board: the points, how many are off and the pips.
func (t *Desk) seats(v *Table, at match.Board, of [2]string) {
	for i := range v.Plates {
		pips, off := fmt.Sprintf("%d pips", at[i].Pips()), ""
		if n := at[i][gammon.Off]; n > 0 {
			off = fmt.Sprintf(", %d off", n)
		}
		if v.Plates[i].Under, v.Plates[i].More = of[i]+off, pips; of[i] == "" {
			v.Plates[i].Under, v.Plates[i].More = pips+off, ""
		}
	}
}

// told is a turn that was made in words, a name before it where there is one.
func (t *Desk) told(turn *match.Turn, before string) string {
	return fmt.Sprintf("%s%s, %s: %s", before, t.Spoken(t.Sit.Game(), int(turn.By)), turn.Roll.Text(), gammon.Text(turn.Steps))
}

// lastTurn shows the turn made before, in words and with marks.
func (t *Desk) lastTurn(b *Board) {
	if turns := t.m.Game().Turns; len(turns) > 0 {
		last := turns[len(turns)-1]
		b.Note, b.Marks = t.told(last, "Last turn: "), moved(last)
	}
}

// cube is the legend of what lies on a board besides the marks.
func (t *Desk) cube(b Board) (out []string) {
	if crowded(b.At) {
		out = append(out, "A number on a checker tells how many stand there.")
	}
	switch {
	case !b.HasCube:
	case b.Cube.Owner != match.None:
		out = append(out, fmt.Sprintf("The cube at %d lies with %s, who alone may double next.", b.Cube.Value, t.Spoken(t.Sit.Game(), int(b.Cube.Owner))))
	default:
		out = append(out, one)
	}
	return out
}

// one is the key of the cube in the middle.
const one = "The cube shows 64 while it counts 1."

// tools are those of a match that goes on.
func (t *Desk) tools() (of []gamedesk.Act) {
	of = []gamedesk.Act{gamedesk.GoHome}
	begun := t.m.Phase() == match.Rolled && len(t.turn.Made()) > 0
	if t.lastOwn() > 0 && !begun {
		of = append(of, gamedesk.TakeBack)
	}
	if t.canTry() {
		of = append(of, gamedesk.TryMove)
	}
	if game := t.m.Game(); len(game.Book)+len(game.Ties) > 0 {
		of = append(of, GoTurns)
	}
	if t.m.MayResign() {
		of = append(of, gamedesk.Resign)
	}
	return of
}

// playing fills in a match that goes on.
func (t *Desk) playing(v *Table) {
	g, b := t.Sit.Game(), &v.Board
	b.Legend, v.Tools = t.cube(*b), t.tools()
	acts := t.m.Acts()
	if acts != match.None {
		v.Plates[acts].Tag = moves
	}
	who := t.Spoken(g, t.Sit.Turn())
	switch t.m.Phase() {
	case match.Opening:
		v.Said = "Each side throws one die. The higher starts."
		v.Buttons = []gamedesk.Button{{Label: "Roll", Act: Roll, Strong: true}}
	case match.ToRoll:
		t.lastTurn(b)
		t.toRoll(v, who)
	case match.Doubled:
		t.lastTurn(b)
		t.doubled(v)
	case match.Rolled:
		t.rolled(v, who)
	case match.Resigning:
		t.resigning(v)
	case match.GameOver:
		t.gameOver(v)
	}
	if g.Clock.Timed() && len(b.Legend) < 2 && t.m.Phase() < match.GameOver {
		b.Legend = append(b.Legend, "A clock that runs is shown anew once a minute, every 10 s in its last one.")
	}
	if t.Failed {
		v.Fault()
	}
}

// toRoll fills in the moment before a roll.
func (t *Desk) toRoll(v *Table, who string) {
	if t.m.Game().Crawford {
		s := t.m.Score()
		ahead := 0
		if s[1] > s[0] {
			ahead = 1
		}
		v.Board.Legend = []string{t.Spoken(t.Sit.Game(), ahead) + " is one point from the match, so this game alone has no cube."}
	}
	if !v.Live {
		v.Said, v.Brief = "The computer is about to roll.", ""
		return
	}
	v.Buttons = []gamedesk.Button{{Label: "Roll", Act: Roll, Strong: true}}
	v.Said = who + ": roll the dice."
	if t.m.MayDouble() {
		v.Said = who + ": roll or offer to double."
		v.Buttons = append(v.Buttons, gamedesk.Button{Label: "Double", Act: Double})
	}
	if due, ok := t.m.Due(); ok {
		v.Said = fmt.Sprintf("%s: this turn has its %s from before.", who, due.Text())
	}
}

// doubled fills in a double that waits for its answer.
func (t *Desk) doubled(v *Table) {
	g, by := t.Sit.Game(), int(t.m.Turn())
	offers, other := t.Spoken(g, by), t.Spoken(g, 1-by)
	now, then := t.m.Cube().Value, t.m.Offered()
	v.Said = fmt.Sprintf("%s doubles, from %d to %d. Does %s take it?", offers, now, then, other)
	v.Plates[1-by].Tag = answers
	taken := fmt.Sprintf("Taken, it shows %d and lies with %s.", then, other)
	if now == 1 {
		taken = one + " " + taken
	}
	v.Board.Legend = []string{taken}
	if v.Live {
		v.Answers = []Answer{
			{Label: "Take", Under: fmt.Sprintf("play on for %d", then), Act: Take, Strong: true},
			{Label: "Pass", Under: offers + " gets " + points(now), Act: Pass},
		}
	}
}

// rolled fills in a turn to be made.
func (t *Desk) rolled(v *Table, who string) {
	b, turn, side := &v.Board, t.turn, t.m.Turn()
	b.At = boardOf(turn, side)
	t.seats(v, b.At, t.points(t.Sit.Game(), t.m.Score()))
	b.Dice = t.dice(turn)
	roll := t.m.Roll()
	if !v.Live {
		t.lastTurn(b)
		v.Said, v.Buttons = fmt.Sprintf("The computer has %s and is thinking.", roll.Text()), []gamedesk.Button{{Label: "Play now", Act: gamedesk.MoveNow, Strong: true}}
		return
	}
	b.Live = true
	made := len(turn.Made())
	if made > 0 {
		b.Note = fmt.Sprintf("This turn, %s: %s", roll.Text(), gammon.Text(turn.Made()))
		v.Buttons = []gamedesk.Button{{Label: "Step back", Act: StepBack}}
		if made > 1 {
			v.Buttons = append(v.Buttons, gamedesk.Button{Label: "Start again", Act: StartAgain})
		}
		b.Legend = slices.Insert(b.Legend, 0, "A crossed die has been used.")
	}
	switch {
	case made == 0 && turn.Complete():
		b.Live = false
		v.Said, v.Buttons = turn.WhyStuck(), []gamedesk.Button{{Label: "Go on", Act: Done, Strong: true}}
		if turn.Position().Own[gammon.Bar] > 0 {
			b.Legend = []string{"A checker on the bar has to enter before any other may move."}
		}
	case turn.Complete():
		b.Marks = came(turn, side)
		v.Said = finished(turn) + " Tap Done to end the turn."
		v.Buttons = append([]gamedesk.Button{{Label: "Done", Act: Done, Strong: true}}, v.Buttons...)
	default:
		t.toStep(v, turn, who)
	}
	if t.m.Rated && !t.m.MayResign() && len(b.Legend) < 2 {
		b.Legend = append(b.Legend, "In a rated match nobody can resign while the two sides may still meet.")
	}
	if two := t.Sit.Game().People() == len(v.Plates); two && b.Counts != b.Near && len(b.Legend) > 0 {
		b.Legend[0] = "The points are numbered for whoever is to move. " + b.Legend[0]
	}
}

// boardOf is where all stand in a turn of a side.
func boardOf(turn gammon.Turn, side match.Side) (b match.Board) {
	b[side], b[side.Other()] = turn.Position().Own, turn.Position().Other
	return b
}

// finished is why no more steps follow.
func finished(turn gammon.Turn) string {
	switch n := len(turn.Left()); {
	case n > 0:
		return "No more can be played."
	case len(turn.Made()) > 2:
		return "All four are used."
	}
	return "Both dice are used."
}

// opens reports whether the turn being made is the first of its game.
func (t *Desk) opens() bool { return len(t.m.Game().Turns) == 0 }

// dice are those of the turn being made; the opening ones lie with whoever threw them.
func (t *Desk) dice(turn gammon.Turn) []Die {
	of := thrown(t.m.Roll(), turn.Left(), t.m.Turn())
	if t.opens() {
		of[1].Side = of[0].Side.Other()
	}
	return of
}

// toStep says what to tap for the next step.
func (t *Desk) toStep(v *Table, turn gammon.Turn, who string) {
	b, side, roll := &v.Board, t.m.Turn(), t.m.Roll()
	b.Marks = movable(turn, side, t.chosen)
	if t.chosen != gamedesk.None {
		b.Marks = append(b.Marks, goes(turn, side, t.chosen)...)
	}
	made := len(turn.Made())
	if made == 0 && len(turn.Ends()) == 1 {
		v.Buttons = []gamedesk.Button{{Label: "Play it", Act: PlayIt}}
	}
	off := slices.IndexFunc(b.Marks, func(m Mark) bool { return m.Point == gammon.Off })
	switch {
	case t.chosen == gammon.Bar:
		v.Said = "First enter the checker that waits on the bar."
	case t.chosen != gamedesk.None && off >= 0:
		v.Said = fmt.Sprintf("%s has %s. A %d takes a checker off.", who, roll.Text(), takesOff(turn, t.chosen))
	case t.chosen != gamedesk.None:
		v.Said = fmt.Sprintf("%s has %s. Tap where the checker goes.", who, roll.Text())
	case made > 0:
		v.Said = fmt.Sprintf("%s has %s left. Tap a checker.", who, left(turn))
	case t.opens():
		other := t.Spoken(t.Sit.Game(), 1-int(side))
		v.Brief = fmt.Sprintf("%s starts with %s.", who, roll.Text())
		v.Said = fmt.Sprintf("%s threw %d, %s threw %d. %s", who, roll.High, other, roll.Low, v.Brief)
		b.Legend = append([]string{"Each threw one die. The higher starts and plays both numbers."}, b.Legend...)
	default:
		v.Said = fmt.Sprintf("%s has %s. Tap a checker.", who, roll.Text())
	}
}

// takesOff is the die that takes the checker on a place off: its own number, else the larger one.
func takesOff(turn gammon.Turn, from int) int {
	if slices.Contains(turn.Left(), from) {
		return from
	}
	return slices.Max(turn.Left())
}

// left are the dice still to be played, in words.
func left(turn gammon.Turn) string {
	of := turn.Left()
	if len(of) > 1 {
		return fmt.Sprintf("%d times %d", len(of), of[0])
	}
	return "the " + number(of[0])
}
