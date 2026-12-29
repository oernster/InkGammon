package match

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"inkgammon/internal/domain/gammon"
)

// Side is Player 1, else Player 2. None is neither.
type Side int

const (
	First Side = iota
	Second
	None Side = -1
)

// sides are both.
var sides = []Side{First, Second}

// Other is the other side.
func (s Side) Other() Side { return First + Second - s }

// Kind is what is done.
type Kind int

const (
	// Opens throws one die for each side, Rolls the dice of any later turn. The dice are handed in.
	Opens Kind = iota
	Rolls
	// Moves is a complete turn, also one without any step.
	Moves
	// Doubles offers a double, which the other Takes or Passes. Withdraws takes back an offer not answered.
	Doubles
	Takes
	Passes
	Withdraws
	// Resigns offers to lose a game at a level, which the other Accepts or Refuses.
	Resigns
	Accepts
	Refuses
	// Returns goes back to the moment after the roll of an earlier turn.
	Returns
	// Continues begins the next game of a match. Stops ends a match with nobody's victory.
	Continues
	Stops
)

// Action is anything that is done in a match, as it is kept.
type Action struct {
	Kind Kind
	// Dice are what each side threw where the kind is Opens, Roll the dice where it is Rolls.
	Dice [2]int
	Roll gammon.Roll
	// Steps are a turn's where the kind is Moves.
	Steps []gammon.Step
	// Side and Level are who resigns what.
	Side  Side
	Level gammon.Level
	// Turn is the number of the turn gone back to.
	Turn int
}

// words are the actions that need nothing more.
var words = map[Kind]string{
	Doubles: "double", Takes: "take", Passes: "pass", Withdraws: "withdraw",
	Accepts: "accept", Refuses: "refuse", Continues: "next game", Stops: "stopped",
}

// How the texts of the others begin.
const (
	openingWord = "opening "
	backWord    = "back to turn "
)

// ErrText is a text that is no action.
var ErrText = errors.New("this is nothing that is done in a match")

// Text is an action as it is kept: opening 5-3, 6-4, 13/7 6/4*, double, player 1 resigns a gammon.
func Text(a Action) string {
	switch a.Kind {
	case Opens:
		return fmt.Sprintf("%s%d-%d", openingWord, a.Dice[First], a.Dice[Second])
	case Rolls:
		return a.Roll.Text()
	case Moves:
		return gammon.Text(a.Steps)
	case Resigns:
		return fmt.Sprintf("player %d resigns a %s", a.Side+1, a.Level.Name())
	case Returns:
		return backWord + strconv.Itoa(a.Turn)
	}
	return words[a.Kind]
}

// Read is the action of a text that Text wrote, whether or not it can be done.
func Read(text string) (Action, error) {
	if steps, err := gammon.Read(text); err == nil {
		return Action{Kind: Moves, Steps: steps}, nil
	}
	if roll, err := gammon.ReadRoll(text); err == nil {
		return Action{Kind: Rolls, Roll: roll}, nil
	}
	if dice, ok := strings.CutPrefix(text, openingWord); ok {
		one, two, err := gammon.ReadDice(dice)
		return Action{Kind: Opens, Dice: [2]int{one, two}}, err
	}
	for _, a := range told(text) {
		if Text(a) == text {
			return a, nil
		}
	}
	return Action{}, fmt.Errorf("%w: %q", ErrText, text)
}

// told are the actions a text without dice could be.
func told(text string) (out []Action) {
	if number, ok := strings.CutPrefix(text, backWord); ok {
		turn, _ := strconv.Atoi(number)
		return []Action{{Kind: Returns, Turn: turn}}
	}
	for kind := range words {
		out = append(out, Action{Kind: kind})
	}
	for _, side := range sides {
		for _, level := range gammon.Levels {
			out = append(out, Action{Kind: Resigns, Side: side, Level: level})
		}
	}
	return out
}
