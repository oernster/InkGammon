package gammon

import "testing"

// FR-042: a tap on a checker that cannot move. The turn is written with the steps already made after it.
func TestWhyNot(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at, made string
		from     int
		want     string
	}{
		{worked[2].at, NoStep, 24, ""},
		{worked[2].at, NoStep, 13, "After 13/7 the 4 could not be played. Both numbers have to be used."},
		{worked[2].at, NoStep, 12, "None of your checkers is on 12."},
		{worked[2].at, NoStep, Bar, "None of your checkers is on the bar."},
		{worked[2].at, NoStep, 99, "None of your checkers is on 99."},
		{worked[2].at, NoStep, Off, "A checker that is off stays off."},
		{worked[2].at, "24/18 18/14", 14, "Both dice are used."},
		{worked[8].at, NoStep, 13, "First enter the checker that waits on the bar."},
		{worked[11].at, NoStep, 13, "First enter the checkers that wait on the bar."},
		{worked[24].at, "2/off(2)", 2, "The game is won."},
		{worked[10].at, NoStep, Bar, "The 6 leads to 19, which is closed."},
		{worked[6].at, NoStep, 24, "The 6 leads to 18, which is closed. The 4 leads to 20, which is closed."},
		{"24x1 13x1 | 23x2 18x2 2x2 | 6-6", "24/18", 13, "The 6 leads to 7, which is closed."},
		{"24x1 1x14 | 13x2 5x2 | 6-3", NoStep, 1, "No checker goes off before all are in the home board."},
		{"6x4 1x1 | 2x2 | 3-2", NoStep, 1, "A 3 takes a checker off 1 only while none stands behind it. A 2 takes a checker off 1 only while none stands behind it."},
		{theStart + " | 1-1", "24/23(2) 8/7(2)", 6, "All four are used."},
	} {
		if got := made(t, begun(t, c.at), c.made).WhyNot(c.from); got != c.want {
			t.Errorf("%s, %s, %d: %q, want %q", c.at, c.made, c.from, got, c.want)
		}
	}
}

// FR-042: a tap on a place where the chosen checker cannot go.
func TestWhyNotTo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at       string
		from, to int
		want     string
	}{
		{worked[2].at, 24, 18, ""},
		{worked[2].at, 13, 7, "After 13/7 the 4 could not be played. Both numbers have to be used."},
		{worked[28].at, 24, 20, "Only one of the numbers can be played, so it has to be the larger, the 6."},
		{"24x1 | 5x1 | 6-4", 24, 14, "One way to 14 hits and another does not, so go one step at a time."},
		{worked[2].at, 24, 25, "A checker moves only towards your 1 point."},
		{worked[2].at, 24, 24, "A checker moves only towards your 1 point."},
		{worked[2].at, 24, -1, "A checker moves only towards your 1 point."},
		{worked[2].at, 24, 17, "No number left leads from 24 to 17."},
		{worked[8].at, Bar, 20, "No number left leads from the bar to 20."},
		{worked[8].at, Bar, 19, "The 6 leads to 19, which is closed."},
		{worked[18].at, 6, Off, "After 6/off the 4 could not be played. Both numbers have to be used."},
		{worked[2].at, 24, Off, "No checker goes off before all are in the home board."},
		{"6x2 | 1x2 | 2-1", 6, Off, "No number left takes a checker off 6."},
	} {
		if got := begun(t, c.at).WhyNotTo(c.from, c.to); got != c.want {
			t.Errorf("%s, %d to %d: %q, want %q", c.at, c.from, c.to, got, c.want)
		}
	}
}

// FR-029.
func TestWhyStuck(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ at, made, want string }{
		{worked[1].at, NoStep, ""},
		{worked[10].at, NoStep, "No step: every point of the home board is closed."},
		{worked[6].at, NoStep, "No step: neither the 6 nor the 4 can be played."},
		{"24x1 | 4x2 | 3-3", NoStep, "No step: the 3 cannot be played."},
		{"bar1 | 4x2 | 4-4", NoStep, "No step: the 4 cannot be played."},
		{worked[9].at, "bar/23", "The 6 cannot be played."},
		{worked[5].at, "24/21 21/18 18/15", "No further 3 can be played."},
		{worked[2].at, "24/18 18/14", ""},
		{worked[24].at, "2/off(2)", ""},
	} {
		if got := made(t, begun(t, c.at), c.made).WhyStuck(); got != c.want {
			t.Errorf("%s, %s: %q, want %q", c.at, c.made, got, c.want)
		}
	}
}
