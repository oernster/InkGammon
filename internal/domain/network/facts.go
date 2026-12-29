package network

import "inkgammon/internal/domain/gammon"

// What a network is told about each side: for every point and the bar whether at least one, two and three
// checkers stand there and how many more; how many are off and whether none is; its pips; how many points of its
// home board it holds; its longest row of points held. About both: how far they still have to pass each other
// and who is ahead.
const (
	steps    = 4 // facts of a place
	places   = steps * gammon.Bar
	count    = gammon.Home + 1 // facts of a number from 0 to 6
	offAt    = places
	noneAt   = offAt + 1
	pipsAt   = noneAt + 1
	homeAt   = pipsAt + 1
	rowAt    = homeAt + count
	perSide  = rowAt + count
	passAt   = 2 * perSide
	aheadAt  = passAt + 1
	freeAt   = aheadAt + 1
	holds    = 2
	allPips  = 167 // of a side at the start
	perAhead = 50
	// Inputs is how many facts there are; active is about how many of them are not 0.
	Inputs = freeAt + 1
	active = 50
)

// fact is an input that is not 0.
type fact struct {
	at int
	is float32
}

// facts are those of a position, added to a list.
func facts(p gammon.Position, out []fact) []fact {
	out = of(&p.Own, 0, out)
	out = of(&p.Other, perSide, out)
	far := p.Own.Highest() + p.Other.Highest() - gammon.Bar
	if far > 0 {
		out = append(out, fact{passAt, float32(far) / gammon.Bar})
	} else {
		out = append(out, fact{freeAt, 1})
	}
	return append(out, fact{aheadAt, float32(p.Other.Pips()-p.Own.Pips()) / perAhead})
}

func of(c *gammon.Checkers, from int, out []fact) []fact {
	pips, home, row, longest := 0, 0, 0, 0
	for place := 1; place <= gammon.Bar; place++ {
		n := int(c[place])
		pips += n * place
		if n >= holds && place < gammon.Bar {
			row++
			longest = max(longest, row)
			if place <= gammon.Home {
				home++
			}
		} else {
			row = 0
		}
		at := from + steps*(place-1)
		for i := range min(n, steps-1) {
			out = append(out, fact{at + i, 1})
		}
		if more := n - (steps - 1); more > 0 {
			out = append(out, fact{at + steps - 1, float32(more) / 2})
		}
	}
	if off := c[gammon.Off]; off > 0 {
		out = append(out, fact{from + offAt, float32(off) / gammon.Each})
	} else {
		out = append(out, fact{from + noneAt, 1})
	}
	return append(out,
		fact{from + pipsAt, float32(pips) / allPips},
		fact{from + homeAt + home, 1},
		fact{from + rowAt + min(longest, gammon.Home), 1})
}
