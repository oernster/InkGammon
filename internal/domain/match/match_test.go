package match

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"inkgammon/internal/domain/gammon"
)

// after is a match after actions written as they are kept, a comma between them.
func after(t *testing.T, o Options, texts string) Match {
	t.Helper()
	m, err := Replay(o, strings.Split(texts, ", "))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// then is a match after some more.
func then(t *testing.T, m Match, texts ...string) Match {
	t.Helper()
	for _, text := range texts {
		a, err := Read(text)
		if err != nil {
			t.Fatal(err)
		}
		if m, err = m.Play(a); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

// refused is why an action cannot be done; the match is to stay as it was.
func refused(t *testing.T, m Match, text string) error {
	t.Helper()
	a, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	left, err := m.Play(a)
	if err == nil {
		t.Errorf("%q can be done", text)
	}
	if left.Phase() != m.Phase() || left.made != m.made {
		t.Errorf("%q changed something", text)
	}
	return err
}

const (
	five  = "opening 6-1, 13/7 8/7" // Player 2 is then to roll
	begun = "opening 6-1"
)

// FR-021, FR-022, FR-039.
func TestTheOpeningRoll(t *testing.T) {
	t.Parallel()
	m, err := New(Options{Length: 5})
	if err != nil {
		t.Fatal(err)
	}
	if m.Phase() != Opening || m.Turn() != None || m.Acts() != None || m.Winner() != None || m.Board() != board(gammon.Start(), First) {
		t.Errorf("a match begins as %+v", m)
	}
	m = then(t, m, "opening 3-5")
	if m.Phase() != Rolled || m.Turn() != Second || m.Acts() != Second || m.Roll() != (gammon.Roll{High: 5, Low: 3}) {
		t.Errorf("after 3 and 5 it is the turn of %d with %s", m.Turn(), m.Roll().Text())
	}
	m = after(t, Options{Length: 5}, "opening 4-4, opening 2-2, opening 6-1")
	if g := m.Game(); m.Turn() != First || len(g.Ties) != 2 || g.Ties[0].Text() != "4-4" || g.Ties[1].Text() != "2-2" || len(g.Book) != 1 || g.Book[0].Text() != "6-1" {
		t.Errorf("the throws are kept as %v and %v", g.Ties, g.Book)
	}
	if err := refused(t, m, "6-1"); !errors.Is(err, ErrNow) {
		t.Errorf("a further roll: %v", err)
	}
	if m.MayDouble() {
		t.Error("a double with the first roll thrown")
	}
}

// FR-053, FR-054, FR-055.
func TestTheCube(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 9}, five)
	if !m.MayDouble() || m.Cube() != (Cube{1, None}) || m.Offered() != 2 || !m.HasCube() {
		t.Errorf("before the first double: %+v", m.Cube())
	}
	offered := then(t, m, "double")
	if offered.Phase() != Doubled || offered.Acts() != First || offered.Turn() != Second || offered.MayResign() {
		t.Errorf("an offer waits for %d", offered.Acts())
	}
	for _, text := range []string{"double", "6-4", "accept", "next game", "back to turn 1"} {
		if err := refused(t, offered, text); !errors.Is(err, ErrNow) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if back := then(t, offered, "withdraw"); back.Phase() != ToRoll || back.Cube() != m.Cube() || !back.MayDouble() {
		t.Error("an offer withdrawn leaves something")
	}
	taken := then(t, offered, "take")
	if taken.Cube() != (Cube{2, First}) || taken.Turn() != Second || taken.Phase() != ToRoll || taken.MayDouble() {
		t.Errorf("a double taken: %+v", taken.Cube())
	}
	again := then(t, taken, "6-4", "13/7 24/20", "double")
	if again.Offered() != 4 {
		t.Errorf("offered at %d", again.Offered())
	}
	if four := then(t, again, "take"); four.Cube() != (Cube{4, Second}) || four.Turn() != First || four.MayDouble() {
		t.Errorf("taken at 4: %+v", four.Cube())
	}
	passed := then(t, again, "pass")
	want := Result{Winner: First, Level: gammon.Single, How: Passed, Cube: 2, Points: 2}
	if *passed.Game().Result != want || passed.Score() != [2]int{2, 0} || passed.Phase() != GameOver || passed.Turn() != None {
		t.Errorf("passed: %+v", *passed.Game().Result)
	}
}

// FR-055: the table's cases of a cube that can bring nothing more.
func TestDeadCubes(t *testing.T) {
	t.Parallel()
	for points, may := range map[int]bool{2: true, 3: false} {
		m := after(t, Options{Length: 5}, "opening 1-6, 13/7 8/7, double, take, 6-1, 13/7 8/7")
		m.score = [2]int{points, 0}
		m.cube = Cube{2, First}
		m.turn = First
		if m.MayDouble() != may {
			t.Errorf("at %d of 5 with a cube at 2 a double is %v", points, m.MayDouble())
		}
	}
	m := after(t, Options{Length: One}, five)
	if m.HasCube() || m.MayDouble() {
		t.Error("one game has a cube")
	}
	if m := after(t, Options{Length: 1}, five); m.HasCube() || m.MayDouble() || m.Game().Crawford {
		t.Error("a match to 1 has a cube")
	}
	if err := refused(t, m, "double"); !errors.Is(err, ErrNow) {
		t.Errorf("a double without a cube: %v", err)
	}
}

// FR-056, FR-058: the table A.4.
func TestTheCrawfordGame(t *testing.T) {
	t.Parallel()
	m, _ := New(Options{Length: 5})
	for i, c := range []struct {
		loser, level string
		score        [2]int
		cube         bool
	}{
		{"2", "gammon", [2]int{2, 0}, true},
		{"1", "single game", [2]int{2, 1}, true},
		{"2", "gammon", [2]int{4, 1}, true},
		{"1", "single game", [2]int{4, 2}, false},
		{"1", "gammon", [2]int{4, 4}, true},
		{"2", "gammon", [2]int{6, 4}, true},
	} {
		if i > 0 {
			if crawford := i == 3; m.CrawfordNext() != crawford || m.Phase() != GameOver {
				t.Errorf("after game %d the next is a Crawford game: %v", i, m.CrawfordNext())
			}
			m = then(t, m, "next game")
		}
		if m.Phase() != Opening || m.Cube() != (Cube{1, None}) || m.Board() != board(gammon.Start(), First) || len(m.Game().Book) != 0 {
			t.Errorf("game %d begins otherwise", i+1)
		}
		opening := "opening 1-6"
		if i == 4 { // Player 2 is then to roll, for whom the cube is not dead
			opening = begun
		}
		m = then(t, m, opening, "13/7 8/7")
		if m.HasCube() != c.cube || m.Game().Crawford == c.cube {
			t.Errorf("game %d has a cube: %v", i+1, m.HasCube())
		}
		if may := c.cube && i < 5; m.MayDouble() != may {
			t.Errorf("game %d: a double is %v", i+1, m.MayDouble())
		}
		m = then(t, m, "player "+c.loser+" resigns a "+c.level, "accept")
		if m.Score() != c.score {
			t.Errorf("after game %d it is %v, want %v", i+1, m.Score(), c.score)
		}
	}
	if m.Phase() != Over || m.Winner() != First || len(m.Games()) != 6 || m.CrawfordNext() {
		t.Errorf("the match ends with %d as its winner", m.Winner())
	}
	for _, text := range []string{"next game", "stopped", "opening 6-1", "player 1 resigns a gammon"} {
		if err := refused(t, m, text); !errors.Is(err, ErrNow) {
			t.Errorf("%q after the end: %v", text, err)
		}
	}
}

// FR-057: points beyond the length are shown as they were won.
func TestPoints(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, five)
	m.score = [2]int{0, 4}
	m.cube = Cube{2, Second}
	m = then(t, m, "player 1 resigns a gammon", "accept")
	if r := m.Game().Result; m.Score() != [2]int{0, 8} || m.Phase() != Over || m.Winner() != Second || r.Points != 4 || r.How != Resigned {
		t.Errorf("it ends at %v with %+v", m.Score(), r)
	}
}

// FR-030: the table A.3, borne off to the last checker.
func TestGamesWon(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		loser  string
		cube   int
		points int
	}{{"14x1", 1, 1}, {"6x15", 1, 2}, {"6x14 bar1", 1, 3}, {"6x14 19x1", 2, 6}, {"6x14 18x1", 2, 4}, {"6x13 bar1", 4, 4}} {
		p, err := gammon.Set("2x1", c.loser)
		if err != nil {
			t.Fatal(err)
		}
		m := after(t, Options{Length: 25}, "opening 1-6, 13/7 8/7, 2-1")
		m.board, m.turn, m.cube = board(p, First), First, Cube{c.cube, None}
		m = then(t, m, "2/off")
		if r := *m.Game().Result; r.Points != c.points || r.How != Borne || r.Winner != First || r.Cube != c.cube {
			t.Errorf("%s with the cube at %d: %+v", c.loser, c.cube, r)
		}
	}
	m := after(t, Options{}, five+", player 2 resigns a backgammon, accept")
	if m.Phase() != Over || m.Winner() != First || m.Score() != [2]int{3, 0} {
		t.Error("one game does not end")
	}
}

// FR-059, FR-060.
func TestResigning(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, begun)
	offered := then(t, m, "player 2 resigns a gammon")
	if side, level := offered.Resignation(); offered.Phase() != Resigning || offered.Acts() != First || side != Second || level != gammon.Gammon || offered.MayResign() {
		t.Errorf("%d resigns a %s", side, level.Name())
	}
	if back := then(t, offered, "refuse"); back.Phase() != Rolled || back.Turn() != First || back.Roll() != m.Roll() || back.Board() != m.Board() {
		t.Error("a refusal changes the game")
	}
	rated := after(t, Options{Length: 5, Rated: true}, begun)
	if err := refused(t, rated, "player 2 resigns a gammon"); rated.MayResign() || !errors.Is(err, ErrNow) {
		t.Errorf("resigned in a rated match with contact: %v", err)
	}
	p, err := gammon.Set("12x15", "12x15")
	if err != nil {
		t.Fatal(err)
	}
	if rated.board = board(p, First); !rated.MayResign() {
		t.Error("no resignation once the sides have passed each other")
	}
}

// FR-063: stopped by both, a match has no winner.
func TestAMatchStopped(t *testing.T) {
	t.Parallel()
	for _, texts := range []string{"stopped", begun + ", stopped", five + ", double, stopped", five + ", double, pass, stopped"} {
		m := after(t, Options{Length: 5}, texts)
		if m.Phase() != Over || m.Winner() != None || m.Turn() != None {
			t.Errorf("%s: %+v", texts, m)
		}
	}
}

func TestLengths(t *testing.T) {
	t.Parallel()
	for length, good := range map[int]bool{-1: false, 0: true, 1: true, 25: true, 26: false} {
		_, err := New(Options{Length: length})
		if errors.Is(err, ErrOptions) == good {
			t.Errorf("a match to %d: %v", length, err)
		}
		if _, again := Replay(Options{Length: length}, nil); (err == nil) != (again == nil) {
			t.Errorf("a match to %d replayed: %v", length, again)
		}
	}
}

// No match is changed by two different actions from it.
func TestAMatchIsNeverChanged(t *testing.T) {
	t.Parallel()
	m := after(t, Options{Length: 5}, five+", 6-4, 13/7 24/20, 3-1, 24/21 21/20, 5-5, 13/8(2) 8/3(2), 2-1")
	back := then(t, m, "back to turn 2")
	one, two := then(t, back, "13/7 24/20"), then(t, back, "13/7 13/9")
	if len(m.Game().Turns) != 4 || len(back.Game().Turns) != 1 || slices.Equal(one.Game().Turns[1].Steps, two.Game().Turns[1].Steps) {
		t.Error("two turns from one match touch each other")
	}
	if m.Game().Turns[1].After != one.Game().Turns[1].After || m.Game().Turns[1].After == two.Game().Turns[1].After {
		t.Error("a turn of the first match became another")
	}
}
