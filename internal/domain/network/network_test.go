package network

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
)

func chance() func() float64 { return rand.New(rand.NewPCG(3, 4)).Float64 }

// some are positions of a game played at random, each side in turn about to roll, the last one over.
func some() (out []gammon.Position) {
	r := rand.New(rand.NewPCG(5, 6))
	p := gammon.Start()
	for !p.Turned().Won() {
		out = append(out, p)
		roll, _ := gammon.Thrown(1+r.IntN(gammon.Faces), 1+r.IntN(gammon.Faces))
		ends := gammon.Begin(p, roll).Ends()
		p = ends[r.IntN(len(ends))].Turned()
	}
	return append(out, p)
}

func TestAFileComesBackTheSame(t *testing.T) {
	t.Parallel()
	n := New(7, chance())
	file := n.File()
	if !strings.HasPrefix(string(file), "inkgammon network 1\n237 7 6\n") {
		t.Errorf("it begins %q", file[:30])
	}
	back, err := Read(file)
	if err != nil || back.Hidden() != 7 || !bytes.Equal(back.File(), file) {
		t.Fatalf("%v", err)
	}
	at := some()
	if a, b := n.Judge(at), back.Judge(at); !slices.Equal(a, b) {
		t.Error("it judges otherwise")
	}
}

func TestADamagedFile(t *testing.T) {
	t.Parallel()
	good := New(2, chance()).File()
	head := len("inkgammon network 1\n237 2 6\n")
	nan := slices.Clone(good)
	binary.LittleEndian.PutUint32(nan[head:], math.Float32bits(float32(math.Inf(1))))
	for what, file := range map[string][]byte{
		"empty":           nil,
		"another title":   append([]byte("x"), good...),
		"no numbers":      []byte("inkgammon network 1\nabc\n"),
		"one line":        []byte("inkgammon network 1\n237 2 6"),
		"other inputs":    []byte("inkgammon network 1\n236 2 6\n"),
		"no hidden units": []byte("inkgammon network 1\n237 0 6\n"),
		"too many":        []byte("inkgammon network 1\n237 100000 6\n"),
		"cut short":       good[:len(good)-1],
		"longer":          append(slices.Clone(good), 0),
		"no number":       nan,
	} {
		if n, err := Read(file); !errors.Is(err, ErrFile) || n != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// Known by hand: one hidden unit that hears of the pips ahead alone.
func TestWorkedOutByHand(t *testing.T) {
	t.Parallel()
	n := empty(1)
	n.in[aheadAt], n.first[0] = 2, 0.5
	n.out[0], n.last[3] = 1, 0.25
	p, err := gammon.Set("6x5", "6x5 1x10") // 40 against 30 pips: 0.2 ahead of the 50 that count as 1
	if err != nil {
		t.Fatal(err)
	}
	c := n.Judge([]gammon.Position{p, p.Turned()})
	hidden := 2*0.2 + 0.5
	all := math.Exp(hidden) + math.Exp(0.25) + 4
	if got, want := float64(c[0][0]), math.Exp(hidden)/all; math.Abs(got-want) > 1e-6 {
		t.Errorf("won %v, want %v", got, want)
	}
	if got, want := float64(c[1][0]), math.Exp(0.5-0.4); math.Abs(got-want/(want+math.Exp(0.25)+4)) > 1e-6 {
		t.Errorf("turned: %v", got)
	}
}

func TestFacts(t *testing.T) {
	t.Parallel()
	p, err := gammon.Set("bar1 6x5 5x2 4x2 2x1", "24x2 13x5 8x3 6x5")
	if err != nil {
		t.Fatal(err)
	}
	is := map[int]float32{}
	for _, f := range facts(p, nil) {
		if _, twice := is[f.at]; twice || f.at >= Inputs {
			t.Errorf("fact %d is told twice, else there is none", f.at)
		}
		is[f.at] = f.is
	}
	for what, c := range map[string]struct {
		at   int
		want float32
	}{
		"one on the bar":     {steps * (gammon.Bar - 1), 1},
		"no second there":    {steps*(gammon.Bar-1) + 1, 0},
		"three on 6":         {steps*5 + 2, 1},
		"two more":           {steps*5 + 3, 1},
		"four off":           {offAt, 4. / 15},
		"some are off":       {noneAt, 0},
		"three points held":  {homeAt + 3, 1},
		"in a row":           {rowAt + 3, 1},
		"the other has none": {perSide + noneAt, 1},
		"all its pips":       {perSide + pipsAt, 1},
		"still to pass":      {passAt, 24. / 25},
		"not free":           {freeAt, 0},
	} {
		if is[c.at] != c.want {
			t.Errorf("%s: %v, want %v", what, is[c.at], c.want)
		}
	}
	race, _ := gammon.Set("6x5", "6x5")
	if fs := facts(race, nil); !slices.Contains(fs, fact{freeAt, 1}) {
		t.Error("a race is not told as one")
	}
}

// A game over needs no network; all else it gives are chances.
func TestItJudgesSoundly(t *testing.T) {
	t.Parallel()
	n, at := New(9, chance()), some()
	want := n.Judge(at)
	for i, c := range want {
		if !c.Sound() {
			t.Fatalf("%v gives %v", at[i], c)
		}
	}
	if known, _ := judge.Known(at[len(at)-1]); want[len(want)-1] != known {
		t.Error("the end is judged, not known")
	}
}

// It learns: after many times the same game its positions are judged as the game went.
func TestItLearns(t *testing.T) {
	t.Parallel()
	n := New(10, chance())
	at := some()
	l := Lesson{At: at[:len(at)-1]}
	l.End, _ = judge.Known(at[len(at)-1])
	first := l.At[0]
	want := l.End // for the side that would have rolled next
	if len(l.At)%2 == 1 {
		want = want.Turned()
	}
	before := n.Judge([]gammon.Position{first})[0]
	own := n.Copy()
	for range 200 {
		own.Learn(l, 0.01, 0.5)
	}
	after := own.Judge([]gammon.Position{first})[0]
	if (after.Points()-before.Points())*want.Points() <= 0 {
		t.Errorf("from %v to %v points, the game gave %v", before.Points(), after.Points(), want.Points())
	}
	if n.Judge([]gammon.Position{first})[0] != before {
		t.Error("the one it was copied from learned as well")
	}
	mean := Mean([]*Network{n, own})
	if got, want := mean.last[0], (n.last[0]+own.last[0])/2; math.Abs(float64(got-want)) > 1e-6 {
		t.Errorf("the mean is %v, want %v", got, want)
	}
}
