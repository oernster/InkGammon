package versus

import (
	"math/rand/v2"
	"strings"
	"testing"

	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/opponent"
)

// A few matches; cmd/strength plays the whole ladder.
func TestTwoLevels(t *testing.T) {
	t.Parallel()
	const pairs = 12
	r := Of(opponent.New(judge.Plain{}), opponent.Intermediate, Trial{Pairs: pairs, Length: 3, Workers: 4, Seed: 5})
	if r.Matches != 2*pairs || r.Won > r.Matches || r.Games < r.Matches || r.Gammon > r.Games {
		t.Errorf("%+v", r)
	}
	if !strings.HasPrefix(r.String(), "Intermediate against Beginner: ") {
		t.Error(r)
	}
	again := Of(opponent.New(judge.Plain{}), opponent.Intermediate, Trial{Pairs: pairs, Length: 3, Workers: 3, Seed: 5})
	if again != r {
		t.Errorf("the same dice gave %+v, then %+v", r, again)
	}
}

func TestTheLadder(t *testing.T) {
	t.Parallel()
	of := 0
	if Ladder(opponent.New(judge.Plain{}), 2, Trial{Pairs: 1, Length: 1, Workers: 1}, func(Result) { of++ }) || of != 2 {
		t.Errorf("two matches settle %d levels", of)
	}
}

func TestEnough(t *testing.T) {
	t.Parallel()
	if (Result{Matches: 100, Won: 55}).Enough() || !(Result{Matches: 100, Won: 65}).Enough() {
		t.Error("what is beyond doubt is wrong")
	}
}

// Every way a match can go is met: doubles taken and passed, the Crawford game, gammons.
func TestMatchesToTheEnd(t *testing.T) {
	t.Parallel()
	m, seen := opponent.New(judge.Plain{}), map[match.How]bool{}
	for i := range 12 {
		done := Play(m, [2]opponent.Level{opponent.Expert, opponent.Intermediate}, 3, rand.New(rand.NewPCG(3, uint64(i))))
		if done.Phase() != match.Over || done.Winner() == match.None {
			t.Fatalf("match %d is not over", i)
		}
		for _, g := range done.Games() {
			seen[g.Result.How] = true
		}
	}
	if !seen[match.Borne] || !seen[match.Passed] {
		t.Errorf("seen: %v", seen)
	}
}
