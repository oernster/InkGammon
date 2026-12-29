package look

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	own "inkgammon/internal/ui/theme"
)

// The board at its full size, which it has on a match's page. tools/looks.py has the same measures.
const (
	Width, Height = 1530, 1300

	edge, point, bar = 44, 104, 90
	half             = 6 // points
	left             = edge
	right            = edge + half*point + bar // where the two halves begin
	tray             = right + half*point + 12 // for checkers borne off
	trayW            = Width - edge - tray
	tall             = 520 // of a point
)

// What lies on it.
const (
	piece, pieceStep     = 100, 101
	barPiece, barStep    = 88, 92
	barNear, barFar      = 560, 740
	rimW, rimH, rimStep  = trayW - 6, 24, 25
	crowd, crowdPx       = 30, 36
	cubeSide             = 84
	cubeMiddle           = 608
	cubeNear, cubeFar    = 770, 446
	dieSide, dieStep     = 110, 128
	dieTop               = 595
	offMark              = 40
	columnTall, trayMore = 588, 6 // of what answers a tap
	readable             = 0.8    // a board so large has its numbers
)

// sizes are the radii of the marks on a full board.
var sizes = [application.Signs]float64{application.Can: 24, application.Chosen: 46, application.To: 27, application.Hit: 30, application.From: 19, application.Came: 19}

// pair are the colours of the points in turn.
type pair [2]color.RGBA

// Placed is where a board is drawn and how large, 1 for its full size.
type Placed struct {
	At    image.Point
	Scale float64
}

// Within is the largest board in the middle of a room.
func Within(r image.Rectangle) Placed {
	k := min(float64(r.Dx())/Width, float64(r.Dy())/Height)
	return Placed{r.Min.Add(r.Size().Sub(extent(k)).Div(2)), k}
}

func extent(k float64) image.Point { return image.Pt(round(Width*k), round(Height*k)) }

func round(v float64) int { return int(math.Round(v)) }

// Size is how much of a page it takes.
func (p Placed) Size() image.Point { return extent(p.Scale) }

// at is a place of the full board on the page.
func (p Placed) at(x, y float64) (float64, float64) {
	return float64(p.At.X) + x*p.Scale, float64(p.At.Y) + y*p.Scale
}

// box is a square of a side about a place of the full board or a rectangle from it.
func (p Placed) box(x, y, w, h float64) image.Rectangle {
	a, b := p.at(x, y)
	r := image.Rect(0, 0, max(1, round(w*p.Scale)), max(1, round(h*p.Scale)))
	return r.Add(image.Pt(round(a), round(b)))
}

// column is where a point is across the board and whether it is along the top, counted by the near side.
func column(p int) (x float64, top bool) {
	switch {
	case p <= half:
		return float64(right + (half-p)*point), false
	case p <= 2*half:
		return float64(left + (2*half-p)*point), false
	case p <= 3*half:
		return float64(left + (p-2*half-1)*point), true
	}
	return float64(right + (p-3*half-1)*point), true
}

// counted turns a point the near side counts into one that a side counts; the same turns it back.
func counted(p int, b application.Board, side match.Side) int {
	if side == b.Near {
		return p
	}
	return gammon.Facing(p)
}

// spot is the middle of checker i of a side's point.
func spot(b application.Board, side match.Side, p, i int) (x, y float64) {
	if p == gammon.Bar {
		if side == b.Near {
			return left + half*point + bar/2, float64(barNear - i*barStep)
		}
		return left + half*point + bar/2, float64(barFar + i*barStep)
	}
	x, top := column(counted(p, b, side))
	if y = float64(edge + pieceStep/2 + 1 + i*pieceStep); !top {
		y = Height - y
	}
	return x + point/2, y
}

// Area is a part of the board that answers a tap, with the place it stands for.
type Area struct {
	Box image.Rectangle
	Of  int
}

// Areas are the places of a board as the side counts them that acts on it: each point from the frame almost to the
// middle, the bar and the tray.
func (p Placed) Areas(b application.Board) (out []Area) {
	for n := 1; n <= gammon.Points; n++ {
		x, top := column(n)
		y := 0.0
		if !top {
			y = Height - columnTall
		}
		out = append(out, Area{p.box(x, y, point, columnTall), counted(n, b, b.Acts)})
	}
	return append(out,
		Area{p.box(left+half*point, 0, bar, Height), gammon.Bar},
		Area{p.box(tray-trayMore, 0, trayW+trayMore+edge, Height), gammon.Off})
}

// Board draws a board with all that lies on it. Digits has figures on the dice in place of spots.
func (a *Art) Board(c canvas.Canvas, p Placed, look application.Look, b application.Board, digits bool) {
	look = a.can(look)
	img := a.empty(look, p.Size())
	c.Picture(img, img.Rect.Add(p.At))
	if p.Scale > readable {
		a.numbers(c, p, look, b)
	}
	for side := range match.Side(len(b.At)) {
		a.pieces(c, p, look, b, side)
	}
	if b.HasCube {
		y := map[match.Side]float64{match.None: cubeMiddle, b.Near: cubeNear, b.Near.Other(): cubeFar}[b.Cube.Owner]
		a.cube(c, p.box(tray+(trayW-cubeSide)/2, y, cubeSide, cubeSide), look, b.Cube)
	}
	a.dice(c, p, look, b, digits)
	for _, m := range b.Marks {
		x, y := spot(b, m.Side, m.Point, m.At)
		if m.Point == gammon.Off {
			x = tray + trayW/2
			if y = float64(edge + rimStep*int(b.At[m.Side][gammon.Off]) + offMark); m.Side == b.Near {
				y = Height - y
			}
		}
		x, y = p.at(x, y)
		Sign(c, m.Sign, x, y, sizes[m.Sign]*p.Scale)
	}
}

// numbers are those of the points on the frame.
func (a *Art) numbers(c canvas.Canvas, p Placed, look application.Look, b application.Board) {
	const px, least, foot, head = 36, 30, 9, 34
	ink := theme.Black
	if look == application.Wood {
		ink = theme.White
	}
	for n := 1; n <= gammon.Points; n++ {
		x, top := column(n)
		y := float64(Height - foot)
		if top {
			y = head
		}
		x, y = p.at(x+point/2, y)
		c.StyledText(fmt.Sprint(counted(n, b, b.Counts)), round(x), round(y), max(least, round(px*p.Scale)), canvas.SansBold, ink, canvas.Middle)
	}
}

// pieces are the checkers of a side: at most so many of a point, with a number on the last where there are more.
func (a *Art) pieces(c canvas.Canvas, p Placed, look application.Look, b application.Board, side match.Side) {
	pale := side == b.Pale
	for n := 1; n <= gammon.Bar; n++ {
		size := float64(piece)
		if n == gammon.Bar {
			size = barPiece
		}
		many := int(b.At[side][n])
		for i := range min(many, application.Pile) {
			x, y := spot(b, side, n, i)
			a.Checker(c, p.box(x-size/2, y-size/2, size, size), look, pale)
		}
		if many > application.Pile {
			const edge = 4
			x, y := p.at(spot(b, side, n, application.Pile-1))
			c.Disc(x, y, crowd*p.Scale, theme.Black)
			c.Disc(x, y, (crowd-edge)*p.Scale, theme.White)
			if p.Scale > readable {
				figure(c, fmt.Sprint(many), x, y, crowdPx, theme.Black)
			}
		}
	}
	for i := range int(b.At[side][gammon.Off]) {
		y := float64(edge + rimStep*i + 1)
		if side == b.Near {
			y = float64(Height - edge - rimStep*(i+1))
		}
		a.rim(c, p.box(tray+3, y, rimW, rimH), look, pale)
	}
}

// dice lie in the half of the board at the right of whoever threw them.
func (a *Art) dice(c canvas.Canvas, p Placed, look application.Look, b application.Board, digits bool) {
	var thrown [2]int // so many by each side
	for _, d := range b.Dice {
		thrown[d.Side]++
	}
	var laid [2]int
	for _, d := range b.Dice {
		from := left
		if d.Side == b.Near {
			from = right
		}
		x := from + half*point/2 - dieStep*thrown[d.Side]/2 + (dieStep-dieSide)/2 + dieStep*laid[d.Side]
		laid[d.Side]++
		a.Die(c, p.box(float64(x), dieTop, dieSide, dieSide), look, d, digits)
	}
}

// Sign draws a mark about a place: each has a shape of its own, so that its colour is never all that tells it.
func Sign(c canvas.Canvas, s application.Sign, x, y, r float64) {
	diamond := func(r float64) [][2]float64 { return [][2]float64{{x, y - r}, {x + r, y}, {x, y + r}, {x - r, y}} }
	square := func(r float64) [][2]float64 {
		return [][2]float64{{x - r, y - r}, {x + r, y - r}, {x + r, y + r}, {x - r, y + r}}
	}
	disc := func(col color.Color) {
		const rim = 0.8
		c.Disc(x, y, r, theme.Black)
		c.Disc(x, y, r*rim, col)
	}
	switch s {
	case application.Can:
		const within = 0.66
		c.Polygon(diamond(r), theme.Black)
		c.Polygon(diamond(r*within), theme.Cyan)
	case application.Chosen:
		const outer, inner, broad, slim = 1.06, 1.0, 0.34, 0.2
		c.Ring(x, y, r*outer, r*broad, theme.Black)
		c.Ring(x, y, r*inner, r*slim, theme.Yellow)
	case application.To:
		const dot = 0.3
		disc(theme.Green)
		c.Disc(x, y, r*dot, theme.Black)
	case application.Hit:
		const arm, thick = 0.42, 0.26
		disc(theme.Red)
		for _, way := range []float64{-1, 1} {
			c.Line(x-r*arm, y-way*r*arm, x+r*arm, y+way*r*arm, r*thick, theme.Black)
		}
	case application.From, application.Came:
		edge, col := 0.3, theme.White
		if s == application.Came {
			edge, col = 0.24, theme.Orange
		}
		c.Polygon(square(r), theme.Black)
		c.Polygon(square(r-max(3, r*edge)), col)
	}
}

// Road draws the way home of the near side over a board.
func Road(c canvas.Canvas, p Placed) {
	const from, to, over, under, broad, slim, tip, back, wing = 1330, 130, 575, 725, 30, 16, 30, 40, 44
	var line [][2]float64
	for _, q := range [][2]float64{{from, over}, {to, over}, {to, under}, {from - tip, under}} {
		x, y := p.at(q[0], q[1])
		line = append(line, [2]float64{x, y})
	}
	c.Polyline(line, broad*p.Scale, func(int) color.Color { return theme.White })
	c.Polyline(line, slim*p.Scale, func(int) color.Color { return theme.Black })
	x, y := p.at(from, under)
	k := p.Scale
	c.Polygon([][2]float64{{x + tip*k, y}, {x - back*k, y - wing*k}, {x - back*k, y + wing*k}}, theme.Black)
}

// empty is a board of a size with nothing on it.
func (a *Art) empty(look application.Look, size image.Point) *image.RGBA {
	k := thing{look, "board", 0, size}
	img := a.made[k]
	if img == nil {
		var whole image.Image
		switch full := image.Pt(Width, Height); {
		case look == application.Wood:
			whole = a.pictures[boardFile]
		case size == full:
			whole = a.drawn(look)
		default:
			whole = a.empty(look, full)
		}
		img = canvas.Fit(whole, size)
		a.made[k] = img
	}
	return img
}

// drawn is the full board of a look that needs no picture.
func (a *Art) drawn(look application.Look) *image.RGBA {
	const line, frame, inset = 4, 5, 3
	c := canvas.New(a.fonts, Width, Height)
	ground, field, colours, outline := theme.White, theme.White, pair{theme.White, theme.White}, 4.0
	if look == application.Plain {
		ground, field, colours, outline = own.Cream, own.Ivory, pair{own.Green, own.Sand}, 2
	}
	c.Panel(c.Img.Rect, 0, frame, ground, theme.Black)
	for _, x := range [][2]int{{left, left + half*point}, {right, right + half*point}, {tray, Width - edge}} {
		c.Panel(image.Rect(x[0], edge, x[1], Height-edge), 0, line, field, theme.Black)
	}
	for n := 1; n <= gammon.Points; n++ {
		x, top := column(n)
		base, tip := float64(Height-edge), float64(Height-edge-tall)
		if top {
			base, tip = edge, edge+tall
		}
		of := [][2]float64{{x + inset, base}, {x + point - inset, base}, {x + point/2, tip}}
		c.Polygon(of, colours[n%2])
		if look == application.HighContrast && n%2 == 0 {
			striped(c, of)
		}
		c.Polyline(append(of, of[0], of[1]), outline, func(int) color.Color { return theme.Black })
	}
	return c.Img
}

// striped fills a triangle with slanting lines.
func striped(c canvas.Canvas, of [][2]float64) {
	const apart, broad = 18.0, 5.0
	from, base, tip, middle := of[0][0], of[0][1], of[2][1], of[2][0]
	box := image.Rect(int(from), int(min(base, tip)), int(of[1][0])+1, int(max(base, tip))+1)
	c.Paint(box, func(x, y float64) (color.RGBA, bool) {
		if math.Abs(x-middle) > (middle-from)*(y-tip)/(base-tip) {
			return own.None, false
		}
		off := math.Mod(x-y+Height, apart)
		return theme.Black, min(off, apart-off)/math.Sqrt2 < broad/2
	})
}
