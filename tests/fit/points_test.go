package fit

import (
	"image"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/spots"

	"inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
)

func never(gamedesk.Act) bool { return false }

// FR-044 and NFR-TOUCH-001: every place of the board can be tapped anywhere on its column, no two of them share
// a tap.
func TestTheWholeColumnTakesATap(t *testing.T) {
	t.Parallel()
	const inside, wide, tall = 5, 100, 500
	by := painters(t)
	for _, far := range []int{0, 1} {
		k := sample.New()
		k.Chooses(tap.On(gamedesk.SeatMachine, 1), tap.On(application.SetFar, far))
		k.Rolls(3, 1)
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			d := by.For(l).Page(k.Desk)
			seen := map[int]bool{}
			for _, s := range d.Spots {
				if s.Act != application.Point {
					continue
				}
				seen[s.At] = true
				if least := (image.Point{X: wide, Y: tall}); s.At != gammon.Bar && (s.Box.Dx() < least.X || s.Box.Dy() < least.Y) {
					t.Errorf("%s: place %d answers at %v", l, s.At, s.Box)
				}
				r := s.Box.Inset(inside)
				for _, p := range []image.Point{r.Min, {X: r.Max.X, Y: r.Min.Y}, {X: r.Min.X, Y: r.Max.Y}, r.Max} {
					if hit, ok := spots.Hit(d.Spots, p, never); !ok || hit.Act != application.Point || hit.At != s.At {
						t.Errorf("%s: a tap at %v is %+v, not place %d", l, p, hit, s.At)
					}
				}
			}
			if len(seen) != gammon.Points+2 {
				t.Errorf("%s: %d places answer", l, len(seen))
			}
		}
	}
}

// FR-008: each button of each page does something: what is kept, what shows or which page it is changes.
func TestEveryStateHasItsButtons(t *testing.T) {
	t.Parallel()
	by := painters(t)
	step := func(more ...tap.Tap) []tap.Tap { return more }
	on := tap.On
	begun := step(on(gamedesk.GoNew, 0), on(gamedesk.Start, 0))
	for name, c := range map[string]struct {
		taps []tap.Tap
		dice []int
	}{
		"the front page":     {},
		"a new match":        {taps: step(on(gamedesk.GoNew, 0))},
		"a clock":            {taps: step(on(gamedesk.GoNew, 0), on(application.SetClock, 1), on(application.OtherLength, 0))},
		"before the opening": {taps: begun},
		"a roll":             {append(begun[:2:2], on(application.Roll, 0)), []int{3, 1}},
		"resigning":          {append(begun[:2:2], on(application.Roll, 0), on(gamedesk.Resign, 0)), []int{3, 1}},
		"players":            {taps: step(on(gamedesk.GoPlayers, 0))},
		"a player":           {taps: step(on(gamedesk.OpenPlayer, 1))},
		"the looks":          {taps: step(on(gamedesk.GoLooks, 0))},
		"how to play":        {taps: step(on(gamedesk.GoHow, 0))},
	} {
		open := func() *sample.Kit {
			k := sample.New()
			k.Next = append([]int(nil), c.dice...)
			k.Does(c.taps...)
			return k
		}
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			before := by.For(l).Page(open().Desk)
			frame := append([]byte(nil), before.Frame.Pix...)
			for _, s := range before.Spots {
				if s.Act == gamedesk.Menu || s.Act == application.Point {
					continue // the menu is a screen over it; why a place cannot be tapped is always said
				}
				k := open()
				k.Do(s.Act, s.At)
				after := by.For(l).Page(k.Desk)
				if string(after.Frame.Pix) == string(frame) && !chosen(s) {
					t.Errorf("%s, %s: act %d at %d changes nothing", name, l, s.Act, s.At)
				}
			}
		}
	}
}

// chosen are the taps on what may be chosen already.
func chosen(s spots.Spot[gamedesk.Act]) bool {
	switch s.Act {
	case gamedesk.SeatNamed, gamedesk.SeatGuest, gamedesk.SeatMachine, gamedesk.SeatLevel, gamedesk.SetLook, gamedesk.SetTurning,
		application.SetLength, application.OtherLength, application.SetColours, application.SetClock, application.SetKind, application.SetFigures:
		return true
	}
	return false
}
