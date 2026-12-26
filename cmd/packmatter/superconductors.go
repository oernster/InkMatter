package main

import (
	"context"
	_ "embed" // the list
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

// superList is the superconductors as they are kept by hand.
//
//go:embed superconductors.json
var superList []byte

// superCon is the table of NIMS. It is kept beside the answers of the others, so a
// copy put there saves its 20 megabytes.
var superCon = pinned.Source{Name: "supercon-240322.txt", Address: sources.SuperConAddress, Sum: "f599ef0040c18521e386f758ee826fe269f67ef369c1a007656035d03ccdfdf6"}

// superTable is the table, from the copy kept or else downloaded and kept.
func superTable(ctx context.Context) ([]byte, error) {
	at := filepath.Join(kept, superCon.Name)
	body, err := os.ReadFile(at)
	fresh := errors.Is(err, fs.ErrNotExist)
	if fresh {
		body, err = superCon.Read(ctx, "")
	}
	if err == nil {
		err = pinned.Check(superCon.Name, superCon.Sum, body)
	}
	if err == nil && fresh {
		err = os.WriteFile(at, body, readable)
	}
	return body, err
}

// superconductors makes them from the list written by hand, held to its pages, with
// the reports of the table (FR-120 to FR-125).
func (m maker) superconductors(ctx context.Context) error {
	var in sources.WrittenSuperconductors
	if err := json.Unmarshal(superList, &in); err != nil {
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
	raw, err := superTable(ctx)
	if err != nil {
		return err
	}
	table, err := sources.ReadSuperCon(raw, have.Elements)
	if err != nil {
		return err
	}
	all, err := sources.Superconductors(in, pages, table)
	if err != nil {
		return err
	}
	if err := wikibox.Check(ctx, m.wiki, sources.SuperPassages(all)); err != nil {
		return err
	}
	fmt.Println(len(all.All), "superconductors;", all.Many(), "reports by year")
	packedAll, err := json.Marshal(all)
	if err != nil {
		return err
	}
	return write(packed.SuperconductorsFile, append(packedAll, '\n'))
}
