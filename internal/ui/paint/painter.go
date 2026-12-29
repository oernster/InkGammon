// Package paint draws InkGammon's pages in each layout. Every place, size and word is that of the approved drawings;
// what is the same in every board game's app is drawn by the shared gameroom.
package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/ui/look"
)

type page = gameroom.Page

const margin = gamepage.Margin

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*gameroom.Painter
	art    *look.Art
	look   application.Look // of the page being drawn
	digits bool             // on its dice
}

// Painters are those of both layouts.
type Painters struct{ gameroom.Both[*Painter] }

// All that is beside a board on its side.
const panelX, panelW = 1610, 510

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	kit := gameroom.Kit{Name: application.Name, Motto: application.Motto, Mark: about.Mark, Left: panelX, Room: panelW, Tools: map[gamedesk.Act]gameroom.Tool{
		gamedesk.TryMove:       {Sign: gamepage.Try, Label: "Try a turn"},
		gamedesk.PlayTried:     {Sign: gamepage.Tick, Label: "Play this turn"},
		gamedesk.LeaveTrying:   {Sign: gamepage.Cross, Label: "Back to match"},
		gamedesk.GoGames:       {Sign: gamepage.List, Label: "Saved games"},
		application.GoTurns:    {Sign: gamepage.Moves, Label: "Turns"},
		application.StepBack:   {Sign: gamepage.TakeBack, Label: "Step back"},
		application.LeaveTurns: {Sign: gamepage.Cross, Label: "Back to the game"},
	}}
	return Painters{gameroom.Pair(func(l surface.Layout) *Painter { return &Painter{Painter: gameroom.New(f, l, kit), art: art} })}
}

// App is what the run loop runs: the desk as it is drawn, with what decides for the computer.
func (p Painters) App(d *application.Desk, think func(application.Job, func() bool) (application.Decision, error)) gameloop.App[application.Job, application.Decision] {
	return gameloop.App[application.Job, application.Decision]{
		Desk: d, Job: d.Job, Think: think, Took: d.Took,
		Page: func(l surface.Layout) gameroom.Drawn { return p.For(l).Page(d) },
		Room: func(l surface.Layout) *gameroom.Painter { return p.For(l).Painter },
	}
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) gameroom.Drawn {
	const ratings = "Ratings are worked out on this tablet from its own matches. They mean nothing beyond it. Matches against the computer or a guest do not count, nor do casual ones."
	const figure = 150 // from one column of a player's tables to the next
	g := p.Begin()
	p.look, p.digits = d.Look(), d.Figures()
	note := d.Note()
	var box *writing.Box
	switch d.Page() {
	case gamedesk.Front:
		p.front(g, d)
	case gamedesk.New:
		p.setup(g, d.Setup())
	case gamedesk.Play, gamedesk.Trying, gamedesk.Replay:
		note = "" // the page has a place of its own for it
		p.table(g, d)
	case application.TurnsPage:
		p.turns(g, d.Turns(gameroom.Pick(g.Wide, 13, 16), gameroom.Pick(g.Wide, 10, 15)))
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, d.Games(gameroom.GamesEach), func(g *page, r image.Rectangle, of gamedesk.Row[application.Set]) int {
			at, b := look.Within(r), d.Shown(of.Game)
			at.At.X, b.HasCube = r.Min.X, false // so small nobody could read it
			p.small(g, at, b)
			return at.At.X + at.Size().X
		})
	case gamedesk.Players:
		p.Players(g, d.Everyone(gameroom.PlayersEach(g.Wide)), ratings)
	case gamedesk.Player:
		p.Player(g, d.Player(), figure)
	case gamedesk.Naming:
		box = p.Naming(g, d.Naming(), "167 pips", p.checker(g, match.First))
	case gamedesk.Looks:
		p.looks(g, d)
	case gamedesk.How:
		p.lesson(g, d)
	}
	return p.Ends(g, note, box)
}

// small draws a board as a picture of itself.
func (p *Painter) small(g *page, at look.Placed, b application.Board) {
	p.art.Board(g.Canvas, at, p.look, b, p.digits)
}

// checker draws one of a side's where the second has the pale ones.
func (p *Painter) checker(g *page, side match.Side) func(image.Rectangle) {
	return func(r image.Rectangle) { p.art.Checker(g.Canvas, r, p.look, side == match.Second) }
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }
