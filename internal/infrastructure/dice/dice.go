// Package dice throws the dice of a match. It is the only source of them: the numbers come from the operating
// system, one die from one byte, every face as likely as every other.
package dice

import (
	"fmt"
	"io"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
)

// fair is how many of the 256 bytes are used: the most that six goes into evenly. Any other is thrown away.
const fair = 256 / gammon.Faces * gammon.Faces

// From are dice thrown by a source of bytes that nobody can foretell. One that fails ends the app: there is no
// other to fall back on, since a roll that could be foretold would be no roll.
func From(source io.Reader) application.Dice {
	return func() int {
		var one [1]byte
		for {
			if _, err := io.ReadFull(source, one[:]); err != nil {
				panic(fmt.Errorf("no dice: %w", err))
			}
			if one[0] < fair {
				return int(one[0])%gammon.Faces + 1
			}
		}
	}
}
