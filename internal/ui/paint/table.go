package paint

import (
	"image"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgammon/internal/application"
	"inkgammon/internal/ui/look"
)

// Where the board lies on its side and upright, with the lines there is room for under it.
var (
	landscape, portrait  = image.Pt(40, 60), image.Pt(45, 530)
	linesWide, linesTall = 4, 3
)

// buttonsTop is where the buttons upright begin, between what is said and the board.
const buttonsTop = 418

// table draws a match: the board with its own words under it, all else beside it, else over it and under it.
func (p *Painter) table(g *page, d *application.Desk) {
	v := d.Table()
	seat := func(g *page, r image.Rectangle, i int) {
		plate(g, r, v.Plates[i], func(r image.Rectangle) { p.art.Checker(g.Canvas, r, p.look, i == int(v.Board.Pale)) })
	}
	if v.Covered {
		p.Paused(g, v.Table, seat)
		return
	}
	if g.Wide && v.Brief != "" {
		v.Said = v.Brief
	}
	if !g.Wide && v.Steps > 0 && v.Beside != "" { // upright there is room for it under the board alone
		v.Board.Legend, v.Beside = append(v.Board.Legend, v.Beside), ""
	}
	p.board(g, look.Placed{At: gameroom.Pick(g.Wide, landscape, portrait), Scale: 1}, v.Board)
	games := v.Buttons
	if v.Steps > 0 {
		v.Buttons = nil
	}
	from, to := p.Table(g, v.Table, seat, p.Along(v.Tools...))
	switch {
	case v.Steps > 0:
		from = p.games(g, games, v.Step, from)
	case len(v.Tries) > 0:
		from = p.tries(g, d.TriedWith(), v.Tries, from)
	case len(v.Answers) > 0:
		from = p.answers(g, v.Answers, from)
	}
	if g.Wide && from > to {
		g.Cut = append(g.Cut, "the column beside the board is too full")
	}
}

// board draws the board at its full size with what is said under it. Where it is live its places answer.
func (p *Painter) board(g *page, at look.Placed, b application.Board) {
	p.art.Board(g.Canvas, at, p.look, b, p.digits)
	if b.Live {
		for _, a := range at.Areas(b) {
			g.Spot(a.Box, application.Point, a.Of)
		}
	}
	const down, step, notePx, px = 54, 52, 36, 32
	x, y := at.At.X, at.At.Y+at.Size().Y+down
	lines := gameroom.Pick(g.Wide, linesWide, linesTall)
	if b.Note != "" {
		g.Fit(b.Note, x, y, look.Width, notePx, gamepage.Label, canvas.SansBold, theme.Black, canvas.Start)
		y, lines = y+step, lines-1
	}
	if rows := p.key(g, x, y, step, px, b.Marks); rows > 0 {
		y, lines = y+rows*step, lines-rows
	}
	for i, s := range together(b.Legend, lines, func(s string) bool { return g.StyledWidth(s, gamepage.Label, canvas.Sans) <= look.Width }) {
		g.Fit(s, x, y+i*step, look.Width, px, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	}
}

// together puts sentences on so many lines, the last ones on one where they are more. What still has no room is left
// out from the end: the first says most.
func together(of []string, lines int, fits func(string) bool) []string {
	if len(of) <= lines || lines <= 0 {
		return of[:min(len(of), max(0, lines))]
	}
	tail := of[lines-1:]
	for len(tail) > 1 && !fits(strings.Join(tail, " ")) {
		tail = tail[:len(tail)-1]
	}
	return append(of[:lines-1:lines-1], strings.Join(tail, " "))
}

// key says what the marks on the board mean, in rows as wide as it. It answers how many.
func (p *Painter) key(g *page, x, y, step, px int, marks []application.Mark) (rows int) {
	const before, after = 48, 44
	var on [application.Signs]bool
	for _, m := range marks {
		on[m.Sign] = true
	}
	at := x
	for s := range application.Signs {
		if !on[s] {
			continue
		}
		w := before + g.StyledWidth(s.Says(), px, canvas.Sans)
		if rows == 0 {
			rows = 1
		} else if at+w > x+look.Width {
			at, y, rows = x, y+step, rows+1
		}
		p.sign(g, s, at, y, before, px)
		at += w + after
	}
	return rows
}

// sign draws a mark with what it means, the words beginning at a distance.
func (p *Painter) sign(g *page, s application.Sign, x, y, before, px int) {
	const in, up, r = 20, 11, 18
	look.Sign(g.Canvas, s, float64(x+in), float64(y-up), r)
	g.StyledText(s.Says(), x+before, y, px, canvas.Sans, theme.Black, canvas.Start)
}

// answers are buttons with a line under each: under one another in the column, else side by side over the board. It
// answers where they end.
func (p *Painter) answers(g *page, of []application.Answer, from int) int {
	const rise, tall, step, end, high, apart, px, less = 12, 108, 122, 14, 102, 16, 40, 38
	for i, a := range of {
		r := rect(panelX, from-rise+i*step, panelW, tall)
		if !g.Wide {
			r = gamepage.Across(rect(margin, buttonsTop-2, gameroom.Upright, high), len(of), i, apart)
		}
		g.Push(r, gamepage.Choice{Name: ink.Words{Typed: a.Label}, Under: a.Under, On: a.Strong}, gameroom.Pick(g.Wide, px, less), canvas.SansBold, a.Act, a.At)
	}
	return from - rise + len(of)*step - end
}

// tries are the turns tried, each of which shows again by a tap. It answers where they end.
func (p *Painter) tries(g *page, with string, of []application.Tried, from int) int {
	const (
		px, first, apart              = 36, 24, 40 // the words over them
		wideTall, step, tall, between = 132, 146, 124, 16
		top, thick, thin, in          = 396, 8, 3, 22
		steps, stepsPx                = 41, 36
		pips, single                  = 74, 106
	)
	if g.Wide {
		g.Say(with, panelX, from+first, panelW, px, canvas.Sans, canvas.Start)
		from += first + apart
	}
	for i, t := range of {
		r := rect(panelX, from+i*step, panelW, wideTall)
		if !g.Wide {
			r = gamepage.Across(rect(margin, top, gameroom.Upright, tall), len(of), i, between)
			if len(of) == 1 {
				r.Max.X = r.Min.X + gameroom.Upright/2
			}
		}
		g.Box(r, float64(gameroom.Pick(t.On, thick, thin)))
		x, room := r.Min.X+in, r.Dx()-2*in
		g.Fit(t.Steps, x, r.Min.Y+steps, room, stepsPx, gamepage.Label, canvas.SansBold, theme.Black, canvas.Start)
		g.Fit(t.Pips, x, r.Min.Y+pips, room, gamepage.Label, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
		g.Fit(t.Single, x, r.Min.Y+single, room, gamepage.Label, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
		g.Spot(r, application.ShowTry, i)
	}
	return from + len(of)*step
}

// games are the ways to the games before and after the one played through, which shows a step: under the arrows,
// else beside them. It answers where they end.
func (p *Painter) games(g *page, of []gamedesk.Button, step, from int) int {
	const w, tall, px, apart = 280, 96, 38, 14
	for _, b := range of {
		side := 0
		if b.At > step {
			side = 1
		}
		r := gamepage.Across(rect(panelX, from, panelW, tall), 2, side, apart)
		if !g.Wide {
			r = rect(margin+side*(gameroom.Upright-w), buttonsTop, w, tall)
		}
		g.Button(r, b.Label, false, px, b.Act, b.At)
	}
	if len(of) == 0 {
		return from
	}
	return from + tall
}
