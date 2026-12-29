package kept

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/infrastructure/gamefiles"
	"remarkablepro-common/testkit"

	"inkgammon/internal/application"
)

func seven() uint64 { return 7 }

// run is the app on files, which a test may end at any moment by opening another on them.
type run struct {
	t      *testing.T
	folder string
	clock  *testkit.Clock
	log    testkit.Log
	dice   []int // that fall next
	*application.Desk
}

func opened(t *testing.T, folder string) *run {
	r := &run{t: t, folder: folder, clock: testkit.NewClock()}
	r.killed()
	return r
}

func (r *run) killed() {
	deps, state := In(r.folder, r.clock.Now, seven, &r.log)
	r.Desk = application.Open(deps, state, func() int {
		if len(r.dice) == 0 {
			r.t.Fatal("a die too many")
		}
		d := r.dice[0]
		r.dice = r.dice[1:]
		return d
	})
}

func (r *run) does(of ...tap.Tap) {
	for _, a := range of {
		r.Do(a.Do, a.At)
	}
}

// FR-002 to FR-004: whatever was done last is there after the app was ended at once, once and no more; the dice of a
// roll are never thrown again.
func TestStoppedBetweenDrawAndFrame(t *testing.T) {
	t.Parallel()
	r := opened(t, t.TempDir())
	r.does(tap.On(gamedesk.GoNew, 0), tap.On(gamedesk.Start, 0))
	r.dice = []int{3, 1, 6, 4}
	point := func(at int) tap.Tap { return tap.On(application.Point, at) }
	for _, acts := range [][]tap.Tap{
		{tap.On(application.Roll, 0)}, {point(8), point(5)}, {point(6), point(5)}, {tap.On(application.Done, 0)},
		{tap.On(application.Double, 0)}, {tap.On(application.Take, 0)}, {tap.On(application.Roll, 0)}, {point(24), point(18)},
	} {
		r.does(acts...)
		want := r.Table()
		r.killed()
		got := r.Table()
		if r.Page() != gamedesk.Play || got.Said != want.Said || got.Board.At != want.Board.At || got.Board.Cube != want.Board.Cube {
			t.Fatalf("page %v says %q, before it said %q", r.Page(), got.Said, want.Said)
		}
	}
	if len(r.dice) != 0 {
		t.Errorf("%v never fell", r.dice)
	}
}

// copied is a folder that holds what a release kept.
func copied(t *testing.T, release string) string {
	t.Helper()
	to := t.TempDir()
	if err := os.CopyFS(to, os.DirFS(filepath.Join("testdata", release))); err != nil {
		t.Fatal(err)
	}
	return to
}

// NFR-DATA-002: what each release kept opens in this one: a match with a roll and one step made, a finished one
// beside it.
func TestFilesOfEveryRelease(t *testing.T) {
	t.Parallel()
	releases, err := os.ReadDir("testdata")
	if err != nil || len(releases) == 0 {
		t.Fatal(len(releases), err)
	}
	for _, release := range releases {
		r := opened(t, copied(t, release.Name()))
		if r.Page() != gamedesk.Play || r.Note() != "" || r.Table().Said != "Player 2 has the 4 left. Tap a checker." || r.Table().Board.Cube.Value != 2 {
			t.Errorf("%s opens at page %v with %q, saying %q", release.Name(), r.Page(), r.Table().Said, r.Note())
		}
		if r.Do(gamedesk.GoHome, 0); r.Front().Games != "2 kept" {
			t.Errorf("%s has %s", release.Name(), r.Front().Games)
		}
		if r.Do(gamedesk.OpenGame, 1); r.Table().Said != "Player 1 wins the match, 2 to 0." {
			t.Errorf("%s: the finished one says %q", release.Name(), r.Table().Said)
		}
	}
}

// FR-005: a file that is damaged or tells of what the rules never came to is set aside, not lost.
func TestADamagedGameIsSetAside(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		file string
		harm func(string) string
	}{
		{gamefiles.StateFile, func(s string) string { return s[:len(s)/2] }},
		{"games/2.json", func(s string) string { return s[:len(s)/2] }},
		{"games/2.json", func(s string) string { return strings.Replace(s, "opening 3-1", "opening 3-2", 1) }},
	} {
		folder := copied(t, "1.0.0")
		at := filepath.Join(folder, filepath.FromSlash(c.file))
		body, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		harmed := c.harm(string(body))
		if harmed == string(body) {
			t.Fatalf("%s was not harmed", c.file)
		}
		if err := os.WriteFile(at, []byte(harmed), 0o600); err != nil {
			t.Fatal(err)
		}
		r := opened(t, folder)
		if r.Page() != gamedesk.Front || r.Note() == "" {
			t.Errorf("%s: page %v, saying %q", c.file, r.Page(), r.Note())
		}
		if c.file != gamefiles.StateFile && r.Front().Games != "1 kept" {
			t.Errorf("%s: the other is not there: %q", c.file, r.Front().Games)
		}
		beside, err := filepath.Glob(at + "*")
		kept := false
		for _, b := range beside {
			body, readErr := os.ReadFile(b)
			kept = kept || readErr == nil && string(body) == harmed
		}
		if err != nil || !kept {
			t.Errorf("%s was not kept: %q, %v", c.file, beside, err)
		}
	}
}

// NFR-LOG-001: no player's name reaches the log.
func TestTheLogNamesNobody(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	r := opened(t, folder)
	if err := os.WriteFile(filepath.Join(folder, gamefiles.StateFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.killed()
	if !r.log.Says("remembered") || r.log.Says("Player") {
		t.Error("the log does not say what happened, else it names a player")
	}
}
