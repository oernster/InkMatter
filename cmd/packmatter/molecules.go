package main

import (
	"context"
	_ "embed" // the molecules and their shapes
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"time"

	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter"
	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

// moleculesList is the molecules as they are kept by hand.
//
//go:embed molecules.json
var moleculesList []byte

// moleculesShapes are the molecules' records as PubChem gave them on 26 December
// 2026. It serves only those of today, so they are kept here: a molecule added to
// the list is asked for, the file is written again and its SHA-256 told.
//
//go:embed molecules-shapes.json
var moleculesShapes []byte

const (
	shapesSum  = "35f9e8d3c9c54c612d84bb4bc159018dcc57c2f9a6f340d4410b70a015a6060b"
	shapesFile = "molecules-shapes.json"
	shapesKept = "cmd/packmatter/" + shapesFile
)

// gentle is how PubChem is asked: it allows five requests a second at most.
var gentle = pace.Rules{Gap: 2 * time.Second, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

// molecules makes the molecules from their shapes and their articles (FR-190 to
// FR-193).
func (m maker) molecules(ctx context.Context) error {
	var in []sources.WrittenMolecule
	var shapes []sources.Shape
	if err := errors.Join(json.Unmarshal(moleculesList, &in), json.Unmarshal(moleculesShapes, &shapes)); err != nil {
		return err
	}
	var lacking []int
	revisions := map[string]int64{}
	for _, w := range in {
		if w.Element == "" {
			revisions[w.Article] = w.Revision
		}
		if !slices.ContainsFunc(shapes, func(s sources.Shape) bool { return s.CID == w.Compound }) {
			lacking = append(lacking, w.Compound)
		}
	}
	if len(lacking) > 0 {
		return m.shapes(ctx, shapes, lacking)
	}
	if err := pinned.Check(shapesFile, shapesSum, moleculesShapes); err != nil {
		return err
	}
	kept, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	texts, err := wikibox.Pages(ctx, m.client, wikipedia.API, revisions)
	if err != nil {
		return err
	}
	all, unread, err := sources.Molecules(in, shapes, texts, kept.Elements)
	if err != nil {
		return err
	}
	fmt.Println("What the molecules' boxes say that is no figure:", unread)
	fmt.Println(len(all.All), "molecules")
	raw, err := packed.EncodeMolecules(all)
	if err != nil {
		return err
	}
	return write(packed.MoleculesFile, raw)
}

// shapes asks PubChem for the records of some compounds and keeps them with the
// others.
func (m maker) shapes(ctx context.Context, have []sources.Shape, lacking []int) error {
	const atOnce = 60 // compounds in a request
	client := pace.New(http.DefaultTransport, gentle, pace.SystemClock{}, inkmatter.Agent()).Client(sources.RecordKind)
	for some := range slices.Chunk(lacking, atOnce) {
		more, err := sources.AskShapes(ctx, client, some)
		if err != nil {
			return err
		}
		have = append(have, more...)
	}
	raw, err := sources.EncodeShapes(have)
	if err != nil {
		return err
	}
	if err := os.WriteFile(shapesKept, raw, readable); err != nil {
		return err
	}
	return fmt.Errorf("%s has %d more: look them over, write its SHA-256 beside its name and make the molecules again: %s", shapesKept, len(lacking), pinned.Sum(raw))
}
