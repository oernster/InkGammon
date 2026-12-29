// Package application is what InkGammon does, apart from any screen: the matches being played and kept, the players,
// the computer's part and what is remembered between runs. A page asks for a view and answers a tap with Do.
package application

import (
	"errors"
	"slices"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// What the app is called and says of itself.
const (
	Name  = "InkGammon"
	Motto = "Thirty checkers, two dice, one long road home."
)

// Set is what a match asks before it begins, kept with it: the points it goes to, which seat has the pale checkers
// and whose side of the board is near.
type Set struct {
	Length, Pale, Near int
}

// options are those of the rules.
func options(g Game) match.Options { return match.Options{Length: g.Set.Length, Rated: g.Rated} }

// Game is a match as it is kept: its moves are the texts of all that was done in it.
type Game = played.Game[Set]

// Colours are who has which checkers.
type Colours int

const (
	AsAbove Colours = iota
	Swapped
	ByChance
	colours // the number of them
)

// Setup is what is chosen on the page of a new game. A seat keeps its player while someone else sits there.
type Setup struct {
	Seats [2]played.Seat
	// Length is the points to win; Other is whether it is chosen apart from the usual ones.
	Length int
	Other  bool
	Colour Colours
	// Clock is whether each has a clock: so long for a point of the match with so much free in each turn.
	Clock     bool
	Each, Off time.Duration
	Rated     bool
	// Far has the computer's side of the board near.
	Far bool
}

// Look is what the board and the checkers look like, by its number in what is remembered.
type Look int

const (
	Wood Look = iota
	Plain
	HighContrast
	Looks // the number of them
)

// Laid are the steps of a turn not confirmed yet, as text, with the turn they belong to: the match, its game and
// how many turns came before.
type Laid struct {
	Match, Game, Turn int
	Steps             string
}

// State is what is remembered between runs beside the matches and the players.
type State struct {
	gamedesk.State
	Setup Setup
	Laid  Laid
	// Figures has digits on the dice.
	Figures bool
	// Replayed is whether the page of turns was opened from a match played through.
	Replayed bool
	// Length narrows a player's figures to matches of one length and is one more than it; Every for all.
	Length int
}

// Every is no one length.
const Every = 0

// lengths are those with a button of their own.
var lengths = []int{match.One, 1, 3, 5, 7, 9, 11}

// The times to choose from: for each point of a match and free in each turn.
var (
	each = []time.Duration{time.Minute, 2 * time.Minute, 3 * time.Minute, 4 * time.Minute, 5 * time.Minute, 7 * time.Minute, 10 * time.Minute}
	free = []time.Duration{5 * time.Second, 8 * time.Second, 10 * time.Second, 12 * time.Second, 15 * time.Second, 20 * time.Second, 30 * time.Second}
)

// What a new install offers.
const (
	firstLength = 5
	firstEach   = 2 * time.Minute
	firstFree   = 12 * time.Second
)

func firstSetup() Setup {
	return Setup{Seats: [2]played.Seat{{Player: 1}, {Player: 2}}, Length: firstLength, Each: firstEach, Off: firstFree}
}

// machine is whether the computer plays in one of the seats.
func (s Setup) machine() bool {
	return s.Seats[0].Who == played.Machine || s.Seats[1].Who == played.Machine
}

// rated is whether the match is to change ratings, which none against the computer does.
func (s Setup) rated() bool { return s.Rated && !s.machine() }

// clock is that of the match.
func (s Setup) clock() gameclock.Setting {
	if !s.Clock {
		return gameclock.Setting{}
	}
	return gameclock.Setting{Kind: gameclock.Free, Base: time.Duration(max(match.Shortest, s.Length)) * s.Each, Extra: s.Off}
}

func (s Setup) sound() bool {
	return s.Length >= match.One && s.Length <= match.Longest && s.Colour >= 0 && s.Colour < colours &&
		slices.Contains(each, s.Each) && slices.Contains(free, s.Off)
}

// sound puts right what was read from a file and this app could not have written.
func (t *Desk) sound() {
	if t.s.Length < Every || t.s.Length > match.Longest+1 {
		t.s.Length = Every
	}
	if s := t.s.Setup; !s.sound() || !t.SoundSeats(s.Seats[:], len(s.Seats)) {
		t.s.Setup = firstSetup()
	}
}

// What a match that was kept is refused for.
var (
	errSet   = errors.New("not a match of backgammon this app has")
	errEnded = errors.New("it did not end as its turns did")
)

// Check refuses a match that the rules could not have come to.
func Check(g Game) error {
	machines := 0
	for _, s := range g.Seats {
		if s.Who == played.Machine {
			machines++
		}
		if s.Level < 0 || s.Level >= int(opponent.Levels) {
			return errSet
		}
	}
	seat := func(n int) bool { return n == 0 || n == 1 }
	if len(g.Seats) != 2 || machines > 1 || !seat(g.Set.Pale) || !seat(g.Set.Near) {
		return errSet
	}
	m, err := match.Replay(options(g), g.Texts())
	if err != nil {
		return errors.Join(errSet, err)
	}
	want := ended(m)
	switch {
	case want != nil && (g.End == nil || *g.End != *want):
		return errEnded
	case want == nil && g.End != nil && (g.End.Reason != played.TimeUp || !seat(g.End.Winner)):
		return errEnded
	}
	return nil
}

// ended is how the rules end a match; nil while it goes on. One that was stopped has no winner and changes nothing.
func ended(m match.Match) *played.End {
	switch {
	case m.Phase() != match.Over:
		return nil
	case m.Winner() == match.None:
		return &played.End{Winner: played.Nobody, Reason: played.Agreed, Void: true}
	}
	return &played.End{Winner: int(m.Winner())}
}

// person is a seat in which someone sits.
func person(g Game) int {
	if g.Seats[0].Who == played.Machine {
		return 1
	}
	return 0
}

// reel is a match made again from what is kept of it. It goes on from the last one asked for where it can.
type reel struct {
	set   Set
	rated bool
	texts []string
	at    match.Match
}

func (r *reel) of(g Game) match.Match {
	same := r.texts != nil && r.set == g.Set && r.rated == g.Rated && len(r.texts) <= len(g.Moves)
	for i := 0; same && i < len(r.texts); i++ {
		same = r.texts[i] == g.Moves[i].Text
	}
	texts := g.Texts()
	if !same {
		r.at, _ = match.Replay(options(g), texts) // a kept match is a sound one
	} else {
		for _, text := range texts[len(r.texts):] {
			a, _ := match.Read(text)
			r.at, _ = r.at.Play(a)
		}
	}
	r.set, r.rated, r.texts = g.Set, g.Rated, texts
	return r.at
}

// turn is the seat that has to do something. Where either may it is someone's, never the computer's.
func (r *reel) turn(g Game) int {
	if s := r.of(g).Acts(); s != match.None {
		return int(s)
	}
	return person(g)
}

// still is whether no clock runs: before the opening roll and between games.
func (r *reel) still(g Game) bool {
	return r.of(g).Acts() == match.None
}
