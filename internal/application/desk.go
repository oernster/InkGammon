package application

import (
	"strconv"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// What a tap asks for besides what it asks for in every game's app.
const (
	Point gamedesk.Act = gamedesk.Own + iota // counted by whoever moves, the bar and the tray too
	StepBack
	StartAgain
	PlayIt
	ShowTry // one of those tried

	Roll
	Double
	Done // with the turn
	Take
	Pass
	Concede // a game at a level
	Accept
	Refuse
	NextGame
	TimeWins
	Untimed

	GoTurns
	LeaveTurns
	BackTo // a turn
	Withdraw
	Stop

	SetLength
	OtherLength
	SetPoints // 1 up, 0 down
	SetColours
	SetClock
	SetEach // the same
	SetFree // the same
	SetKind
	SetFar
	SetFigures
	NarrowLength
)

// TurnsPage lists the turns of a game with their rolls.
const TurnsPage = gamedesk.OwnPage

// Questions of this app.
const (
	askStop gamedesk.Ask = gamedesk.OwnAsk + iota
	askWithdraw
)

// Dice throws one die: a number from 1 to 6. Nothing else here can make a number of a match.
type Dice func() int

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	*gamedesk.Desk[Set]
	state Keeper
	log   logging.Logger
	s     State
	die   Dice
	reel  reel
	m     match.Match
	sums  map[int]sum
	// turn is the one being made and chosen the place of the checker picked up, None for none. drawn are dice
	// thrown that could not be written down.
	turn   gammon.Turn
	chosen int
	drawn  drawn
	back   int // the turn asked back to
	try    try
}

// drawn are two dice with the match they were thrown for and how much had been done in it.
type drawn struct {
	match, moves int
	dice         [2]int
}

// Open is the app as it was left.
func Open(d gamedesk.Deps[Set], state Keeper, die Dice) *Desk {
	t := &Desk{state: state, log: d.Log, die: die, chosen: gamedesk.None, sums: map[int]sum{}}
	s, err := state.Read()
	t.s = s
	t.Desk = gamedesk.Open(t.made(), d, t, &t.s.State)
	t.sound()
	t.Settle(err)
	if t.S.Page == TurnsPage {
		t.turnsAgain()
	}
	return t
}

// turnsAgain opens the page of turns that was showing, with the match it belongs to.
func (t *Desk) turnsAgain() {
	g, ok := t.Book.Game(t.S.Game)
	if !ok {
		t.S.Page = gamedesk.Front
		return
	}
	step := max(0, t.S.Step)
	t.Opens(g)
	t.S.Page, t.S.Step, t.s.Replayed = TurnsPage, min(step, t.S.Step), t.s.Replayed && g.Over()
}

// made is how the app is made up of what is shared.
func (t *Desk) made() gamedesk.Set[Set] {
	var levels []gamedesk.Level
	for l := range opponent.Levels {
		levels = append(levels, gamedesk.Level{Name: l.Name()})
	}
	return gamedesk.Set[Set]{
		Name: Name, Noun: "match", Pages: int(TurnsPage) + 1, Looks: int(Looks), Lessons: len(told),
		Rules: sitting.Rules[Set]{
			Turn: t.reel.turn, Still: t.reel.still, Late: late,
			Watch: sitting.Watch{Pace: time.Minute, Hurry: 10 * time.Second, Little: time.Minute},
		},
		Levels: levels, Narrowings: narrowings(),
		Kin:  func(_, _ Game) bool { return true },
		Pool: func(Game) bool { return true }, PoolName: "Local rating",
		Steps: func(g Game) int { return len(moments(t.reel.of(g))) - 1 },
		Row:   t.row, Someone: someone,
	}
}

// late is what comes of time that ran out: a rated match is lost by it, a casual one stands until both have said
// how it goes on.
func late(g Game, seat int) *played.End {
	if !g.Rated {
		return nil
	}
	return &played.End{Winner: 1 - seat, Reason: played.TimeUp}
}

// Seats, Remember, Opened, Side and About are what the shared desk asks of this app.
func (t *Desk) Seats() []played.Seat { return t.s.Setup.Seats[:] }
func (t *Desk) Remember() error      { return t.state.Write(t.s) }

func (t *Desk) Side(at int) string {
	pale := 1
	if t.Sit != nil {
		pale = t.Sit.Game().Set.Pale
	}
	if at == pale {
		return "Pale"
	}
	return "Dark"
}

func (t *Desk) Opened() {
	t.m = t.reel.of(t.Sit.Game())
	t.turn, t.chosen, t.try = gammon.Turn{}, gamedesk.None, try{}
	if t.m.Phase() != match.Rolled {
		return
	}
	t.turn = t.m.Begins()
	if l := t.s.Laid; l.Steps != "" && l == t.laid(l.Steps) {
		if steps, err := gammon.Read(l.Steps); err == nil {
			t.turn, _ = t.turn.Follow(steps)
		}
	}
	t.picks()
}

// laid are steps of the turn that is being made.
func (t *Desk) laid(steps string) Laid {
	return Laid{Match: t.Sit.Game().ID, Game: len(t.m.Games()), Turn: len(t.m.Game().Turns), Steps: steps}
}

// Look is the look in use and Figures whether the dice have digits.
func (t *Desk) Look() Look    { return Look(t.S.Look) }
func (t *Desk) Figures() bool { return t.s.Figures }

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a gamedesk.Act, at int) {
	t.Touched()
	switch a {
	case Point, StepBack, StartAgain, PlayIt, ShowTry:
		if t.Sit != nil {
			t.steps(a, at)
		}
		return // what is remembered of steps is written before they show
	case gamedesk.TakeBack, gamedesk.TryMove, gamedesk.PlayTried, gamedesk.Rematch, gamedesk.Yes,
		Roll, Double, Done, Take, Pass, Concede, Accept, Refuse, NextGame, TimeWins, Untimed,
		GoTurns, LeaveTurns, BackTo, Withdraw, Stop:
		if t.Sit != nil {
			t.plays(a, at)
		}
	case NarrowLength:
		t.s.Length = t.nextLength()
	case SetFigures:
		t.s.Figures = at == 1
	case gamedesk.Start, SetLength, OtherLength, SetPoints, SetColours, SetClock, SetEach, SetFree, SetKind, SetFar:
		t.sets(a, at)
	default:
		t.Does(a, at)
	}
	t.Keep()
}

// Extras are the acts of a match's own in the corner menu, with their labels.
func (t *Desk) Extras() (acts []gamedesk.Act, labels []string) {
	acts, labels = t.Desk.Extras()
	if len(acts) == 0 {
		return acts, labels
	}
	if t.m.Can(match.Withdraws) && gamedesk.Machine(t.Sit.Game()) == gamedesk.None {
		acts, labels = append(acts, Withdraw), append(labels, "Take the double back")
	}
	return append(acts, Stop), append(labels, "Stop this match")
}

// points is a number of points in words.
func points(n int) string { return gamedesk.Many(n, "point") }

// among joins words as a sentence lists them.
func among(of []string) (s string) {
	for i, w := range of {
		switch {
		case i == 0:
		case i == len(of)-1:
			s += " and "
		default:
			s += ", "
		}
		s += w
	}
	return s
}

func number(n int) string { return strconv.Itoa(n) }
