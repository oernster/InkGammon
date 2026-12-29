package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/ui/look"
)

// front is the first page: the match to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, d *application.Desk) {
	v := d.Front()
	act, title := gamedesk.GoNew, "New game"
	b, says := sampled(gammon.Start().Own, gammon.Start().Own), [][]ink.Words{{{Typed: "Two people or the computer"}}}
	if v.Open != nil {
		act, title = gamedesk.GoOn, "Continue"
		b, says = d.Shown(v.Open.Game), [][]ink.Words{v.Open.Who}
		for _, s := range append(v.Turn, v.More) {
			if s != "" {
				says = append(says, []ink.Words{{Typed: s}})
			}
		}
	}
	r := p.Front(g, act, gameroom.Tiles(v,
		gameroom.Tile{Under: "two people or the computer", Mark: p.newMark}, gameroom.Tile{Name: "Saved games", Mark: p.gamesMark}, gameroom.Tile{Mark: p.playersMark},
		gameroom.Tile{Name: "Looks", Under: "3 looks", Mark: p.looksMark}, gameroom.Tile{Under: "8 short pages", Mark: p.howMark}))
	gameroom.Panel(g, r, title, func(r image.Rectangle) { p.small(g, look.Within(r), b) }, says...)
}

// sampled is a board of both sides' checkers.
func sampled(own, other gammon.Checkers) application.Board {
	return application.Board{At: match.Board{own, other}, Pale: match.Second}
}

// The pictures over the names on the front page, each in a place of its own.

func (p *Painter) newMark(g *page, r image.Rectangle) {
	const things, apart, less = 4, 40, 0.06
	k := min(r.Dy(), (r.Dx()-apart*(things-1))/things)
	left := r.Min.X + (r.Dx()-things*k-apart*(things-1))/2
	in := int(less * float64(k))
	for i := range things {
		at := rect(left+i*(k+apart), r.Min.Y+(r.Dy()-k)/2, k, k)
		switch i {
		case 0, things - 1:
			p.checker(g, match.Side(i/(things-1)))(at)
		default:
			p.art.Die(g.Canvas, at.Inset(in), p.look, application.Die{Value: []int{5, 3}[i-1]}, p.digits)
		}
	}
}

// kept are the boards that stand for saved games.
var kept = [][2]string{
	{"24x1 21x1 13x4 8x4 6x5", "24x2 13x5 8x2 7x1 6x5"},
	{"10x1 8x2 6x5 5x3 4x2 3x2", "24x1 20x2 13x3 8x3 6x4 5x2"},
	{"", "13x2 8x1 6x4 5x3 4x2 3x1 2x1"},
}

func (p *Painter) gamesMark(g *page, r image.Rectangle) {
	const apart = 16
	for i, of := range kept {
		at, _ := gammon.Set(of[0], of[1])
		p.small(g, look.Within(gamepage.Across(r, len(kept), i, apart)), sampled(at.Own, at.Other))
	}
}

func (p *Painter) playersMark(g *page, r image.Rectangle) {
	gameroom.PlayersMark(g, r, func(i int, at image.Rectangle) { p.checker(g, match.Side(i))(at) })
}

func (p *Painter) looksMark(g *page, r image.Rectangle) {
	gameroom.InRow(r, int(application.Looks), func(i int, at image.Rectangle) {
		p.art.Checker(g.Canvas, at, application.Look(i), i%2 == 1)
	})
}

// howMark is a checker on its way from one point to another.
func (p *Painter) howMark(g *page, r image.Rectangle) {
	const most = 200
	k := float64(min(r.Dy(), most))
	m, y := float64(r.Min.X+r.Max.X)/2, float64(r.Max.Y)
	for _, side := range []float64{-1, 1} {
		at, col := m+side*k*.6, theme.Red
		if side > 0 {
			col = theme.Orange
		}
		g.Polygon([][2]float64{{at - k*.3, y}, {at + k*.3, y}, {at, y - k}}, col)
		c := int(k * .4)
		p.checker(g, match.First)(rect(int(at)-c/2, int(y-k*.42), c, c))
	}
	line := y - k*.3
	g.Line(m+k*.42, line, m-k*.22, line, 9, theme.Black)
	g.Polygon([][2]float64{{m - k*.36, line}, {m - k*.2, line - k*.12}, {m - k*.2, line + k*.12}}, theme.Black)
}
