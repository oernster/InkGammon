// Package look is what the board, the checkers, the dice and the cube look like. The wooden ones are pictures made by
// tools/looks.py; the plain and the colour ones are drawn here.
package look

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg" // the board
	_ "image/png"  // all else
	"io/fs"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/match"
	own "inkgammon/internal/ui/theme"
)

//go:embed art
var art embed.FS

// The pictures the wooden look needs.
const (
	boardFile = "board.jpg"
	blockFile = "block.png"
)

var (
	checkerFiles = [2]string{"dark.png", "pale.png"}
	rimFiles     = [2]string{"dark-rim.png", "pale-rim.png"}
)

// thing is a picture at a size. What it is of counts what a look has of it: a side, the pips of a die.
type thing struct {
	look application.Look
	what string
	of   int
	size image.Point
}

// Art draws boards and all that lies on them, keeping each picture it has made: one goroutine uses it.
type Art struct {
	fonts    *canvas.Fonts
	pictures map[string]image.Image
	made     map[thing]*image.RGBA
	bare     bool // a picture is missing
}

// New reads the pictures of the wooden look. Where one cannot be read the error names it and the colour
// look, which needs none, stands in for the wooden one.
func New(f *canvas.Fonts) (*Art, error) { return from(f, art) }

func from(f *canvas.Fonts, files fs.FS) (*Art, error) {
	a := &Art{fonts: f, pictures: map[string]image.Image{}, made: map[thing]*image.RGBA{}}
	var bad error
	for _, name := range append([]string{boardFile, blockFile}, append(checkerFiles[:], rimFiles[:]...)...) {
		data, err := fs.ReadFile(files, "art/"+name)
		if err == nil {
			a.pictures[name], _, err = image.Decode(bytes.NewReader(data))
		}
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("the picture %s: %w", name, err))
		}
	}
	a.bare = bad != nil
	return a, bad
}

// can is the look asked for, else the one that needs no picture.
func (a *Art) can(look application.Look) application.Look {
	if look == application.Wood && a.bare {
		return application.Colour
	}
	return look
}

// keeps is a picture kept from before, else one that is made now.
func (a *Art) keeps(t thing, make func(c canvas.Canvas)) *image.RGBA {
	img := a.made[t]
	if img == nil {
		c := canvas.New(a.fonts, t.size.X, t.size.Y)
		make(c)
		img = c.Img
		a.made[t] = img
	}
	return img
}

// Parts of a checker, of its width.
const (
	outside, inlay, within, dot = 0.49, 0.30, 0.24, 0.13
	plainEdge, broadEdge        = 11.0 / 420, 27.0 / 420
)

// which of two pictures is that of a side.
func which(pale bool) int {
	if pale {
		return 1
	}
	return 0
}

// Checker draws a checker in the middle of r: the dark one has a ring, the pale one a dot.
func (a *Art) Checker(c canvas.Canvas, r image.Rectangle, look application.Look, pale bool) {
	look = a.can(look)
	px, of := min(r.Dx(), r.Dy()), which(pale)
	img := a.keeps(thing{look, "checker", of, image.Pt(px, px)}, func(c canvas.Canvas) {
		n := float64(px)
		disc := func(part float64, col color.Color) { c.Disc(n/2, n/2, part*n, col) }
		switch {
		case look == application.Wood:
			c.Picture(a.pictures[checkerFiles[of]], c.Img.Rect)
		case pale:
			face := theme.White
			if look == application.Colour {
				face = theme.Yellow
			}
			disc(outside, theme.Black)
			disc(outside-broadEdge, face)
			disc(dot, theme.Black)
		default:
			ink := own.Pine
			if look == application.Colour {
				ink = theme.Blue
			}
			disc(outside, theme.Black)
			disc(outside-plainEdge/2, ink)
			disc(inlay, theme.White)
			disc(within, ink)
		}
	})
	at := r.Min.Add(r.Size().Sub(img.Rect.Size()).Div(2))
	c.Picture(img, img.Rect.Add(at))
}

// rim draws a checker borne off.
func (a *Art) rim(c canvas.Canvas, r image.Rectangle, look application.Look, pale bool) {
	of := which(pale)
	img := a.keeps(thing{look, "rim", of, r.Size()}, func(c canvas.Canvas) {
		if look == application.Wood {
			c.Picture(a.pictures[rimFiles[of]], c.Img.Rect)
			return
		}
		const line, in = 9, 12
		ground, mark := theme.Black, theme.White
		if look == application.Colour {
			ground = theme.Blue
		}
		if pale {
			ground, mark = theme.White, theme.Black
			if look == application.Colour {
				ground = theme.Yellow
			}
		}
		k := float64(r.Dx()) / rimW
		c.Panel(c.Img.Rect, 4*k, max(1, 2*k), ground, theme.Black)
		mid, thick := float64(r.Dy())/2, max(1, 3*k)
		c.Line(in*k, mid, float64(r.Dx())-line*k, mid, thick, mark)
	})
	c.Picture(img, r)
}

// block is a die without its pips, the cube as well.
func (a *Art) block(c canvas.Canvas, look application.Look) {
	const round, edge = 42.0 / 240, 12.0 / 240
	if look == application.Wood {
		c.Picture(a.pictures[blockFile], c.Img.Rect)
		return
	}
	n := float64(c.Img.Rect.Dx())
	c.Panel(c.Img.Rect.Inset(1), round*n, max(1, math.Round(edge*n)), theme.White, theme.Black)
}

// pips are where the spots of each number lie, a step from the middle.
var pips = [7][][2]float64{
	1: {{0, 0}}, 2: {{-1, -1}, {1, 1}}, 3: {{-1, -1}, {0, 0}, {1, 1}}, 4: {{-1, -1}, {1, -1}, {-1, 1}, {1, 1}},
	5: {{-1, -1}, {1, -1}, {0, 0}, {-1, 1}, {1, 1}}, 6: {{-1, -1}, {-1, 0}, {-1, 1}, {1, -1}, {1, 0}, {1, 1}},
}

// Die draws a die with spots, else with a digit. One that has been used is crossed.
func (a *Art) Die(c canvas.Canvas, r image.Rectangle, look application.Look, d application.Die, digits bool) {
	look = a.can(look)
	of := d.Value
	if d.Used {
		of += len(pips)
	}
	what := "die"
	if digits {
		what = "digit"
	}
	img := a.keeps(thing{look, what, of, r.Size()}, func(c canvas.Canvas) {
		const step, spot, digit, white, black, corner = 0.25, 0.1, 0.72, 34.0 / 240, 16.0 / 240, 0.1
		a.block(c, look)
		n, ink := float64(r.Dx()), theme.Black
		if look == application.Wood {
			ink = own.Pip
		}
		if digits {
			figure(c, fmt.Sprint(d.Value), n/2, n/2, digit*n, ink)
		} else {
			for _, p := range pips[d.Value] {
				c.Disc(n/2+p[0]*step*n, n/2+p[1]*step*n, spot*n, ink)
			}
		}
		if d.Used {
			c.Line(corner*n, (1-corner)*n, (1-corner)*n, corner*n, white*n, theme.White)
			c.Line(corner*n, (1-corner)*n, (1-corner)*n, corner*n, black*n, theme.Black)
		}
	})
	c.Picture(img, r)
}

// middling is what the cube shows while it counts 1.
const middling = 64

// cube draws the doubling cube with its value.
func (a *Art) cube(c canvas.Canvas, r image.Rectangle, look application.Look, cube match.Cube) {
	shows := cube.Value
	if shows == 1 {
		shows = middling
	}
	img := a.keeps(thing{look, "cube", shows, r.Size()}, func(c canvas.Canvas) {
		const in, round, edge = 20.0 / 240, 26.0 / 240, 7.0 / 240
		a.block(c, look)
		n := float64(r.Dx())
		line, ink := theme.Black, theme.Black
		if look == application.Wood {
			line, ink = own.Bronze, own.Ruby
		}
		c.Panel(c.Img.Rect.Inset(int(math.Round(in*n))), round*n, max(1, math.Round(edge*n)), nil, line)
		s := fmt.Sprint(shows)
		large := map[int]float64{1: 150, 2: 120, 3: 88, 4: 68}[len(s)]
		if large == 0 {
			large = 54
		}
		figure(c, s, n/2, n/2, large/240*n, ink)
	})
	c.Picture(img, r)
}

// figure writes digits about a middle, so tall as type of a size.
func figure(c canvas.Canvas, s string, x, y, size float64, col color.Color) {
	px := max(1, int(math.Round(size)))
	above, below := c.StyledInk(s, px, canvas.SansBold)
	c.StyledText(s, int(math.Round(x)), int(math.Round(y))+(above-below)/2, px, canvas.SansBold, col, canvas.Middle)
}
