// Package theme is the one home for the colours that are InkGammon's own. All others are the shared ones.
package theme

import (
	"image/color"
	"math"
)

// None is no colour at all.
var None color.RGBA

// The plain look: the points, the field, its frame and the dark checkers.
var (
	Green = rgb(74, 142, 100)
	Sand  = rgb(214, 198, 150)
	Cream = rgb(250, 244, 224)
	Ivory = rgb(255, 251, 238)
	Pine  = rgb(20, 48, 36)
)

// What is written on the wooden cube and dice.
var (
	Ruby   = rgb(110, 16, 26)
	Bronze = rgb(150, 104, 36)
	Pip    = rgb(40, 14, 10)
)

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: math.MaxUint8} }
