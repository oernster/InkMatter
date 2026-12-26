// Command packmatter makes the data built into the atlas from the published
// sources (REQUIREMENTS.md 3.4). Wikipedia's pages are read at the revisions
// that pages.json names. The IAEA serves its table of today only, which it
// downloads or reads from a folder holding it already; its SHA-256 must be the
// one written here:
//
//	go run ./cmd/packmatter
//	go run ./cmd/packmatter -from C:\somewhere
//
// To take a newer table, say so; its SHA-256 is told, to be written here with
// the day:
//
//	go run ./cmd/packmatter -newer
//
// To make the elements or the nuclides or to check the sentences of words.json
// alone:
//
//	go run ./cmd/packmatter -only elements
//	go run ./cmd/packmatter -only nuclides
//	go run ./cmd/packmatter -only words
//
// To pick sentences, see an article's:
//
//	go run ./cmd/packmatter -tell "Iron" -revision 1392980686
package main

import (
	"context"
	_ "embed" // the revisions
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkmatter"
	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// patience is how long everything may take.
	patience = 20 * time.Minute
	// dated is the day the table was taken.
	dated = "26 December 2026"

	readable = 0o644
)

// table is the IAEA's table of the ground states of the nuclides.
var table = pinned.Source{Name: "iaea.csv", Address: sources.TableAddress, Sum: "8aee5dc431af1e35fcb49746387b83e927b3c300e7787defbda621a08212c795"}

// pages are the revisions of Wikipedia's pages the elements are made from.
//
//go:embed pages.json
var pages []byte

// rules are the pace each source is asked at.
var rules = pace.Rules{Gap: 300 * time.Millisecond, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

// parts are what can be made alone, in the order they are made.
var parts = []string{"elements", "nuclides", "words"}

func main() {
	from := flag.String("from", "", "the folder holding the table of nuclides; it is downloaded when none is named")
	newer := flag.Bool("newer", false, "take the table of nuclides whatever its SHA-256 and tell it")
	only := flag.String("only", "", "make one part alone: elements, nuclides or words")
	tell := flag.String("tell", "", "show the sentences of the article of this title instead")
	revision := flag.Int64("revision", 0, "the revision to show")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, inkmatter.Agent())
	client := &http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(wikipedia.Kind).Transport}}
	wiki := wikipedia.New(client, wikipedia.API, log.Default())
	make := map[string]func() error{
		"elements": func() error { return elements(ctx, client) },
		"nuclides": func() error { return nuclides(ctx, *from, *newer) },
		"words":    func() error { return words(ctx, wiki) },
	}
	var err error
	switch {
	case *tell != "":
		err = wikipedia.Tell(ctx, os.Stdout, sources.Pinned{Articles: wiki, Revision: *revision}, *tell)
	case *only != "" && make[*only] == nil:
		err = errors.New("there is no part called " + *only)
	default:
		for _, p := range parts {
			if err == nil && (*only == "" || *only == p) {
				err = make[p]()
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func elements(ctx context.Context, client *http.Client) error {
	var at map[string]int64
	if err := json.Unmarshal(pages, &at); err != nil {
		return err
	}
	texts, err := sources.Pages(ctx, client, wikipedia.API, at)
	if err != nil {
		return err
	}
	all, err := sources.Elements(texts)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "elements")
	raw, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	return write(packed.ElementsFile, append(raw, '\n'))
}

func nuclides(ctx context.Context, from string, newer bool) error {
	body, err := table.Read(ctx, from)
	if err != nil {
		return err
	}
	if newer {
		fmt.Println(table.Name+"'s SHA-256 is", pinned.Sum(body))
	} else if err := pinned.Check(table.Name, table.Sum, body); err != nil {
		return err
	}
	all, err := sources.ReadNuclides(body)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "nuclides")
	raw, err := packed.EncodeNuclides(dated, all)
	if err != nil {
		return err
	}
	return write(packed.NuclidesFile, raw)
}

// words checks what is said against the articles it is from (FR-011).
func words(ctx context.Context, wiki wikipedia.Source) error {
	d, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	if err := sources.Check(ctx, wiki, d.Book.Elements, d.Book.Nuclides); err != nil {
		return err
	}
	fmt.Println(len(d.Book.Elements)+len(d.Book.Nuclides), "passages are as their articles have them")
	return nil
}

func write(name string, raw []byte) error {
	fmt.Println(name, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, name), raw, readable)
}
