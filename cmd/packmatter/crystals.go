package main

import (
	"context"
	_ "embed" // the compositions
	"encoding/json"
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

// crystalsList is the compositions as they are kept by hand.
//
//go:embed crystals.json
var crystalsList []byte

// crystals makes the crystals of one recipe from the materials held, the articles
// and the files of the open database (FR-160 to FR-162).
func (m maker) crystals(ctx context.Context) error {
	var in sources.WrittenCrystals
	if err := json.Unmarshal(crystalsList, &in); err != nil {
		return err
	}
	kept, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	texts, err := wikibox.Pages(ctx, m.client, wikipedia.API, in.Pages)
	if err != nil {
		return err
	}
	files := map[string]string{}
	for file, sum := range in.Files {
		body, err := pinned.Source{Name: file, Address: openDatabase + file}.Read(ctx, "")
		if err == nil {
			err = pinned.Check(file, sum, body)
		}
		if err != nil {
			return err
		}
		files[file] = string(body)
	}
	all, unread, err := sources.Crystals(in, kept.Materials, texts, files, kept.Elements)
	if err != nil {
		return err
	}
	fmt.Println("What the forms' boxes say that is no figure:", unread)
	forms := 0
	for _, c := range all.Compositions {
		forms += len(c.Forms)
	}
	if err := wikibox.Check(ctx, m.wiki, sources.CrystalWords(all)); err != nil {
		return err
	}
	fmt.Println(len(all.Compositions), "compositions,", forms, "forms")
	return writeJSON(packed.CrystalsFile, all)
}
