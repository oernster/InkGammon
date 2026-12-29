package match

import (
	"math/rand/v2"
	"testing"

	"inkgammon/internal/domain/gammon"
)

// A whole match to 25 made again from its texts, as when a kept one is opened.
func BenchmarkReplay(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 3))
	o := Options{Length: Longest}
	m, _ := New(o)
	var texts []string
	for m.Phase() != Over {
		a := chance(b, r, m)
		m, _ = m.Play(a)
		texts = append(texts, Text(a))
	}
	for b.Loop() {
		if _, err := Replay(o, texts); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(len(texts)), "actions")
}

// NFR-SPEED-002 on this computer: all final positions of a double from the start.
func BenchmarkEnds(b *testing.B) {
	roll, _ := gammon.Thrown(2, 2)
	for b.Loop() {
		gammon.Begin(gammon.Start(), roll).Ends()
	}
}
