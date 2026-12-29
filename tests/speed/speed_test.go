// Package speed times the pages, the turns of a roll and the computer's decisions; it holds no checks.
package speed

import (
	"fmt"
	"image"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
	"inkgammon/internal/infrastructure/weights"
	"inkgammon/internal/ui/look"
	"inkgammon/internal/ui/paint"
	"inkgammon/internal/ui/shot"
)

var (
	size  = image.Pt(screens.ShortSide, screens.LongSide)
	panel = make([]byte, qtfb.Bytes(size))
	turns = map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft}
)

func painters(b *testing.B) paint.Painters {
	b.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	art, err := look.New(fonts)
	if err != nil {
		b.Fatal(err)
	}
	return paint.New(fonts, art, screens.About{})
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad. "first" has nothing kept from a page before.
func BenchmarkPages(b *testing.B) {
	kept := painters(b)
	for _, s := range shot.All() {
		for l, turn := range turns {
			for name, fresh := range map[string]bool{"first": true, "again": false} {
				b.Run(fmt.Sprintf("%s/%s/%s", name, s.Name, l), func(b *testing.B) {
					for b.Loop() {
						by := kept
						if fresh {
							b.StopTimer()
							by = painters(b)
							b.StartTimer()
						}
						if err := qtfb.Pack(panel, s.Draw(by.For(l)).Frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// asked is a position with a roll.
type asked struct {
	at   gammon.Position
	roll gammon.Roll
}

// some are as many positions as games of chance come through, always the same ones.
func some(n int) (out []asked) {
	r := rand.New(rand.NewPCG(1, 2))
	die := func() int { return 1 + r.IntN(gammon.Faces) }
	at := gammon.Start()
	for len(out) < n {
		roll, _ := gammon.Thrown(die(), die())
		out = append(out, asked{at, roll})
		ends := gammon.Begin(at, roll).Ends()
		end := ends[r.IntN(len(ends))]
		if at = end.Turned(); end.Won() {
			at = gammon.Start()
		}
	}
	return out
}

// apiece times each of many things done once; it tells their 95th percentile and the longest.
func apiece(b *testing.B, n int, does func(i int)) {
	const share = 95
	took := make([]time.Duration, n)
	for b.Loop() {
		for i := range took {
			began := time.Now()
			does(i)
			took[i] = time.Since(began)
		}
	}
	slices.Sort(took)
	b.ReportMetric(float64(took[n*share/100-1].Microseconds())/1000, "ms-p95")
	b.ReportMetric(float64(took[n-1].Microseconds())/1000, "ms-longest")
}

// NFR-SPEED-002: every turn that can be made with a roll, over 1,000 positions.
func BenchmarkTurns(b *testing.B) {
	of := some(1000)
	apiece(b, len(of), func(i int) { gammon.Begin(of[i].at, of[i].roll).Ends() })
}

// NFR-SPEED-003 and NFR-CANCEL-001: a turn of each level over 100 positions, then how long one goes on once it is
// halted.
func BenchmarkComputer(b *testing.B) {
	const halt = time.Millisecond
	mind, err := application.NewMind(weights.File)
	if err != nil {
		b.Fatal(err)
	}
	m, err := match.New(match.Options{Length: 5})
	if err != nil {
		b.Fatal(err)
	}
	of, think := some(100), application.NewThinker(mind, time.After)
	for l := range opponent.Levels {
		for _, halted := range []bool{false, true} {
			name := l.Name()
			if halted {
				name += "-halted"
			}
			b.Run(name, func(b *testing.B) {
				apiece(b, len(of), func(i int) {
					began := time.Now()
					j := application.Job{Asks: application.Turns, At: of[i].at, Roll: of[i].roll, Level: l, Stakes: opponent.Stakes(m, match.First), Seed: 1}
					if _, err := think.Think(j, func() bool { return halted && time.Since(began) > halt }); err != nil {
						b.Fatal(err)
					}
				})
			})
		}
	}
}
