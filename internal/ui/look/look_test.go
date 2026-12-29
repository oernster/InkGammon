package look

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/ui/canvas"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// drawn is the board the looks are shown with at its full size.
func drawn(a *Art, look application.Look, b application.Board) (*image.RGBA, Placed) {
	at := Within(image.Rect(0, 0, Width, Height))
	c := canvas.NewWhite(a.fonts, Width, Height)
	a.Board(c, at, look, b, false)
	return c.Img, at
}

// grey is the middle one of the grey values within so much of a place.
func grey(img *image.RGBA, x, y, r float64) int {
	var all []int
	for py := int(y - r); py < int(y+r); py++ {
		for px := int(x - r); px < int(x+r); px++ {
			all = append(all, int(color.GrayModel.Convert(img.RGBAAt(px, py)).(color.Gray).Y))
		}
	}
	slices.Sort(all)
	return all[len(all)/2]
}

// FR-091: in every look the two sides differ in grey, so that no colour is needed to tell them apart.
func TestToldApartWithoutColour(t *testing.T) {
	t.Parallel()
	const apart = 50
	a, err := New(fonts(t))
	if err != nil {
		t.Fatal(err)
	}
	start := gammon.Start()
	b := application.Board{At: match.Board{start.Own, start.Other}, Pale: match.Second}
	for l := range application.Looks {
		img, _ := drawn(a, l, b)
		var of [2]int
		for side := range match.Side(2) {
			x, y := spot(b, side, 6, 1)
			of[side] = grey(img, x, y, piece/2)
		}
		if of[1]-of[0] < apart {
			t.Errorf("look %d: greys %d and %d", l, of[0], of[1])
		}
	}
}

// FR-093: a picture that is missing or damaged leaves a look that needs none.
func TestALookThatIsMissing(t *testing.T) {
	t.Parallel()
	f := fonts(t)
	whole, err := New(f)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := drawn(whole, application.HighContrast, application.Sample())
	good := fstest.MapFS{}
	files, err := fs.Glob(art, "art/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := art.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		good[name] = &fstest.MapFile{Data: data}
	}
	for name, harm := range map[string]func(fstest.MapFS){
		checkerFiles[0]: func(m fstest.MapFS) { delete(m, "art/"+checkerFiles[0]) },
		boardFile:       func(m fstest.MapFS) { m["art/"+boardFile] = &fstest.MapFile{Data: []byte("no picture")} },
	} {
		harmed := fstest.MapFS{}
		for k, v := range good {
			harmed[k] = v
		}
		harm(harmed)
		a, err := from(f, harmed)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v does not name it", name, err)
		}
		if got, _ := drawn(a, application.Wood, application.Sample()); !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("without %s the board is not the high contrast one", name)
		}
	}
}

// A place found by a tap is the place its checkers are drawn on, whoever is near and whoever counts.
func TestATapFindsItsCheckers(t *testing.T) {
	t.Parallel()
	p := Placed{At: image.Pt(40, 100), Scale: 1}
	for _, b := range []application.Board{{}, {Near: match.Second}, {Acts: match.Second}, {Near: match.Second, Acts: match.Second}} {
		areas := p.Areas(b)
		if len(areas) != gammon.Points+2 {
			t.Fatalf("%d places", len(areas))
		}
		for _, a := range areas {
			if a.Of == gammon.Off {
				continue
			}
			x, y := p.at(spot(b, b.Acts, a.Of, 0))
			if !image.Pt(int(x), int(y)).In(a.Box) {
				t.Errorf("place %d answers at %v, its checker lies at %.0f, %.0f", a.Of, a.Box, x, y)
			}
		}
	}
}

// C-8: SOURCES.md has every picture with its checksum.
func TestEveryPictureHasItsMaker(t *testing.T) {
	t.Parallel()
	told, err := os.ReadFile(filepath.Join("..", "..", "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := art.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := art.ReadFile("art/" + f.Name())
		if err != nil {
			t.Fatal(err)
		}
		if row := fmt.Sprintf("| `%s` | `%x` |", f.Name(), sha256.Sum256(data)); !strings.Contains(string(told), row) {
			t.Errorf("SOURCES.md lacks %s", row)
		}
	}
}
