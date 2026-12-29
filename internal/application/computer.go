package application

import (
	"fmt"
	"sync/atomic"
	"time"

	"inkgammon/internal/domain/cube"
	"inkgammon/internal/domain/gammon"
	"inkgammon/internal/domain/judge"
	"inkgammon/internal/domain/match"
	"inkgammon/internal/domain/network"
	"inkgammon/internal/domain/opponent"
)

// Asked is what the computer has to decide.
type Asked int

const (
	Rolls   Asked = iota // nothing: it can only roll
	Doubles              // whether to double before its roll
	Takes                // whether to take a double
	Turns                // which turn to make with its roll
)

// Job is a decision the computer has to make: in which match, after how much was done, for which time of asking.
// At is the position of whoever is to roll or has rolled. Two that are equal ask for the same. The roll is that of
// this turn, saved before it was handed over; nothing of a later one is known.
type Job struct {
	Match, Moves, Try int
	Asks              Asked
	Level             opponent.Level
	Seed              uint64
	At                gammon.Position
	Roll              gammon.Roll
	Stakes            cube.Game
}

// Decision is what comes of a job: Yes to a double, else the steps of a turn. Fault is why the plain count of pips
// and single checkers had to decide in place of the computer's level, empty where it had not.
type Decision struct {
	Yes   bool
	Steps []gammon.Step
	Fault string
}

// Job is what the computer has to do now; false for nothing.
func (t *Desk) Job() (Job, bool) {
	if !t.Thinks() {
		return Job{}, false
	}
	g, side := t.Sit.Game(), t.m.Turn()
	j := Job{
		Match: g.ID, Moves: len(g.Moves), Try: t.Tries, Level: opponent.Level(t.ToMove().Level), Seed: g.Seed + uint64(len(g.Moves)),
		At: t.m.Board().For(side), Stakes: opponent.Stakes(t.m, side),
	}
	switch t.m.Phase() {
	case match.Doubled:
		j.Asks = Takes
	case match.Rolled:
		j.Asks, j.Roll = Turns, t.m.Roll()
	default:
		if t.m.MayDouble() {
			j.Asks = Doubles
		}
	}
	return j, true
}

// Took does what was decided. An answer to a job that is no longer the one to do is dropped.
func (t *Desk) Took(j Job, d Decision, err error) {
	if now, ok := t.Job(); !ok || now != j {
		return
	}
	if t.Says = ""; err != nil {
		t.Faulted(err)
		return
	}
	switch {
	case j.Asks == Turns:
		t.does(match.Action{Kind: match.Moves, Steps: d.Steps})
	case j.Asks == Takes && d.Yes:
		t.does(match.Action{Kind: match.Takes})
	case j.Asks == Takes:
		t.does(match.Action{Kind: match.Passes})
	case d.Yes:
		t.does(match.Action{Kind: match.Doubles})
	default:
		t.throws()
	}
	switch {
	case t.Says != "": // it was not saved: it is tried again when asked to
		t.Failed = true
	case d.Fault != "":
		t.log.Printf("match %d, action %d: the judge of the computer failed: %s", j.Match, j.Moves+1, d.Fault)
		t.Says = "The computer's judge failed: pips and single checkers alone decided."
	}
	t.Keep()
}

// Patience is how long a judge may take before the plain count decides.
const Patience = 30 * time.Second

// Thinker decides for the computer.
type Thinker struct {
	mind  *opponent.Mind
	after func(time.Duration) <-chan time.Time
}

// NewMind is a mind that judges with the network of a file. Where that is none the error says so and the plain count
// judges at every level.
func NewMind(file []byte) (*opponent.Mind, error) {
	net, err := network.Read(file)
	if err != nil {
		return opponent.New(judge.Plain{}), err
	}
	return opponent.New(net), nil
}

// NewThinker is one with a mind and with what waits.
func NewThinker(m *opponent.Mind, after func(time.Duration) <-chan time.Time) *Thinker {
	return &Thinker{mind: m, after: after}
}

// Think answers a job. halted has it take the best so far. A judge that fails, answers what cannot be or is not
// done in time gives way to the plain count, which decides at once.
func (t *Thinker) Think(j Job, halted func() bool) (Decision, error) {
	if j.Asks == Rolls {
		return Decision{}, nil
	}
	type outcome struct {
		Decision
		err error
	}
	done := make(chan outcome, 1)
	var late atomic.Bool
	go func() {
		d, err := decides(t.mind, j, func() bool { return late.Load() || halted() })
		done <- outcome{d, err}
	}()
	fault := "it took too long"
	select {
	case o := <-done:
		if o.err == nil {
			return o.Decision, nil
		}
		fault = o.err.Error()
	case <-t.after(Patience):
		late.Store(true)
	}
	j.Level = opponent.Intermediate
	d, err := decides(t.mind, j, halted)
	d.Fault = fault
	return d, err
}

// decides has a mind answer a job. A fault in it is answered as an error.
func decides(m *opponent.Mind, j Job, halted func() bool) (d Decision, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("the judge broke down: %v", p)
		}
	}()
	switch j.Asks {
	case Doubles:
		d.Yes, err = m.Doubles(j.Level, j.At, j.Stakes)
	case Takes:
		d.Yes, err = m.Takes(j.Level, j.At, j.Stakes)
	default:
		ends := gammon.Begin(j.At, j.Roll).Ends()
		var i int
		if i, err = m.Chooses(j.Level, opponent.Task{Ends: ends, Game: j.Stakes, Seed: j.Seed}, halted); err == nil {
			d.Steps = ends[i].Steps
		}
	}
	return d, err
}
