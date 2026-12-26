package main

import (
	"context"
	_ "embed" // the rows written by hand
	"encoding/json"
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

// electroRows are the resistivities and magnets as they are kept by hand.
//
//go:embed electromagnetism.json
var electroRows []byte

// electromagnetism makes them from the elements and materials already packed and the
// rows written by hand, held to their pages (FR-170 to FR-173).
func (m maker) electromagnetism(ctx context.Context) error {
	var in sources.WrittenElectromagnetism
	if err := json.Unmarshal(electroRows, &in); err != nil {
		return err
	}
	have, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	pages, err := wikibox.Pages(ctx, m.client, wikipedia.API, in.Pages)
	if err != nil {
		return err
	}
	all, err := sources.Electromagnetism(in, pages, have.Materials, have.Elements)
	if err != nil {
		return err
	}
	fmt.Println(len(all.Conductors), "resistivities;", len(all.Magnets), "magnetic orders")
	return writeJSON(packed.ElectromagnetismFile, all)
}
