// Package shot is a sample of every page: what the tests lay out and what the pictures of the README show. Its
// names are nobody's.
package shot

import (
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	byhand "remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/gameroom/shots"

	"inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/opponent"
)

// Sample is a page with a desk that shows it.
type Sample = shots.Shot[*application.Desk]

type taps = []tap.Tap

// Which of the lengths are matches to three and to five.
const toThree, toFive = 2, 3

var (
	// written is a name by hand.
	written = byhand.ByHand("player three")

	two     = taps{tap.On(gamedesk.SeatNamed, 1), tap.On(application.SetLength, toFive), tap.On(application.SetKind, 0)}
	counted = append(two[:2:2], tap.On(application.SetKind, 1))
	single  = append(taps{tap.On(gamedesk.SeatGuest, 1)}, tap.On(application.SetLength, 0), tap.On(application.SetKind, 0))
)

// against is a match to five against a level of the computer.
func against(l opponent.Level) taps {
	return taps{tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)+int(l)), tap.On(application.SetLength, toFive), tap.On(application.SetKind, 0)}
}

func who(seat, player int) taps {
	return taps{tap.On(gamedesk.SeatAnother, seat), tap.On(gamedesk.OpenPlayer, player)}
}

func starts(k *sample.Kit, of ...taps) *sample.Kit {
	var all taps
	for _, t := range of {
		all = append(all, t...)
	}
	k.Chooses(all...)
	return k
}

func does(k *sample.Kit, of ...tap.Tap) *sample.Kit {
	k.Does(of...)
	return k
}

// plays makes the first so many turns of a game, all of them for 0. The computer is told what it plays.
func plays(k *sample.Kit, game string, turns int) *sample.Kit {
	for i, t := range strings.Split(game, "; ") {
		roll, steps, _ := strings.Cut(t, " ")
		one, other := int(roll[0]-'0'), int(roll[1]-'0')
		if i == 0 && one == other && steps == "" { // the same number twice, thrown again at once
			k.Next = append(k.Next, one, other)
			continue
		}
		if j, ok := k.Job(); ok && j.Asks != application.Turns {
			k.Next = append(k.Next, one, other)
			k.Took(j, application.Decision{}, nil)
		} else {
			k.Rolls(one, other)
		}
		if j, ok := k.Job(); ok {
			made, _ := gammon.Read(steps)
			k.Took(j, application.Decision{Steps: made}, nil)
		} else {
			k.Moves(steps)
		}
		if turns--; turns == 0 {
			break
		}
	}
	return k
}

// gives has a side lose a game at a level: Player 1 is the first.
func gives(k *sample.Kit, loser int, level gammon.Level) *sample.Kit {
	// Whoever is to move resigns, so the opening roll says who that is.
	k.Rolls([]int{6, 1}[loser], []int{1, 6}[loser])
	return does(k, tap.On(gamedesk.Resign, 0), tap.On(application.Concede, int(level)), tap.On(application.Accept, 0))
}

// other is a game with the two sides changed: only its first roll says who is who.
func other(game string) string {
	throws := strings.Split(game, "; ")
	i := 0
	for throws[i][0] == throws[i][1] {
		i++
	}
	throws[i] = throws[i][1:2] + throws[i][:1] + throws[i][2:]
	return strings.Join(throws, "; ")
}

func next(k *sample.Kit) *sample.Kit { return does(k, tap.On(application.NextGame, 0)) }

// third is a match to five in its third game, which Player 1 leads by 2 to 1.
func third() *sample.Kit {
	k := starts(sample.New(), two)
	next(gives(k, 1, gammon.Gammon))
	return next(gives(k, 0, gammon.Single))
}

// midway is that game with Player 1 to roll and thrown the same with the next roll.
func midway() *sample.Kit { return plays(third(), long, longUntil) }

func thrown() *sample.Kit {
	k := midway()
	k.Rolls(6, 3)
	return k
}

// ended is that match played to its end, 6 to 3.
func ended() *sample.Kit {
	k := next(plays(third(), long, 0))
	next(gives(k, 0, gammon.Single))
	next(gives(k, 0, gammon.Single))
	first, others, _ := strings.Cut(race, "; ")
	plays(k, first, 0)
	does(k, tap.On(application.Double, 0), tap.On(application.Take, 0))
	return plays(k, others, 0)
}

// added is a kit with a third player, whose name is by hand.
func added() *sample.Kit {
	k := sample.New()
	does(k, tap.On(gamedesk.AddPlayer, 0))
	k.Named(written)
	return does(k, tap.On(gamedesk.KeepName, 0))
}

// Kept is a kit with matches of every kind behind it, the last an unfinished one.
func Kept() *sample.Kit {
	k := added()
	games := map[string]string{"11": race, "12": long, "21": other(race), "22": other(long)}
	won := func(points string, of ...taps) { // game by game who won it, 1 or 2, with its points
		starts(k, of...)
		for i, p := range strings.Fields(points) {
			if i > 0 {
				next(k)
			}
			plays(k, games[p], 0)
		}
	}
	short := taps{tap.On(application.SetLength, toThree)}
	won("11 22 11 21 11 12", counted)
	won("11 22 21 11 22", counted, who(0, 1), who(1, 2))
	won("12 11", against(opponent.Beginner), short, who(0, 1))
	won("11 21 11 22 12 21 12", counted, who(0, 1), who(1, 3))
	won("12 21 11", counted, short, who(0, 3), who(1, 2))
	won("22 12 21 22", against(opponent.Expert), who(0, 1))
	won("12 12 11", counted, who(0, 1), who(1, 2))
	plays(starts(k, single, who(0, 2)), race, 12)
	plays(starts(k, against(opponent.Advanced), who(0, 1)), offered, 8)
	starts(k, two, who(0, 1), who(1, 2))
	next(gives(k, 1, gammon.Gammon))
	next(gives(k, 0, gammon.Single))
	return plays(k, long, longUntil)
}

// All are the pages in the order they were drawn in.
func All() []Sample {
	const plain, contrast = int(application.Plain), int(application.HighContrast)
	at := func(k *sample.Kit, of ...tap.Tap) *application.Desk { return does(k, of...).Desk }
	set := func(of ...tap.Tap) *application.Desk {
		return at(sample.New(), append(taps{tap.On(gamedesk.GoNew, 0)}, of...)...)
	}
	name := func() *sample.Kit { return does(sample.New(), tap.On(gamedesk.AddPlayer, 0)) }
	hand, keys := name(), name()
	hand.Named(written)
	keys.Do(gamedesk.TypeName, 0)
	keys.Named(ink.Words{Typed: "Player 3"})

	opening := starts(sample.New(), two)
	opening.Rolls(5, 3)
	clocks := func() *sample.Kit {
		k := starts(does(sample.New(), tap.On(gamedesk.SetLook, plain)), counted, taps{tap.On(application.SetClock, 1)})
		for i, t := range strings.Split(offered, "; ")[:7] {
			k.Passes([]time.Duration{45400 * time.Millisecond, 30400 * time.Millisecond}[i%2])
			plays(k, t, 0)
		}
		k.Rolls(3, 1)
		return k
	}
	tries := func() *application.Desk {
		k := does(thrown(), tap.On(gamedesk.TryMove, 0))
		for _, t := range []string{"11/5 11/8", "11/5 8/5", "8/2 11/8"} {
			k.Steps(t)
			k.Do(application.StartAgain, 0)
		}
		return at(k, tap.On(application.ShowTry, 0))
	}
	computer := starts(sample.New(), against(opponent.Intermediate))
	plays(computer, offered, 7)
	j, _ := computer.Job()
	computer.Next = []int{3, 1}
	computer.Took(j, application.Decision{}, nil)
	replay := func() *application.Desk {
		const before = 2 + 2 + longUntil + 6 // the steps of the two games before with those of this one
		k := ended()
		return at(k, tap.On(gamedesk.GoHome, 0), tap.On(gamedesk.OpenGame, k.Last().ID), tap.On(gamedesk.Step, before))
	}
	crawfords := next(plays(third(), long, 0))
	out := []Sample{
		{Name: "front", Desk: at(Kept(), tap.On(gamedesk.GoHome, 0))},
		{Name: "new-game", Desk: set(tap.On(application.SetClock, 1))},
		{Name: "new-computer", Desk: set(tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels+opponent.Intermediate)))},
		{Name: "opening", Desk: opening.Desk},
		{Name: "roll", Desk: midway().Desk},
		{Name: "choose", Desk: at(thrown(), tap.On(application.Point, 8))},
		{Name: "steps", Desk: made(thrown(), "11/5 11/8").Desk},
	}
	out = append(out, found(contrast)...)
	out = append(out,
		Sample{Name: "double", Desk: at(plays(starts(sample.New(), two), offered, 10), tap.On(application.Double, 0))},
		Sample{Name: "clocks", Desk: clocks().Desk},
		Sample{Name: "gammon", Desk: plays(third(), long, 0).Desk},
		Sample{Name: "crawford", Desk: plays(crawfords, crawford, 0).Desk},
		Sample{Name: "match", Desk: ended().Desk},
		Sample{Name: "agree", Desk: at(midway(), tap.On(application.GoTurns, 0), tap.On(application.BackTo, longUntil-3))},
		Sample{Name: "trying", Desk: tries()},
		Sample{Name: "computer", Desk: computer.Desk},
		Sample{Name: "resign", Desk: at(midway(), tap.On(gamedesk.Resign, 0))},
		Sample{Name: "saved", Desk: at(Kept(), tap.On(gamedesk.GoGames, 0))},
		Sample{Name: "turns", Desk: at(midway(), tap.On(application.GoTurns, 0))},
		Sample{Name: "replay", Desk: replay()},
		Sample{Name: "players", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0))},
		Sample{Name: "player", Desk: at(Kept(), tap.On(gamedesk.GoPlayers, 0), tap.On(gamedesk.OpenPlayer, 1))},
		Sample{Name: "looks", Desk: at(sample.New(), tap.On(gamedesk.GoLooks, 0))})
	for i := range 8 {
		out = append(out, Sample{Name: "how-" + string(rune('1'+i)), Desk: at(sample.New(), tap.On(gamedesk.GoHow, 0), tap.On(gamedesk.Turn, i))})
	}
	return append(out,
		Sample{Name: "front-first", Desk: sample.New().Desk},
		Sample{Name: "new-refused", Desk: set(tap.On(gamedesk.SeatGuest, 1), tap.On(application.OtherLength, 0), tap.On(application.SetClock, 1), tap.On(application.SetKind, 1))},
		Sample{Name: "paused", Desk: at(clocks(), tap.On(gamedesk.Pause, 0))},
		Sample{Name: "resigned", Desk: at(midway(), tap.On(gamedesk.Resign, 0), tap.On(application.Concede, int(gammon.Gammon)))},
		Sample{Name: "figures", Desk: at(does(thrown(), tap.On(application.SetFigures, 1)), tap.On(gamedesk.SetLook, contrast))},
		Sample{Name: "menu", Desk: midway().Desk, Menu: true},
		Sample{Name: "name", Desk: hand.Desk},
		Sample{Name: "name-typed", Desk: keys.Desk})
}

// found are the turns seldom seen, each in a game that comes to it.
func found(contrast int) []Sample {
	second := func(loser int, level gammon.Level) *sample.Kit {
		return next(gives(starts(sample.New(), two), loser, level))
	}
	rolled := func(k *sample.Kit, one, other int, of ...tap.Tap) *application.Desk {
		k.Rolls(one, other)
		return does(k, of...).Desk
	}
	// The cube is offered at the third turn, the first of Player 1's.
	first, others, _ := strings.Cut(bearing, "; ")
	off := plays(next(gives(second(0, gammon.Single), 0, gammon.Single)), first, 0)
	plays(does(off, tap.On(application.Double, 0), tap.On(application.Take, 0)), others, 0)
	crowd := does(plays(second(1, gammon.Gammon), crowded, 0), tap.On(gamedesk.SetLook, contrast))
	return []Sample{
		{Name: "why-not", Desk: rolled(plays(starts(sample.New(), single), refused, 0), 6, 5, tap.On(application.Point, gammon.Home))},
		{Name: "no-step", Desk: rolled(plays(starts(sample.New(), single), closed, 0), 4, 2)},
		{Name: "bar", Desk: rolled(plays(second(1, gammon.Gammon), enters, 0), 5, 2)},
		{Name: "many", Desk: rolled(crowd, 5, 2, tap.On(application.Point, 8))},
		{Name: "bearing-off", Desk: rolled(off, 6, 4, tap.On(application.Point, gammon.Home))},
	}
}

// made is a kit with steps of a turn made that is not ended.
func made(k *sample.Kit, steps string) *sample.Kit {
	k.Steps(steps)
	return k
}
