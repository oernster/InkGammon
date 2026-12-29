package application_test

import (
	"strings"
	"testing"

	. "inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/domain/gammon"
)

// FR-028 and FR-040 by taps, each step looked at: where a checker can go off the page names the number that takes it.
func TestDoneOnlyWhenComplete(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for thrown := range 6 {
		k := begins(tap(SetLength, oneGame))
		k.Thrown = thrown
		stepsThrough(t, k, seen)
	}
	if !seen["off"] || !seen["left"] {
		t.Errorf("seen: %v", seen)
	}
}

// stepsThrough plays a game to its end by taps.
func stepsThrough(t *testing.T, k *sample.Kit, seen map[string]bool) {
	t.Helper()
	for !k.Last().Over() {
		k.Do(Roll, 0)
		b := k.Table().Board
		roll, _ := gammon.Thrown(b.Dice[0].Value, b.Dice[1].Value)
		ends := gammon.Begin(b.At.For(b.Acts), roll).Ends()
		for _, s := range ends[len(ends)-1].Steps {
			has(t, k, false, Done)
			moves := len(k.Last().Moves)
			k.Do(Done, 0)
			if len(k.Last().Moves) != moves {
				t.Fatalf("a turn that is not complete ends: %s", k.Text())
			}
			if s.From != gammon.Bar {
				k.Do(Point, s.From)
			}
			if s.To == gammon.Off {
				says(t, k, " takes a checker off.")
				seen["off"] = true
			}
			k.Do(Point, s.To)
		}
		if said := k.Table().Said; strings.HasPrefix(said, "No more can be played.") {
			seen["left"] = true
		}
		k.Do(Done, 0)
	}
}
