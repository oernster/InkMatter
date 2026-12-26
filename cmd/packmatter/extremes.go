package main

import (
	"context"
	_ "embed" // extreme phases as they are kept by hand
	"encoding/json"
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

//go:embed extremes.json
var extremesWritten []byte

// extremes makes extreme phases from their sources (FR-180 to FR-182). Water's melting line is that of
// the fluids, so they are made first.
func (m maker) extremes(ctx context.Context) error {
	var in sources.ExtremesIn
	if err := json.Unmarshal(extremesWritten, &in); err != nil {
		return err
	}
	of, err := packed.ReadFluids(os.DirFS(target))
	if err != nil {
		return err
	}
	texts, err := wikibox.Pages(ctx, m.client, wikipedia.API, sources.ExtremesPages(in))
	if err != nil {
		return err
	}
	all, err := sources.Extremes(in, texts, of)
	if err != nil {
		return err
	}
	fmt.Println(len(all.Of), "substances' extreme phases")
	return writeJSON(packed.ExtremesFile, all)
}
