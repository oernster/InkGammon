// Command train teaches the network the computer judges with by letting it play itself, for as long as it is
// given, then writes it. Every so often it says how it fares against the plain judge. Start it below normal
// priority: it uses every core it is given.
//
//	go run ./cmd/train -for 40m -out gammon.net
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"inkgammon/internal/application/training"
)

// roomy is how much of what is in use may gather before it is cleared up: the games leave much behind.
const roomy = 4000

func main() {
	long := flag.Duration("for", 40*time.Minute, "how long it learns")
	hidden := flag.Int("hidden", 128, "hidden units of a new network")
	from := flag.String("from", "", "a network to go on from, else a new one")
	out := flag.String("out", "gammon.net", "where the network is written")
	games := flag.Int("games", 30, "games each worker plays between two means")
	first := flag.Float64("first", 0.01, "how far a step moves the weights at first")
	last := flag.Float64("last", 0.0005, "the same at the end")
	trust := flag.Float64("trust", 0.5, "how much of a game's end reaches back, 0 to 1")
	every := flag.Int("every", 200, "rounds between two measurements")
	pairs := flag.Int("pairs", 1000, "pairs of games in a measurement")
	seed := flag.Uint64("seed", 1, "where chance starts from")
	flag.Parse()
	debug.SetGCPercent(roomy)

	var file []byte
	if *from != "" {
		var err error
		if file, err = os.ReadFile(*from); err != nil {
			log.Fatal(err)
		}
	}
	net, err := training.Begin(file, *hidden, *seed)
	if err != nil {
		log.Fatal(err)
	}
	workers, start := runtime.GOMAXPROCS(0), time.Now()
	course := training.Course{Workers: workers, Games: *games, First: float32(*first), Last: float32(*last), Trust: float32(*trust), Seed: *seed}
	net = training.Teach(net, course, func(round int, n *training.Network) float64 {
		if (round+1)%*every == 0 {
			r := training.Measure(*pairs, workers, *seed, training.Two(n, training.Plain))
			fmt.Printf("%v  %d games: %+.3f points a game against the plain judge (standard error %.3f), %d of %d won\n",
				time.Since(start).Round(time.Second), (round+1)*workers**games, r.Points, r.Error, r.Won, r.Games)
			if err := os.WriteFile(*out, n.File(), 0o644); err != nil {
				log.Print(err)
			}
		}
		return float64(time.Since(start)) / float64(*long)
	})
	if err := os.WriteFile(*out, net.File(), 0o644); err != nil {
		log.Fatal(err)
	}
}
