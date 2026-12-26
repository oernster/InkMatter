package main

import (
	"bytes"
	"context"
	_ "embed" // the lines
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

// lines are those of the elements, read from scanned pages of the National Bureau of
// Standards. The reading takes tools that are not Go, so its outcome is kept here with
// a note of how it was made.
//
//go:embed spectra.txt
var lines []byte

// The SHA-256 of lines and the revision its names of the Sun's lines are from.
const (
	linesSum    = "b2918875d10bce3569d9c2add4ddfc1879b3d348a717f3f8b3474c8ebebb1867"
	sunRevision = 1358424640
)

// spectra makes the spectra from the lines held, the letters of those of the Sun and
// the words about them (FR-140 to FR-142).
func (m maker) spectra(ctx context.Context) error {
	// A checkout may have ended its lines another way.
	text := bytes.ReplaceAll(lines, []byte("\r\n"), []byte("\n"))
	if err := pinned.Check("spectra.txt", linesSum, text); err != nil {
		return err
	}
	kept, err := packed.Read(os.DirFS(target))
	if kept.Elements == nil { // what else is not there yet may be this part itself
		return err
	}
	all, err := sources.ReadSpectra(string(text), kept.Elements.All)
	if err != nil {
		return err
	}
	pages, err := wikibox.Pages(ctx, m.client, wikipedia.API, map[string]int64{sources.SunPage: sunRevision})
	if err != nil {
		return err
	}
	names, err := sources.SunNames(pages[sources.SunPage], kept.Elements.All)
	if err != nil {
		return err
	}
	if err := wikibox.Check(ctx, m.wiki, sources.SpectraWords); err != nil {
		return err
	}
	fmt.Println(len(all.Held), "elements with lines and", len(names), "lines of the Sun")
	raw, err := packed.EncodeSpectra(all.Held, names, sources.SpectraWords[sources.SpectraKey])
	if err != nil {
		return err
	}
	return write(packed.SpectraFile, raw)
}
