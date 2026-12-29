package opponent

import (
	"slices"

	"inkgammon/internal/domain/cube"
	"inkgammon/internal/domain/match"
)

// Stakes is the game being played in a match as a side sees it.
func Stakes(m match.Match, side match.Side) cube.Game {
	score, c := m.Score(), m.Cube()
	g := cube.Game{
		Score: cube.Score{
			Own: m.Length - score[side], Other: m.Length - score[side.Other()],
			Crawford: slices.ContainsFunc(m.Games(), func(g match.Game) bool { return g.Crawford }),
		},
		Value: c.Value, Holder: cube.Nobody, One: m.Length == match.One,
	}
	if m.HasCube() {
		g.Holder = map[match.Side]cube.Holder{side: cube.Own, side.Other(): cube.Other, match.None: cube.Middle}[c.Owner]
	}
	return g
}
