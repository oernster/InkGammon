package training

import (
	"bytes"
	"math"
	"math/rand/v2"
	"testing"

	"inkgammon/internal/domain/gammon"
)

// anyone plays the first turn there is.
func anyone(ends []gammon.End) gammon.End { return ends[0] }

func BenchmarkGameByItself(b *testing.B) {
	n, _ := Begin(nil, 128, 1)
	r := rand.New(rand.NewPCG(1, 1))
	self := By(n)
	turns := 0
	for b.Loop() {
		l := play(r, [2]Player{self, self})
		turns += len(l.At)
		n.Learn(l, 0.005, 0.5)
	}
	b.ReportMetric(float64(turns)/float64(b.N), "turns")
}

func TestANetworkIsTaught(t *testing.T) {
	t.Parallel()
	n, err := Begin(nil, 4, 7)
	if err != nil {
		t.Fatal(err)
	}
	rounds := 0
	taught := Teach(n, Course{Workers: 2, Games: 3, First: 0.01, Last: 0.001, Trust: 0.5, Seed: 1}, func(round int, _ *Network) float64 {
		if round != rounds {
			t.Errorf("round %d after %d", round, rounds)
		}
		rounds++
		return float64(rounds) / 2
	})
	if rounds != 2 || bytes.Equal(taught.File(), n.File()) {
		t.Errorf("%d rounds; what it learnt changed nothing", rounds)
	}
	again, err := Begin(taught.File(), 0, 0)
	if err != nil || !bytes.Equal(again.File(), taught.File()) {
		t.Errorf("a file does not go on as it was: %v", err)
	}
	if _, err := Begin([]byte("rubbish"), 0, 0); err == nil {
		t.Error("rubbish is a network")
	}
}

// The plain count beats whoever plays anything; a player against itself by the same dice comes out even.
func TestMeasuring(t *testing.T) {
	t.Parallel()
	const pairs = 40
	r := Measure(pairs, 4, 3, func() (Player, Player) { return By(Plain), anyone })
	if r.Games != 2*pairs || r.Won < pairs*3/2 || r.Points < 0.5 || r.Error <= 0 || r.Gammons == 0 {
		t.Errorf("%+v", r)
	}
	n, _ := Begin(nil, 5, 2)
	if one, several := Measure(4, 1, 3, Two(n, Plain)), Measure(4, 4, 3, Two(n, Plain)); one != several {
		t.Errorf("a network shared by several gives %+v, alone %+v", several, one)
	}
	even := Measure(pairs, 3, 3, Two(Plain, Plain))
	if even.Won != pairs || math.Abs(even.Points) > 1e-9 {
		t.Errorf("against itself: %+v", even)
	}
}
