package dice

import (
	"bytes"
	"crypto/rand"
	"testing"

	"inkgammon/internal/domain/gammon"
)

// FR-032: of the 256 bytes 42 give each face; the last four are thrown away for the next.
func TestEachByteOfTheSource(t *testing.T) {
	t.Parallel()
	count := map[int]int{}
	for b := range 256 {
		source := bytes.NewReader([]byte{byte(b), 0})
		n := From(source)()
		if again := source.Len() == 0; again != (b >= 252) {
			t.Errorf("byte %d is thrown away: %v", b, again)
		}
		if b < 252 {
			count[n]++
		} else if n != 1 {
			t.Errorf("after byte %d the 0 gives %d", b, n)
		}
	}
	for face := 1; face <= gammon.Faces; face++ {
		if count[face] != 42 {
			t.Errorf("%d bytes give a %d", count[face], face)
		}
	}
	if len(count) != gammon.Faces {
		t.Errorf("%d faces", len(count))
	}
}

// The system's own source serves as one.
func TestTheSystemsChance(t *testing.T) {
	t.Parallel()
	throw, seen := From(rand.Reader), map[int]bool{}
	for range 1000 {
		seen[throw()] = true
	}
	if len(seen) != gammon.Faces {
		t.Errorf("a thousand throws show %v", seen)
	}
}

func TestNoDiceAtAll(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("a die came of nothing")
		}
	}()
	From(bytes.NewReader(nil))()
}
