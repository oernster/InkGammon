package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/ui/look"
)

// Sizes on the page of a new game.
const (
	setupTop = 160
	tallH    = 120 // of buttons with a second line
	dialsH   = 100 // what a row of dials takes
	dialDown = 168 // from the top of the row they belong to
)

// setup is the page of a new game.
func (p *Painter) setup(g *page, v application.SetupView) {
	const note, strength = 50, "All four have the same dice as you. Strength is approximate."
	g.Titled("New game", application.Name, p.Mark)
	x, w := margin, g.W-2*margin
	col := gameroom.Pick(g.Wide, (w-margin)/2, w)
	b := gameroom.Pick(g.Wide, x+col+margin, x)
	air := 26
	if g.Wide || v.Seats[0].Levels != nil || v.Seats[1].Levels != nil || v.Each.Value != "" {
		air = 0
	}
	who := func(x, y, seat int) int {
		return y + air + gameroom.Who(g, image.Pt(x, y), col, v.Seats[seat], seat, strength, p.checker(g, match.Side(seat)))
	}
	// Two rows beside each other begin together; upright one follows the other.
	beside := func(l, r int) (int, int) {
		if g.Wide {
			return max(l, r), max(l, r)
		}
		return r, r
	}
	l := who(x, setupTop, 0)
	r := who(b, gameroom.Pick(g.Wide, setupTop, l), 1)
	l, _ = beside(l, r)
	l += gameroom.Pick(g.Wide, 20, 0)
	r = l
	l = p.lengths(g, v, x, l, col) + air
	r = gameroom.Pick(g.Wide, r, l)
	gameroom.Choose(g, rect(b, r, col, gameroom.RowTall), "Colours", v.Colours, 38, application.SetColours, 0)
	r += gameroom.RowStep
	g.Say("The dice decide who starts, not the colour.", b, r+14, col, 32, canvas.Sans, canvas.Start)
	l, _ = beside(l, r+note+air)
	l += gameroom.Pick(g.Wide, 10, 0)
	r = l
	l = p.clock(g, v, x, l, col) + air
	r = gameroom.Pick(g.Wide, r, l)
	gameroom.Choose(g, rect(b, r, col, tallH), "Kind of match", v.Kinds, 40, application.SetKind, 0)
	l, _ = beside(l, r+gameroom.RowStep+tallH-gameroom.RowTall+air)
	gameroom.Choose(g, rect(x, l, w, gameroom.RowTall), v.Board, v.Boards, 36, v.BoardAct, 0)
	if v.Stands != "" {
		gameroom.Stands(g, v.Stands)
	} else {
		gameroom.Start(g, "Start", gamedesk.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// lengths chooses how many points win the match. It answers where the next row may begin.
func (p *Painter) lengths(g *page, v application.SetupView, x, y, col int) int {
	const one, other, apart, px = 196, 132, 10, 34
	const dial, air, down, words = 350, 18, 56, 36 // more room for its words than a dial leaves
	gameroom.Label(g, x, y, col, "Points to win the match")
	row := rect(x, y+gameroom.RowDown, col, gameroom.RowTall)
	r := row
	r.Max.X = r.Min.X + one
	rest := row
	rest.Min.X = r.Max.X + apart
	last := len(v.Lengths) - 1
	word := gamepage.Across(rest, last, last-1, apart)
	word.Min.X = min(word.Min.X, word.Max.X-other)
	rest.Max.X = word.Min.X - apart
	for i, c := range v.Lengths {
		act := application.SetLength
		if i > 0 {
			r = gamepage.Across(rest, last-1, i-1, apart)
		}
		if i == last {
			r, act = word, application.OtherLength
		}
		g.Push(r, gamepage.Choice(c), px, canvas.Sans, act, i)
	}
	y += gameroom.RowStep
	if v.Points.Value == "" {
		return y
	}
	y0 := y + dialDown - gameroom.RowStep
	g.Say("Another length", x+dial-air, y0+down, dial-air, words, canvas.Sans, canvas.End)
	gameroom.Dial(g, x+dial, y0, "", v.Points, application.SetPoints)
	return y + dialsH
}

// clock chooses whether each side has one and how long it is. It answers where the next row may begin.
func (p *Painter) clock(g *page, v application.SetupView, x, y, col int) int {
	const second, beside, middle, px, over, small, under = 530, 16, 56, 36, 42, 32, 78
	gameroom.Choose(g, rect(x, y, col, gameroom.RowTall), "Clock", v.Clocks, 38, application.SetClock, 0)
	if v.Each.Value == "" {
		return y + gameroom.RowStep
	}
	down := y + dialDown
	gameroom.Dial(g, x, down, "", v.Each, application.SetEach)
	g.Say("a point", x+gameroom.DialW+beside, down+middle, col, px, canvas.Sans, canvas.Start)
	gameroom.Dial(g, x+second, down, "", v.Free, application.SetFree)
	g.Say("free in", x+second+gameroom.DialW+beside, down+over, col, small, canvas.Sans, canvas.Start)
	g.Say("each turn", x+second+gameroom.DialW+beside, down+under, col, small, canvas.Sans, canvas.Start)
	return y + gameroom.RowStep + dialsH
}

// turns is the page with every roll of a game and what was made of it.
func (p *Painter) turns(g *page, v application.TurnsView) {
	const (
		top, headDown, headPx, headTall  = 150, 44, 34, 60
		number, player, name, roll, step = 110, 180, 262, 560, 740
		px, rollPx, drop, in             = 38, 42, 13, 9
		says, saysPx, saysStep, between  = 56, 34, 45, 20
		arrowW, arrowH, wideY, arrowUp   = 200, 100, 700, 112
	)
	g.Titled("Turns and rolls", v.Info, p.Mark)
	x, h := (g.W-gameroom.Upright)/2, gameroom.Pick(g.Wide, 70, 84)
	if v.Taps {
		h = gamepage.Target
	}
	for _, c := range []struct {
		at  int
		say string
	}{{60, "Turn"}, {player, "Player"}, {roll, "Roll"}, {step, "Steps"}} {
		g.Say(c.say, x+c.at, top+headDown, player, headPx, canvas.SansBold, canvas.Start)
	}
	y := top + headTall
	g.Panel(rect(x, y, gameroom.Upright, h*len(v.Rows)), 0, 4, theme.White, theme.Black)
	for i, r := range v.Rows {
		c := y + i*h
		if i > 0 {
			g.Rule(x+4, x+gameroom.Upright-4, c, 2, theme.Line)
		}
		line := c + h/2 + drop
		g.Say(r.Number, x+number, line, number, px, canvas.Sans, canvas.End)
		if r.Side != match.None {
			p.art.Checker(g.Canvas, rect(x+player, c+in, h-2*in, h-2*in), p.look, r.Side == v.Pale)
		}
		g.Names([]ink.Words{r.Who}, x+name, line, roll-name-in, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
		g.Say(r.Roll, x+roll, line+1, step-roll, rollPx, canvas.SansBold, canvas.Start)
		g.Fit(r.Steps, x+step, line, gameroom.Upright-step-2*in, px, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
		if r.Back > 0 {
			g.Spot(rect(x, c, gameroom.Upright, h), application.BackTo, r.Back)
		}
	}
	y += h*len(v.Rows) + says
	for _, s := range v.Says {
		y = g.Tell(s, x, y, gameroom.Upright, saysPx, saysStep, 2, canvas.Sans, canvas.Start) + between
	}
	if v.Pages > 1 {
		l, r := rect(margin, wideY, arrowW, arrowH), rect(g.W-margin-arrowW, wideY, arrowW, arrowH)
		if !g.Wide {
			up := image.Pt(0, g.H-gamepage.Foot-arrowUp-wideY)
			l, r = l.Add(up), r.Add(up)
		}
		g.Step(l, -1, false, v.Page > 0, gamedesk.Turn, v.Page-1)
		g.Step(r, 1, false, v.Page < v.Pages-1, gamedesk.Turn, v.Page+1)
	}
	g.Along(p.Along(gamedesk.GoHome, application.LeaveTurns)...)
}

// looks is the page that chooses how the board and the dice look.
func (p *Painter) looks(g *page, d *application.Desk) {
	const card, picture, wideW, tallW, beside, in, down = 700, 610, 630, 494, 570, 26, 22
	of, dice := d.Looks()
	var cards []gameroom.Look
	for _, l := range of {
		cards = append(cards, gameroom.Look{Name: l.Name, What: l.What})
	}
	g.Titled("Looks", application.Name, p.Mark)
	gameroom.Looks(g, cards, int(d.Look()), gameroom.Cards{Picture: card, Beside: beside}, func(i int, r image.Rectangle) {
		room := rect(r.Min.X+in, r.Min.Y+down, tallW, r.Dy()-2*down)
		if g.Wide {
			room = rect((r.Min.X+r.Max.X-wideW)/2, r.Min.Y+in, wideW, picture)
		}
		p.art.Board(g.Canvas, look.Within(room), of[i].Look, application.Sample(), p.digits)
	})
	const under, px, step = 256, 34, 45
	x, y, w := margin, gameroom.Pick(g.Wide, 1000, 1606), g.W-2*margin
	gameroom.Choose(g, rect(x, y, w, tallH), "Numbers on the dice", dice, 40, application.SetFigures, 0)
	g.Tell("One side always has a ring, the other a dot, so nobody needs the colours.", x, y+under, w, px, step, 2, canvas.Sans, canvas.Start)
	g.Along(p.Along(gamedesk.GoHome)...)
}

// lesson is a page of how to play.
func (p *Painter) lesson(g *page, d *application.Desk) {
	const wideX, wideFoot, step, tallX, tallY, apart, before, less, px = 1430, 1310, 50, 280, 1952, 90, 54, 48, 32
	l, at, pages := d.Lesson()
	p.Lesson(g, gameroom.Lesson{Title: l.Title, Says: l.Says, Under: l.Under, Wide: float64(look.Width) / look.Height, Draw: func(g *page, r image.Rectangle) {
		on := look.Within(r)
		p.small(g, on, l.Board)
		if l.Road {
			look.Road(g.Canvas, on)
		}
	}}, at, pages)
	var keys []application.Sign
	for s := range application.Signs {
		for _, m := range l.Board.Marks {
			if m.Sign == s {
				keys = append(keys, s)
				break
			}
		}
	}
	x, y := tallX, tallY
	for i, s := range keys {
		if g.Wide {
			p.sign(g, s, wideX, wideFoot-step*(len(keys)-i), before, px)
			continue
		}
		p.sign(g, s, x, y, less, px)
		x += apart + g.StyledWidth(s.Says(), px, canvas.Sans)
	}
}
