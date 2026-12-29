// Command inkgammon is the composition root: it builds every adapter, hands them to the run loop and owns nothing
// else.
package main

import (
	"context"
	"crypto/rand"
	"image"
	chance "math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/screens"

	"inkgammon"
	"inkgammon/internal/application"
	"inkgammon/internal/infrastructure/dice"
	"inkgammon/internal/infrastructure/kept"
	"inkgammon/internal/infrastructure/weights"
	"inkgammon/internal/ui/look"
	"inkgammon/internal/ui/paint"
)

const appName = "inkgammon"

func main() {
	os.Exit(run())
}

func run() int {
	session, ok := launch.Start(appName, inkgammon.Version, image.Pt(screens.ShortSide, screens.LongSide))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkgammon.Manifest, Logo: inkgammon.Logo, Subtitle: application.Motto, Version: inkgammon.Version,
		Licence: inkgammon.Licence, Address: inkgammon.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	art, err := look.New(fonts)
	if err != nil {
		log.Printf("%v", err) // the look that needs no picture stands in
	}
	// A clock that goes on while the tablet sleeps, which the one Go measures by does not.
	now := func() time.Time { return time.Now().Round(0) }
	deps, state := kept.In(session.Config, now, chance.Uint64, log)
	desk := application.Open(deps, state, dice.From(rand.Reader))

	mind, err := application.NewMind(weights.File)
	if err != nil {
		log.Printf("the computer: %v", err) // the plain count stands in
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	gameloop.New(gameloop.Tablet{
		Screen: session.Screen, Log: log, After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
	}, paint.New(fonts, art, info.About).App(desk, application.NewThinker(mind, time.After).Think)).Run(ctx)
	return 0
}
