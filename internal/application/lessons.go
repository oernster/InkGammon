package application

import (
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

// Lesson is a page of how to play: a board with what it shows. Road has the way home drawn over it.
type Lesson struct {
	Title, Says, Under string
	Board              Board
	Road               bool
}

// lesson is one as it is written: the checkers of both sides, the roll and the checker picked up, if any.
type lesson struct {
	title, says, under string
	own, other, roll   string
	picked             int
	road, cube         bool
}

const allFifteen = "24x2 13x5 8x3 6x5"

var told = []lesson{
	{title: "The start", own: allFifteen, other: allFifteen,
		says:  "Each player has fifteen checkers, set out like this. Whoever first brings all fifteen home and off the board wins.",
		under: "The 24 triangles are called points. Each player counts them from their own side: 1 is deepest at home. The strip in the middle is the bar."},
	{title: "The way home", own: allFifteen, other: allFifteen, road: true,
		says:  "Your checkers go round the board, from your 24 point down to your 1 point. The other player goes the opposite way.",
		under: "Roll two dice. Move one checker by one number, then the same or another by the other. A double, such as 4-4, is played four times. Pips are the points a side still has to go, 167 at the start."},
	{title: "Closed points and hitting", own: "10x1 6x2", other: "24x2 20x1", roll: "5-2", picked: 10,
		says:  "A point with two or more checkers of the other side is closed to you. One checker alone may be hit: it goes to the bar.",
		under: "With 5-2 the checker on 10 can go to 8 or hit on 5."},
	{title: "Entering", own: "bar1 13x2 6x5", other: "24x2 13x5 6x3", roll: "6-4", picked: gammon.Bar,
		says:  "A checker on the bar has to come in again first, in the other player's home board. Until then nothing else of yours may move.",
		under: "With 6-4 this one enters on 21 by the 4 and may go on to 15 by the 6. By the 6 it cannot enter: 19 is closed."},
	{title: "Both numbers", own: "24x1 13x1", other: "22x2 16x2 5x2", roll: "6-4",
		says:  "If both numbers can be played, both have to be. If only one of them can, it has to be the larger.",
		under: "With 6-4 only the checker on 24 may begin: 24 to 18, then 18 to 14. After 13 to 7 the 4 could not be played."},
	{title: "Bearing off", own: "6x2 4x2 1x1", other: "1x2", roll: "6-4", picked: gammon.Home,
		says:  "Once all your checkers are in your home board, points 1 to 6, you take them off: a 6 from point 6 and so on.",
		under: "A number larger than your highest point takes one from that point. With 6-4 the checker on 6 can go off."},
	{title: "Gammon and backgammon", own: "", other: "6x14 19x1",
		says:  "A win counts 1. It is a gammon and counts 2 if the loser has borne off no checker.",
		under: "It is a backgammon and counts 3 if the loser also has a checker on the bar or in the winner's home board, as here on point 6. The 14 tells how many stand there."},
	{title: "The cube", own: "13x3 8x3 6x4 5x3 4x2", other: "24x1 13x4 8x3 6x5 5x2", cube: true,
		says:  "Before rolling you may offer to double what the game counts. The other either takes it and owns the cube or passes and loses the value before.",
		under: "Taken once, it shows 2. Only its owner may double next. In a match the first game after somebody is one point from winning has no cube: the Crawford game."},
}

// Lesson is the page of how to play that shows, which of them it is and how many there are.
func (t *Desk) Lesson() (l Lesson, page, pages int) {
	of := told[t.S.Told]
	return of.shown(), t.S.Told, len(told)
}

func (of lesson) shown() Lesson {
	at, _ := gammon.Set(of.own, of.other)
	b := Board{At: match.Board{at.Own, at.Other}, Pale: match.Second}
	if of.cube {
		b.HasCube, b.Cube = true, match.Cube{Value: 2, Owner: match.Second}
	}
	if of.roll != "" {
		roll, _ := gammon.ReadRoll(of.roll)
		turn := gammon.Begin(at, roll)
		b.Dice = thrown(roll, turn.Left(), match.First)
		if of.picked > 0 {
			b.Marks = goes(turn, match.First, of.picked)
		} else {
			b.Marks = movable(turn, match.First, 0)
		}
	}
	return Lesson{Title: of.title, Says: of.says, Under: of.under, Board: b, Road: of.road}
}

// Sample is the board the looks are shown with.
func Sample() Board {
	at, _ := gammon.Set("23x1 21x1 13x3 7x2 6x3 3x2 2x3", "bar1 24x3 13x3 8x3 6x5")
	return Board{At: match.Board{at.Own, at.Other}, Pale: match.Second, HasCube: true, Cube: match.Cube{Value: 1, Owner: match.None}, Dice: []Die{{Value: 5}, {Value: 2}}}
}
