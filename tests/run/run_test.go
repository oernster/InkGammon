// Package run has the whole app run on a screen a test taps.
package run

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgammon"
	"inkgammon/internal/application"
	"inkgammon/internal/application/sample"
	"inkgammon/internal/infrastructure/weights"
	"inkgammon/internal/ui/look"
	"inkgammon/internal/ui/paint"
)

func starts(t *testing.T, k *sample.Kit) *deskkit.Rig {
	t.Helper()
	files := screens.Files{Manifest: inkgammon.Manifest, Logo: inkgammon.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	mind, err := application.NewMind(weights.File)
	if err != nil {
		t.Fatal(err)
	}
	return deskkit.Runs(t, paint.New(f, art, info.About).App(k.Desk, application.NewThinker(mind, time.After).Think), files, func() (string, int) {
		v := k.Table()
		return v.Said, len(k.Last().Moves)
	})
}

// FR-040, FR-064 and FR-069: a person's turn by taps with its steps, then the computer's own with its network. The
// tablet is kept awake only while it thinks: the rig holds that nothing is left held.
func TestATurnIsAnswered(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, 7))
	k.Next = []int{3, 1, 6, 4}
	r := starts(t, k)
	r.Taps(application.Roll, 0)
	r.Sees("the opening roll", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Player 1 threw 3") })
	for _, at := range []int{8, 5, 6, 5} {
		r.Taps(application.Point, at)
	}
	r.Sees("the whole turn", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Both dice are used.") })
	r.Taps(application.Done, 0)
	r.Sees("its roll and its turn", func(s deskkit.Seen) bool { return s.Moves == 4 && strings.HasPrefix(s.Said, "Player 1: roll") })
}

// FR-006: turned in the middle of a turn, its steps are still there and the points of the new layout answer.
func TestTurnedInTheMiddleOfATurn(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	k.Next = []int{3, 1}
	r := starts(t, k)
	r.Taps(application.Roll, 0)
	r.Sees("the opening roll", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Player 1 threw 3") })
	r.Taps(application.Point, 8)
	r.Taps(application.Point, 5)
	r.Sees("one step", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Player 1 has the 1 left") })
	r.Panel.Turn(t, surface.Portrait)
	r.Sees("the other layout", func(s deskkit.Seen) bool {
		return s.Size.Y > s.Size.X && strings.HasPrefix(s.Said, "Player 1 has the 1 left")
	})
	r.Taps(application.Point, 6)
	r.Taps(application.Point, 5)
	r.Sees("the whole turn", func(s deskkit.Seen) bool { return strings.HasPrefix(s.Said, "Both dice are used.") })
}

// FR-007 and FR-063: the corner menu has the match's own rows after the shared ones.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses()
	r := starts(t, k)
	acts, labels := k.Extras()
	if len(acts) != 2 || labels[1] != "Stop this match" {
		t.Fatalf("%v", labels)
	}
	n := r.Panel.Now().Whole
	r.Taps(gamedesk.Menu, 0)
	r.Sees("the menu", func(s deskkit.Seen) bool { return s.Whole > n })
}
