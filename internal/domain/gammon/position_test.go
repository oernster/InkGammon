package gammon

import (
	"encoding/base64"
	"errors"
	"testing"
)

// ident is a position in the form other programs write: for the other side, then for the side to move, a bit
// for each checker on each point and a 0 after each point.
func ident(p Position) string {
	var bits [10]byte
	at := 0
	for _, side := range []Checkers{p.Other, p.Own} {
		for point := 1; point <= Bar; point++ {
			for range side[point] {
				bits[at/8] |= 1 << (at % 8)
				at++
			}
			at++
		}
	}
	return base64.RawStdEncoding.EncodeToString(bits[:])
}

// FR-020, FR-049.
func TestTheStart(t *testing.T) {
	t.Parallel()
	p := Start()
	if p.Own.Pips() != 167 || p.Other.Pips() != 167 || p.Turned() != p || p.Check() != nil {
		t.Errorf("the start is %v", p)
	}
	if got := ident(p); got != "4HPwATDgc/ABMA" {
		t.Errorf("its ID is %s", got)
	}
	waits, err := Set("bar1 1x1", "1x2")
	if err != nil || waits.Own.Pips() != 26 || waits.Own[Off] != 13 {
		t.Errorf("a checker on the bar: %v, %v", waits, err)
	}
}

// FR-031.
func TestWhatIsNoPosition(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"24x16", "24x9 13x7", "0x1", "26x1", "24", "24x", "x2", "24x0", "24x-1", "bar", "bar0", "barx1", "bar99999999999999999999"} {
		if _, err := Set(text, ""); !errors.Is(err, ErrPosition) {
			t.Errorf("own %q: %v", text, err)
		}
		if _, err := Set("", text); !errors.Is(err, ErrPosition) {
			t.Errorf("other %q: %v", text, err)
		}
	}
	for name, p := range map[string]Position{
		"nobody":       {},
		"too many":     {Own: Checkers{Off: Each, 3: 1}, Other: Start().Other},
		"less than 0":  {Own: Checkers{Off: Each + 1, 3: -1}, Other: Start().Other},
		"on one point": {Own: Checkers{Off: Each - 1, 6: 1}, Other: Checkers{Off: Each - 1, 19: 1}},
		"all off":      {Own: Checkers{Off: Each}, Other: Checkers{Off: Each}},
	} {
		if err := p.Check(); !errors.Is(err, ErrPosition) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-030: the table A.3 without the cube.
func TestTheResults(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]Level{"14x1": Single, "6x15": Gammon, "6x14 bar1": Backgammon, "6x14 19x1": Backgammon, "6x14 18x1": Gammon, "6x13 bar1": Single} {
		c, err := ReadCheckers(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Lost(); got != want {
			t.Errorf("%s loses a %s, want a %s", text, got.Name(), want.Name())
		}
	}
	if len(Levels) != 3 || Single.Name() != "single game" || Gammon.Name() != "gammon" || Backgammon.Name() != "backgammon" {
		t.Error("there are other levels")
	}
}

// FR-059, FR-060.
func TestContact(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		own, other string
		contact    bool
		risk       Level
	}{
		{opening, opening, true, Backgammon},
		{"13x15", "10x15", false, Gammon},
		{"13x15", "13x15", true, Backgammon},
		{"6x14", "bar1 1x3", true, Single},
		{"6x15", "bar1 1x3", true, Backgammon},
		{"24x1 6x14", "", false, Backgammon},
		{"20x1 6x14", "4x3", false, Backgammon},
		{"6x15", "6x5", false, Gammon},
	} {
		p, err := Set(c.own, c.other)
		if err != nil {
			t.Fatal(err)
		}
		if p.Contact() != c.contact || p.Turned().Contact() != c.contact || p.Risk() != c.risk {
			t.Errorf("%s | %s: contact is %v, the risk a %s", c.own, c.other, p.Contact(), p.Risk().Name())
		}
	}
}
