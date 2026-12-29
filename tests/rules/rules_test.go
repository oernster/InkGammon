// Package rules compares the rules of a turn with others written apart from them: one here that tries every order
// of every step, one of another program's making in a file.
package rules

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"inkgammon/internal/domain/gammon"
)

var (
	// long asks for a hundred times as many positions, run by hand before a release.
	long = flag.Bool("long", false, "compare the two makings of the rules over many more positions")
	// against names a file of positions with what another program found in them.
	against = flag.String("against", "", "compare with the turns another program found, a position a line")
)

// row is a board as one line of 28 places: a point holds more than 0 for the side to move and less for the
// other. It shares nothing with the rules but the numbers of the places.
type row struct {
	points         [25]int // from the mover's 1 point, at 1
	bar, rest      int     // the mover's and the other's on the bar
	off, otherGone int
}

func laid(p gammon.Position) (r row) {
	for i := 1; i < 25; i++ {
		r.points[i] = int(p.Own[i]) - int(p.Other[25-i])
	}
	r.bar, r.rest, r.off, r.otherGone = int(p.Own[25]), int(p.Other[25]), int(p.Own[0]), int(p.Other[0])
	return r
}

// tried moves a checker, if it may, by the letter of R-05 to R-20.
func (r row) tried(from, die int) (row, string, bool) {
	if from == 25 {
		if r.bar == 0 {
			return r, "", false
		}
		r.bar--
	} else {
		if r.bar > 0 || r.points[from] <= 0 {
			return r, "", false
		}
		r.points[from]--
	}
	to := from - die
	if to >= 1 {
		if r.points[to] < -1 {
			return r, "", false
		}
		hit := r.points[to] == -1
		if hit {
			r.points[to] = 0
			r.rest++
		}
		r.points[to]++
		return r, gammon.Step{From: from, To: to, Hit: hit}.Text(), true
	}
	outside, further := r.bar, 0
	for i := 7; i < 25; i++ {
		outside += max(0, r.points[i])
	}
	for i := from + 1; i < 7; i++ {
		further += max(0, r.points[i])
	}
	if from > 6 || outside > 0 || to < 0 && further > 0 {
		return r, "", false
	}
	r.off++
	return r, gammon.Step{From: from}.Text(), true
}

// played is one order of steps made until no die is left that can be used.
type played struct {
	dice []int
	path string
	end  row
}

// slowly makes every order of every step, then keeps what the rules allow as a whole.
func slowly(p gammon.Position, r gammon.Roll) (ends map[row]bool, paths map[string]bool) {
	orders := [][]int{{r.High, r.High, r.High, r.High}}
	if r.High != r.Low {
		orders = [][]int{{r.High, r.Low}, {r.Low, r.High}}
	}
	var all []played
	var walk func(at row, dice, used []int, path []string)
	walk = func(at row, dice, used []int, path []string) {
		all = append(all, played{slices.Clone(used), strings.Join(path, " "), at})
		if len(dice) == 0 {
			return
		}
		for from := 25; from > 0; from-- {
			if next, step, ok := at.tried(from, dice[0]); ok {
				walk(next, dice[1:], append(slices.Clone(used), dice[0]), append(slices.Clone(path), step))
			}
		}
	}
	most, largest := 0, 0
	for _, dice := range orders {
		walk(laid(p), dice, nil, nil)
	}
	for _, a := range all {
		most = max(most, len(a.dice))
	}
	for _, a := range all {
		if len(a.dice) == 1 {
			largest = max(largest, a.dice[0])
		}
	}
	ends, paths = map[row]bool{}, map[string]bool{}
	for _, a := range all {
		whole := len(a.dice) == most && (most != 1 || a.dice[0] == largest)
		if whole || a.end.off == 15 {
			ends[a.end], paths[a.path] = true, true
		}
	}
	return ends, paths
}

// chosen is a position of chance: spread wide or close to home, with and without checkers off or on the bar.
func chosen(r *rand.Rand) gammon.Position {
	var p gammon.Position
	far := []int{6, 12, 24}[r.IntN(3)]
	for i, side := range []*gammon.Checkers{&p.Own, &p.Other} {
		side[gammon.Off] = int8([]int{0, 0, 5, 10, 13, 14}[r.IntN(6)])
		for n := int(side[gammon.Off]); n < gammon.Each; {
			at := 1 + r.IntN(far)
			if r.IntN(25) == 0 {
				at = gammon.Bar
			}
			if at == gammon.Bar || i == 0 || p.Own[gammon.Facing(at)] == 0 {
				side[at]++
				n++
			}
		}
	}
	return p
}

// ways are all turns that can be made step by step, by their texts.
func ways(t gammon.Turn, path []string, out map[string]bool) {
	if t.Complete() {
		out[strings.Join(path, " ")] = true
	}
	for _, s := range t.Next() {
		next, _ := t.Step(s)
		ways(next, append(slices.Clip(path), s.Text()), out)
	}
}

// FR-026, NFR-RULES-001: the same final positions as every order tried, on positions of chance; on some of
// them the same turns step by step.
func TestTheTwoMakingsAgree(t *testing.T) {
	t.Parallel()
	const seeds, each, stepwise = 8, 1250, 10
	positions := each
	if *long {
		positions *= 100
	}
	for seed := range uint64(seeds) {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 1))
			for i := range positions {
				p := chosen(r)
				roll, _ := gammon.Thrown(1+r.IntN(gammon.Faces), 1+r.IntN(gammon.Faces))
				turn := gammon.Begin(p, roll)
				ends, paths := slowly(p, roll)
				got := turn.Ends()
				for _, e := range got {
					if err := e.Check(); err != nil || !ends[laid(e.Position)] {
						t.Fatalf("%v, %s: %s is no turn, %v", p, roll.Text(), gammon.Text(e.Steps), err)
					}
				}
				if len(got) != len(ends) {
					t.Fatalf("%v, %s: %d final positions, want %d", p, roll.Text(), len(got), len(ends))
				}
				if i%stepwise != 0 {
					continue
				}
				made := map[string]bool{}
				ways(turn, nil, made)
				if len(made) != len(paths) {
					t.Fatalf("%v, %s: %d turns, want %d", p, roll.Text(), len(made), len(paths))
				}
				for path := range made {
					if !paths[path] {
						t.Fatalf("%v, %s: %s is no turn", p, roll.Text(), path)
					}
				}
			}
		})
	}
}

// digest is the same for the same set of texts.
func digest(texts []string) string {
	slices.Sort(texts)
	sum := sha256.Sum256([]byte(strings.Join(texts, "\n")))
	return hex.EncodeToString(sum[:8])
}

func placed(p gammon.Position) string {
	var out strings.Builder
	for _, side := range []gammon.Checkers{p.Own, p.Other} {
		for _, n := range side {
			out.WriteByte('a' + byte(n))
		}
	}
	return out.String()
}

// Another program's turns, run by hand: each line is the position, the roll and the digests of its final
// positions and of its turns.
func TestAgainstAnotherProgram(t *testing.T) {
	if *against == "" {
		t.Skip("no file is named")
	}
	f, err := os.Open(*against)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	lines, wrong := 0, 0
	for scan := bufio.NewScanner(f); scan.Scan(); lines++ {
		words := strings.Fields(scan.Text())
		var p gammon.Position
		for i := range gammon.Bar + 1 {
			p.Own[i], p.Other[i] = int8(words[0][i]-'a'), int8(words[0][i+gammon.Bar+1]-'a')
		}
		roll, err := gammon.ReadRoll(words[1])
		if err != nil {
			t.Fatal(err)
		}
		turn := gammon.Begin(p, roll)
		var ends, paths []string
		for _, e := range turn.Ends() {
			ends = append(ends, placed(e.Position))
		}
		made := map[string]bool{}
		ways(turn, nil, made)
		for path := range made {
			paths = append(paths, path)
		}
		if digest(ends) != words[2] || digest(paths) != words[3] {
			if wrong++; wrong < 10 {
				t.Errorf("%s: %d final positions and %d turns", scan.Text(), len(ends), len(paths))
			}
		}
	}
	t.Logf("%d positions compared, %d differ", lines, wrong)
	if lines == 0 {
		t.Error("the file is empty")
	}
}
