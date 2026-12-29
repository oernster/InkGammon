// Package sample is the app on stores in memory with a clock moved by hand and dice that fall as they are told, for
// its pictures and its tests.
package sample

import (
	"sync/atomic"
	"time"

	"remarkablepro-common/application/gamedesk/sample"

	"inkgammon/internal/application"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/opponent"
)

// Kit is a desk with all it stands on. Next are the dice that fall next; with none left they fall 1, 2 and so on.
// Thrown counts all that fell.
type Kit struct {
	*application.Desk
	*sample.Kit[application.Set, application.State]
	Next   []int
	Thrown int
	Mind   *opponent.Mind
}

// New is a kit of an app started for the first time. Its computer judges by the plain count.
func New() *Kit {
	k := &Kit{Kit: sample.New[application.Set, application.State](), Mind: opponent.New(judge.Plain{})}
	k.Restart()
	return k
}

// Restart is the app killed and started again.
func (k *Kit) Restart() {
	k.Desk = application.Open(k.Deps(), k.State, k.die)
	k.On = k.Desk
}

func (k *Kit) die() int {
	k.Thrown++
	if len(k.Next) == 0 {
		return (k.Thrown-1)%gammon.Faces + 1
	}
	d := k.Next[0]
	k.Next = k.Next[1:]
	return d
}

// Rolls taps on Roll with two dice that fall so.
func (k *Kit) Rolls(one, two int) {
	k.Next = append(k.Next, one, two)
	k.Do(application.Roll, 0)
}

// Steps makes the steps of a text by taps, two for each, on the board that shows.
func (k *Kit) Steps(text string) {
	steps, _ := gammon.Read(text)
	for _, s := range steps {
		if s.From != gammon.Bar { // one on the bar is picked up by itself
			k.Do(application.Point, s.From)
		}
		k.Do(application.Point, s.To)
	}
}

// Moves makes a turn and ends it.
func (k *Kit) Moves(text string) {
	k.Steps(text)
	k.Do(application.Done, 0)
}

// Turn rolls and makes a turn.
func (k *Kit) Turn(one, two int, text string) {
	k.Rolls(one, two)
	k.Moves(text)
}

// Thinks has the computer do what it has to do; false where there is nothing.
func (k *Kit) Thinks() bool {
	j, ok := k.Job()
	if ok {
		d, err := application.NewThinker(k.Mind, time.After).Think(j, new(atomic.Bool).Load)
		k.Took(j, d, err)
	}
	return ok
}
