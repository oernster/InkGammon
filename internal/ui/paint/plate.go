package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"
)

// plate draws a player beside the board with two lines under the name: the points and the pips.
func plate(g *page, r image.Rectangle, s gamedesk.Plate, piece func(image.Rectangle)) {
	const (
		strong, plain        = 9, 3
		k, in, words, around = 98, 16, 132, 150 // the checker, where it begins, where the words do, what they leave free
		name, first, second  = 56, 96, 142
		namePx, clockPx      = 46, 50
		clock, clockRight    = 58, 22
		tagW, tagH, tagPx    = 146, 40, 30
		tagUp, tagWords      = 51, 20 // from the foot
		tagAround, corner    = 24, 8
	)
	edge, room := float64(plain), r.Dx()-around
	if s.Tag != "" {
		edge = strong
	}
	g.Box(r, edge)
	piece(rect(r.Min.X+in, r.Min.Y+(r.Dy()-k)/2, k, k))
	x, nameRoom, underRoom := r.Min.X+words, room, room
	if s.Clock != "" {
		nameRoom -= around
		g.Say(s.Clock, r.Max.X-clockRight, r.Min.Y+clock, around, clockPx, canvas.SansBold, canvas.End)
	}
	if s.Tag != "" {
		w := max(tagW, g.StyledWidth(s.Tag, tagPx, canvas.SansBold)+tagAround)
		underRoom -= w
		tag := rect(r.Max.X-in-w, r.Max.Y-tagUp, w, tagH)
		g.Panel(tag, corner, 1, theme.Black, theme.Black)
		g.Fit(s.Tag, tag.Min.X+w/2, r.Max.Y-tagWords, w, tagPx, gamepage.Label, canvas.SansBold, theme.White, canvas.Middle)
	}
	g.Names([]ink.Words{s.Name}, x, r.Min.Y+name, nameRoom, namePx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
	g.Fit(s.Under, x, r.Min.Y+first, room, gamepage.Said, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	g.Fit(s.More, x, r.Min.Y+second, underRoom, gamepage.Said, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
}
