// Command inkmatter is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter"
	"inkmatter/internal/application"
	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/ui/app"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

const (
	appName   = "inkmatter"
	stateFile = "state.json"
	notesDir  = "notes"
	// stateFormat versions the state file.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkmatter.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkmatter.Manifest, Logo: inkmatter.Logo, Subtitle: application.Subtitle, Version: inkmatter.Version,
		Licence: inkmatter.Licence, Address: inkmatter.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	data, err := packed.Load()
	if err != nil {
		log.Printf("what is built in: %v", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, inkmatter.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Desk: application.Open(data.Sources(), statefile.New[worded.State[application.Page]](filepath.Join(session.Config, stateFile), stateFormat),
			notebooks.In(filepath.Join(session.Config, notesDir), log), log),
		Painters: loop.Painters[app.Painter]{
			Landscape: paint.New(layout.Landscape, fonts, info.About), Portrait: paint.New(layout.Portrait, fonts, info.About),
		},
	}).Run(ctx)
	return 0
}
