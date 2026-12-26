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
// The materials are kept by hand in materials.json beside this file, each figure
// with the words of the source it was read from, which it is held to.
//
// To make one part alone or to check the sentences of words.json:
//
//	go run ./cmd/packmatter -only elements
//	go run ./cmd/packmatter -only nuclides
//	go run ./cmd/packmatter -only fluids
//	go run ./cmd/packmatter -only materials
//	go run ./cmd/packmatter -only words
//	go run ./cmd/packmatter -only superconductors
//	go run ./cmd/packmatter -only spectra
//	go run ./cmd/packmatter -only crystals
//	go run ./cmd/packmatter -only electromagnetism
//	go run ./cmd/packmatter -only extremes
//	go run ./cmd/packmatter -only molecules
//
// To pick sentences, see an article's:
//
//	go run ./cmd/packmatter -tell "Iron" -revision 1392980686
package main

import (
	"context"
	_ "embed" // the revisions and the materials
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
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

// sums are the SHA-256 of CoolProp's file of each fluid in the release named.
var sums = map[string]string{
	"Water":          "ff60833097520652c10216120ca700caad9aea33d129ee7f734399931164c880",
	"Nitrogen":       "61ca33dc2453b5abaa9d8dc8044139263408e42bc0d91946b4ab9256d9b0a5b6",
	"Oxygen":         "4861b048297387cf33a060c3b37316cce6097ccdebe2cc1784a40cd78d290f9c",
	"Argon":          "75d37680d8e2314ae66c1297e4e7120963fc2108e5318d572c671b3a681fb83a",
	"CarbonDioxide":  "c1848b2ad0031bffde751a40592c687bd2c4a8da32046b6ed72c7d3c6e251339",
	"Helium":         "4498d6ed40e0abe27b9c38c54329c52c4e3d6b739130fb3085de85b991b8eb9d",
	"HeavyWater":     "1ef041cada349de2efcf3ae43ef72ddb7e929b20cdde50ecdcf0bb7dffb2855d",
	"Ammonia":        "f947ecad7845f69585face01153b72124140909f56b142e4e3677003d4823526",
	"CarbonMonoxide": "439436e4b00cf6e0c0cf60056630d8ff6ac9e8003a9e654ee2b61ca3094ec24e",
	"SulfurDioxide":  "ce861b9eb1990268e359565aeda513e4691a47ed654129e38130ab0c822ebae3",
	"NitrousOxide":   "372835ea4237d3e11d049903f6adcbb481f4788da695636e932bf3c85fcdf767",
	"Hydrogen":       "15c894c48b80abc7439a412f4f4f27edf17009b124efe391ef6c3513d9df8006",
	"Neon":           "4be1eea1c8ae005f2073ac2da2ae83fdf57222c17fd2a1c3df3a82924947ac3d",
	"Krypton":        "02268e3726c5980bd5ae7548f98418e59a2fb1014717757298ac6f22625a0d7c",
	"Xenon":          "f5691a37dae2fefa13d54ba6f19f1335f91b0c7bdaa2968701487e61c89bf03a",
	"Fluorine":       "78235441a16ccebb0fa516d66005673cc0711648a4f5868911aa76ded269759a",
	"Chlorine":       "0ba52065fec4c121913126c619a0d1652060cb34038a925b96c47422d3aabde0",
	"Methane":        "0ae393ffb6ebf52aa52a0314940d22e20aaea88c5b06325fd2536f149787a97f",
	"Ethane":         "0289687d76eb9c17b781fc564f5c11a220e274386c58bf4e51a977a2bad43656",
	"n-Propane":      "28444613a9b0c198fda92f1d915343d712ac3afb9f5bf05434b3c68a71379a61",
	"Methanol":       "c0e276cb208ddabfef469c4e6a216fb34336143868f8bb320fd00d6c229ff322",
	"Ethanol":        "04612c0392999cb4e7ce2b5d8f72bc17608044fd57957c036c1cb7245c4aff0e",
	"Benzene":        "0072ef5f059e7648ecdfb3d6bc76289547e02d02adbb25843ce06a59fad5bfc3",
	"R134a":          "894c575a2d76baeadaa95694d2b9f62b349c696d5876f54d3040bb741f76e890",
}

// pages are the revisions of Wikipedia's pages the elements are made from.
//
//go:embed pages.json
var pages []byte

// written are the materials as they are kept by hand.
//
//go:embed materials.json
var written []byte

// boxed are those whose figures are read out of their articles' data boxes.
//
//go:embed boxed.json
var boxed []byte

// flows are the equations of viscosity and conductivity that CoolProp keeps in its
// program (TransportRoutines.cpp of the release named), as formulas.
//
//go:embed flows.json
var flows []byte

// rules are the pace each source is asked at.
var rules = pace.Rules{Gap: 300 * time.Millisecond, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

// parts are what can be made alone, in the order they are made.
var parts = []string{"elements", "nuclides", "fluids", "materials", "words", "superconductors", "spectra", "crystals", "electromagnetism", "extremes", "molecules"}

func main() {
	from := flag.String("from", "", "the folder holding the table of nuclides; it is downloaded when none is named")
	newer := flag.Bool("newer", false, "take the table of nuclides whatever its SHA-256 and tell it")
	only := flag.String("only", "", "make one part alone: "+strings.Join(parts, ", "))
	tell := flag.String("tell", "", "show the sentences of the article of this title instead")
	revision := flag.Int64("revision", 0, "the revision to show")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, inkmatter.Agent())
	client := &http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(wikipedia.Kind).Transport}}
	wiki := wikipedia.New(client, wikipedia.API, log.Default())
	further := maker{client: client, wiki: wiki}
	make := map[string]func() error{
		"elements":         func() error { return elements(ctx, client) },
		"nuclides":         func() error { return nuclides(ctx, *from, *newer) },
		"fluids":           func() error { return fluids(ctx) },
		"materials":        func() error { return materials(ctx, client, wiki) },
		"words":            func() error { return words(ctx, wiki) },
		"superconductors":  func() error { return further.superconductors(ctx) },
		"spectra":          func() error { return further.spectra(ctx) },
		"crystals":         func() error { return further.crystals(ctx) },
		"electromagnetism": func() error { return further.electromagnetism(ctx) },
		"extremes":         func() error { return further.extremes(ctx) },
		"molecules":        func() error { return further.molecules(ctx) },
	}
	var err error
	switch {
	case *tell != "":
		err = wikipedia.Tell(ctx, os.Stdout, wikibox.Pinned{Articles: wiki, Revision: *revision}, *tell)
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

// maker is what the parts made from pages and files are given.
type maker struct {
	client *http.Client
	wiki   wikipedia.Source
}

func revisions() (at map[string]int64, err error) {
	err = json.Unmarshal(pages, &at)
	return at, err
}

func elements(ctx context.Context, client *http.Client) error {
	at, err := revisions()
	if err != nil {
		return err
	}
	texts, err := wikibox.Pages(ctx, client, wikipedia.API, at)
	if err != nil {
		return err
	}
	all, err := sources.Elements(texts)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "elements")
	return writeJSON(packed.ElementsFile, all)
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

// fluids makes the equations of state from CoolProp's files (FR-060).
func fluids(ctx context.Context) error {
	var written sources.Formulas
	if err := json.Unmarshal(flows, &written); err != nil {
		return err
	}
	all, err := sources.ReadFluids(ctx, sums, written)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "fluids")
	return writeJSON(packed.FluidsFile, all)
}

// openDatabase is where the Crystallography Open Database keeps its files. It refused https when this
// was written; the SHA-256 is what says that a file is the one meant.
const openDatabase = "http://www.crystallography.net/cod/"

// materials makes the materials from those written by hand, held to their sources
// (FR-080 to FR-083).
func materials(ctx context.Context, client *http.Client, wiki wikipedia.Source) error {
	var in sources.Written
	var more struct{ Materials []sources.Boxed }
	if err := errors.Join(json.Unmarshal(written, &in), json.Unmarshal(boxed, &more)); err != nil {
		return err
	}
	kept, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	boxes, err := revisions()
	if err != nil {
		return err
	}
	maps.Copy(in.Pages, boxes)
	for _, m := range more.Materials {
		in.Pages[m.Words.Article] = m.Words.Revision
	}
	texts, err := wikibox.Pages(ctx, client, wikipedia.API, in.Pages)
	if err != nil {
		return err
	}
	files := map[string]string{}
	for file, sum := range in.Crystals {
		body, err := pinned.Source{Name: file, Address: openDatabase + file}.Read(ctx, "")
		if err == nil {
			err = pinned.Check(file, sum, body)
		}
		if err != nil {
			return err
		}
		files[file] = string(body)
	}
	all, unread, err := sources.Materials(in, texts, files, kept.Elements)
	others, passed, faults := sources.FromBoxes(more.Materials, texts, kept.Elements)
	if err := errors.Join(err, faults); err != nil {
		return err
	}
	metals, undrawn := sources.Metals(kept.Elements, all)
	all = append(append(all, others...), metals...)
	fmt.Println("What the boxes say that is no figure:", errors.Join(unread, passed))
	fmt.Println("Metals whose atoms are not drawn:", undrawn)
	if err := wikibox.Check(ctx, wiki, sources.Passages(all)); err != nil {
		return err
	}
	fmt.Println(len(all), "materials")
	return writeJSON(packed.MaterialsFile, all)
}

// words checks what is said against the articles it is from (FR-011).
func words(ctx context.Context, wiki wikipedia.Source) error {
	d, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	if err := wikibox.Check(ctx, wiki, d.Book.Elements, d.Book.Nuclides); err != nil {
		return err
	}
	fmt.Println(len(d.Book.Elements)+len(d.Book.Nuclides), "passages are as their articles have them")
	return nil
}

func writeJSON(name string, of any) error {
	raw, err := json.MarshalIndent(of, "", " ")
	if err != nil {
		return err
	}
	return write(name, append(raw, '\n'))
}

func write(name string, raw []byte) error {
	fmt.Println(name, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, name), raw, readable)
}
