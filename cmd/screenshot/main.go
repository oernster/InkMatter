// Command screenshot draws the atlas's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"fmt"
	"log"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkmatter"
	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/ui/shot"
)

func main() { pngfile.Command(draw) }

// draw draws every screen over what is built in.
func draw() ([]shots.Shot, error) {
	about, err := screens.NewAbout(inkmatter.Manifest, inkmatter.Logo)
	if err != nil {
		return nil, fmt.Errorf("about: %w", err)
	}
	data, err := packed.Load()
	if err != nil {
		return nil, err
	}
	return shot.Draw(data.Sources(), about, log.Default())
}
