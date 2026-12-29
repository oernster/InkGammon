package application

import (
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/match"
)

// sets answers a tap on the page of a new game.
func (t *Desk) sets(a gamedesk.Act, at int) {
	s := &t.s.Setup
	switch a {
	case SetLength:
		s.Length, s.Other = lengths[at], false
	case OtherLength:
		s.Length, s.Other = max(match.Shortest, s.Length), true
	case SetPoints:
		s.Length = min(max(match.Shortest, s.Length+2*at-1), match.Longest)
	case SetColours:
		s.Colour = Colours(at)
	case SetClock:
		s.Clock = at == 1
	case SetEach:
		s.Each = gameclock.Step(each, s.Each, at == 1)
	case SetFree:
		s.Off = gameclock.Step(free, s.Off, at == 1)
	case SetKind:
		s.Rated = at == 1
	case SetFar:
		s.Far = at == 1
	case gamedesk.Start:
		if s.stands() != "" {
			return
		}
		g := Game{Start: played.Start[Set]{
			Set: Set{Length: s.Length, Pale: 1}, Seats: gamedesk.Taken(s.Seats[:]), Clock: s.clock(), Rated: s.rated(),
		}}
		switch s.Colour {
		case Swapped:
			g.Set.Pale = 0
		case ByChance:
			g.Set.Pale = int(t.Seed() % 2)
		}
		if g.Set.Near = person(g); s.machine() && s.Far {
			g.Set.Near = 1 - g.Set.Near
		}
		t.Begins(g)
	}
}

// stands is why no match can start from what is chosen; empty where one can.
func (s Setup) stands() string { return gamedesk.Unfit(s.Seats[:], s.rated()) }

// SetupView is the page of a new game.
type SetupView struct {
	Seats            [2]gamedesk.SeatView
	Lengths, Colours []gamedesk.Choice
	Points           gamedesk.Dial // without a value where a usual length is chosen
	Clocks           []gamedesk.Choice
	Each, Free       gamedesk.Dial // without a value where there is no clock
	Kinds            []gamedesk.Choice
	Board            string // of the last row
	Boards           []gamedesk.Choice
	BoardAct         gamedesk.Act
	Stands           string
}

// What the two sides have.
var marked = [2]string{"Dark, with a ring", "Pale, with a dot"}

// Setup is the page of a new game as it stands.
func (t *Desk) Setup() SetupView {
	s := t.s.Setup
	v := SetupView{Stands: s.stands()}
	for i := range s.Seats {
		v.Seats[i] = t.SeatView(i, marked[i], false)
	}
	at := slices.Index(lengths, s.Length)
	if s.Other {
		at = len(lengths)
		v.Points = gamedesk.Dial{Value: number(s.Length), Down: s.Length > match.Shortest, Up: s.Length < match.Longest}
	}
	names := []string{"One game"}
	for _, n := range lengths[1:] {
		names = append(names, number(n))
	}
	v.Lengths = gamedesk.Choices(at, append(names, "Other")...)
	v.Colours = gamedesk.Choices(int(s.Colour), "As above", "Swap them", "By chance")
	on := func(second bool, one, two string) []gamedesk.Choice {
		if second {
			return gamedesk.Choices(1, one, two)
		}
		return gamedesk.Choices(0, one, two)
	}
	v.Clocks = on(s.Clock, "None", "Each has a clock")
	if s.Clock {
		v.Each, v.Free = gamedesk.Dialled(each, s.Each), gamedesk.Dialled(free, s.Off)
	}
	if s.machine() {
		v.Kinds = gamedesk.Choices(0, "Casual")
		v.Kinds[0].Under = "rated matches are for two people"
		v.Board, v.BoardAct = "The board", SetFar
		v.Boards = on(s.Far, "My side is near", "The computer's side is near")
		return v
	}
	v.Kinds = on(s.Rated, "Casual", "Rated")
	v.Kinds[0].Under, v.Kinds[1].Under = "turns can be taken back or tried", "neither of these"
	v.Board, v.BoardAct = "Two people at one tablet", gamedesk.SetTurning
	v.Boards = on(t.S.Turning, "The board stays as it is", "The board turns to whoever moves")
	return v
}

// LookView is what one of the three is called and made of.
type LookView struct {
	Look       Look
	Name, What string
}

var looks = [Looks]struct{ name, what string }{
	{"Wood", "Mahogany and maple, checkers of dark and pale wood"},
	{"Plain", "Cream and green, checkers of black and white"},
	{"Colour", "Cyan and white, checkers of blue and yellow"},
}

// Looks is the page of looks: the three, what the dice have on them and the board they are shown with.
func (t *Desk) Looks() (of []LookView, dice []gamedesk.Choice) {
	for i, l := range looks {
		of = append(of, LookView{Look(i), l.name, l.what})
	}
	at := 0
	if t.s.Figures {
		at = 1
	}
	dice = gamedesk.Choices(at, "Spots", "Figures")
	dice[0].Under, dice[1].Under = "as on real dice", "a 5 is written 5"
	return of, dice
}
