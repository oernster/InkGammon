package application

import (
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// notWritten is said where a roll could not be kept: its numbers are told to nobody.
const notWritten = "The dice could not be written down, so nobody has seen them. Roll again."

// simple are the taps that do one thing in the match.
var simple = map[gamedesk.Act]match.Kind{
	Double: match.Doubles, Take: match.Takes, Pass: match.Passes, Accept: match.Accepts, Refuse: match.Refuses, NextGame: match.Continues,
}

// plays answers a tap on a match's page.
func (t *Desk) plays(a gamedesk.Act, at int) {
	if kind, ok := simple[a]; ok {
		if t.acts(kind) {
			t.does(match.Action{Kind: kind})
		}
		return
	}
	g := t.Sit.Game()
	switch a {
	case Roll:
		if t.acts(match.Rolls) || t.acts(match.Opens) {
			t.throws()
		}
	case Done:
		if t.acts(match.Moves) && t.turn.Complete() {
			t.does(match.Action{Kind: match.Moves, Steps: t.turn.Made()})
		}
	case Concede:
		if t.Ask == gamedesk.AskResign {
			t.concedes(gammon.Level(at))
		}
	case gamedesk.TakeBack:
		t.asksBack(t.lastOwn())
	case BackTo:
		t.asksBack(at)
	case Withdraw:
		t.Shows()
		t.Asks(askWithdraw)
	case Stop:
		t.Shows()
		t.Asks(askStop)
	case gamedesk.Yes:
		t.agreed()
	case gamedesk.TryMove:
		if t.canTry() {
			t.S.Page = gamedesk.Trying
			t.try.now = t.m.Begins()
			t.picks()
		}
	case gamedesk.PlayTried:
		if turn := t.try.now; t.S.Page == gamedesk.Trying && turn.Complete() {
			t.Shows()
			t.lays(turn)
		}
	case GoTurns:
		t.s.Replayed = t.S.Page == gamedesk.Replay
		t.S.Page, t.S.List = TurnsPage, lastPage
	case LeaveTurns:
		if t.S.Page = gamedesk.Play; t.s.Replayed {
			t.S.Page = gamedesk.Replay
		}
	case TimeWins:
		if t.timedOut() {
			t.Saves(func() error { return t.Sit.Ends(played.End{Winner: 1 - t.Sit.Turn(), Reason: played.TimeUp}) })
		}
	case Untimed:
		if t.timedOut() {
			t.Saves(t.Sit.Untimed)
		}
	case gamedesk.Rematch:
		if g.Over() {
			t.Begins(Game{Start: g.Start})
		}
	}
}

// acts reports whether someone at the tablet can do what is of a kind now.
func (t *Desk) acts(k match.Kind) bool { return t.Live() && t.m.Can(k) }

// does does something in the match and shows it once it is saved. Time that ran out before it shows instead.
func (t *Desk) does(a match.Action) bool {
	next, err := t.m.Play(a)
	if err == nil {
		err = t.Sit.Play(match.Text(a), ended(next))
	}
	switch {
	case err == nil:
		if a.Kind == match.Moves {
			t.s.Laid = Laid{}
		}
		t.Shows()
		return true
	case errors.Is(err, sitting.ErrTime) && (t.Sit.Game().Over() || t.Sit.Game().Paused):
		t.Shows()
		return false
	}
	t.log.Printf("match %d, action %d was not made: %v", t.Sit.Game().ID, len(t.Sit.Game().Moves)+1, err)
	t.Says = gamedesk.NotMade
	return false
}

// throws rolls: the opening dice until they differ, else those of the turn. A turn that had its roll before one was
// taken back has the same again.
func (t *Desk) throws() {
	id := t.Sit.Game().ID
	for {
		a := match.Action{Kind: match.Rolls}
		if due, ok := t.m.Due(); ok {
			a.Roll = due
		} else {
			moves := len(t.Sit.Game().Moves)
			if t.drawn.match != id || t.drawn.moves != moves {
				t.drawn = drawn{id, moves, [2]int{t.die(), t.die()}}
			}
			a.Dice = t.drawn.dice
			a.Roll, _ = gammon.Thrown(a.Dice[0], a.Dice[1])
		}
		if t.m.Phase() == match.Opening {
			a.Kind = match.Opens
		}
		if !t.does(a) {
			if t.Says != "" {
				t.Says = notWritten
			}
			return
		}
		if t.m.Phase() != match.Opening {
			return
		}
	}
}

// concedes offers to lose the game at a level. The computer answers at once: it takes what is the worst that can
// still happen and nothing less.
func (t *Desk) concedes(l gammon.Level) {
	side := match.Side(t.Resigns())
	if !slices.Contains(gammon.Levels, l) || !t.does(match.Action{Kind: match.Resigns, Side: side, Level: l}) {
		return
	}
	if gamedesk.Machine(t.Sit.Game()) == gamedesk.None {
		return
	}
	at := t.m.Board().For(side)
	if opponent.Accepts(l, at) {
		t.does(match.Action{Kind: match.Accepts})
		return
	}
	if t.does(match.Action{Kind: match.Refuses}) {
		t.Says = fmt.Sprintf("The computer refuses: it may still win a %s.", at.Risk().Name())
	}
}

// ways are the turns that can be gone back to now: the first number, with one entry for each. The computer's own are none.
func (t *Desk) ways() (turns []*match.Turn, first int) {
	if t.Sit.Game().Over() || t.Sit.Game().Paused {
		return nil, 0
	}
	return t.m.Returns()
}

func (t *Desk) returns(number int) bool {
	turns, first := t.ways()
	i := number - first
	return i >= 0 && i < len(turns) && int(turns[i].By) != gamedesk.Machine(t.Sit.Game())
}

// lastOwn is the number of the last turn a person made, 0 for none that can be gone back to.
func (t *Desk) lastOwn() int {
	turns, first := t.ways()
	for i := len(turns) - 1; i >= 0; i-- {
		if t.returns(first + i) {
			return first + i
		}
	}
	return 0
}

// asksBack asks whoever did not make a turn to agree that it is taken back. The computer always does.
func (t *Desk) asksBack(number int) {
	if !t.returns(number) {
		return
	}
	t.Shows()
	if t.back = number; gamedesk.Machine(t.Sit.Game()) != gamedesk.None {
		t.goesBack()
		return
	}
	t.Asks(gamedesk.AskBack)
}

// goesBack returns to the moment after the roll of a turn.
func (t *Desk) goesBack() {
	was := t.m.Game().Turns[t.back-1]
	if t.Saves(func() error {
		return t.Sit.Returns(was.Move+1, match.Text(match.Action{Kind: match.Returns, Turn: t.back}))
	}) {
		t.s.Laid = Laid{}
		t.Shows()
	}
}

// agreed does what was asked about.
func (t *Desk) agreed() {
	switch t.Ask {
	case gamedesk.AskResign: // answered with a level alone
	case gamedesk.AskBack:
		t.goesBack()
	case askWithdraw:
		t.does(match.Action{Kind: match.Withdraws})
	case askStop:
		t.does(match.Action{Kind: match.Stops})
	default:
		t.Does(gamedesk.Yes, 0)
	}
}

// timedOut reports whether a casual match stands because somebody's time ran out.
func (t *Desk) timedOut() bool {
	g := t.Sit.Game()
	return g.Paused && !g.Over() && t.Sit.Left(t.Sit.Turn()) == 0
}
