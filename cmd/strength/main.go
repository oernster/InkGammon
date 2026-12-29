// Command strength plays each level of the computer against the one below it, both ways with the same dice. It says how
// many matches each won and ends with an error where one is not stronger beyond doubt.
//
//	go run ./cmd/strength -matches 2000 -length 1
//
// With -judge it plays the network against the plain count alone instead, by points a game without a cube, with
// -self against itself, which says how many games end in a gammon.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"

	"inkgammon/internal/application"
	"inkgammon/internal/application/training"
	"inkgammon/internal/application/versus"
	"inkgammon/internal/infrastructure/weights"
)

// roomy is how much of what is in use may gather before it is cleared up: the games leave much behind.
const roomy = 4000

func main() {
	matches := flag.Int("matches", 2000, "matches for each pair of levels")
	length := flag.Int("length", 1, "points to win one")
	from := flag.Int("from", 1, "the first level to play the one below it, Expert being 3")
	seed := flag.Uint64("seed", 7, "where the dice start from")
	file := flag.String("net", "", "another network than the one built in")
	judge := flag.Bool("judge", false, "play the network against the plain count alone")
	self := flag.Bool("self", false, "play the network against itself")
	flag.Parse()
	debug.SetGCPercent(roomy)

	data := weights.File
	if *file != "" {
		var err error
		if data, err = os.ReadFile(*file); err != nil {
			log.Fatal(err)
		}
	}
	mind, err := application.NewMind(data)
	if err != nil {
		log.Fatal(err)
	}
	workers := runtime.GOMAXPROCS(0)
	if *judge || *self {
		net, err := training.Begin(data, 0, 0)
		if err != nil {
			log.Fatal(err)
		}
		two := training.Two(net, training.Plain)
		if *self {
			two = training.Two(net, net)
		}
		r := training.Measure(*matches/2, workers, *seed, two)
		fmt.Printf("%d games: %+.3f points a game (standard error %.3f), %d won, %.1f%% gammons\n",
			r.Games, r.Points, r.Error, r.Won, 100*float64(r.Gammons)/float64(r.Games))
		return
	}
	of := versus.Trial{Pairs: *matches / 2, Length: *length, Workers: workers, Seed: *seed}
	if !versus.Ladder(mind, *from, of, func(r versus.Result) { fmt.Println(r) }) {
		os.Exit(1)
	}
}
