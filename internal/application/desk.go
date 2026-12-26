// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left, the bookmarks and the words and
// figures of each page, ready to be drawn.
package application

import (
	"slices"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/extremes"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/passage"
	"inkmatter/internal/domain/spectra"
	"inkmatter/internal/domain/superconductors"
)

// Logger takes what went wrong.
type Logger interface {
	Printf(format string, args ...any)
}

// State is what the atlas remembers when it is closed.
type State struct {
	Bookmarks []Page
	// Written are the keys of the notebooks, the latest first; Tools how the pen
	// was left.
	Written []string        `json:",omitempty"`
	Tools   *notebook.Tools `json:",omitempty"`
}

// Store keeps the state.
type Store interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State, error)
	Write(State) error
}

// Sources are what the pages show: the elements, the nuclides with the day their
// table was taken, the fluids, the materials and the words.
type Sources struct {
	Table     *elements.Table
	Chart     *nuclides.Chart
	Dated     string
	Fluids    []fluids.Substance
	Materials []materials.Material
	Book      passage.Book

	Superconductors  superconductors.Atlas
	Spectra          spectra.Atlas
	Crystals         crystals.Atlas
	Electromagnetism electromagnetism.Atlas
	Extremes         extremes.Atlas
	Molecules        molecules.Atlas
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	store Store
	log   Logger
	page  Page
	marks []Page
	// towers and squares never change, so they are made once; names are what a
	// search reads.
	towers  []Tower
	squares []Square
	firmest [][2]float64 // the curve of how firmly nuclei are held
	names   []string
	named   []int // the row each name leads to
	things  []Findable
	// families are the places of each family's materials, by name.
	families [materials.Families][]int
	// diagrams are each worked out when first shown.
	diagrams []*Diagram

	notebooks Notebooks
	kit       *notebook.Kit
	books     map[string]ink.Book // those read, by their keys
	wrote     []string            // the keys of the notebooks, the latest first
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, store Store, books Notebooks, log Logger) *Desk {
	st, err := store.Read()
	if err != nil {
		log.Printf("the bookmarks: %v", err)
	}
	d := &Desk{
		Sources: from, store: store, log: log, towers: towersOf(from), squares: squaresOf(from), firmest: firmestOf(from), diagrams: make([]*Diagram, len(from.Fluids)), families: byFamily(from.Materials),
		notebooks: books, books: map[string]ink.Book{}, wrote: st.Written,
	}
	d.kit = notebook.NewKit(st.Tools, func(notebook.Tools) { d.save() }, log)
	d.things = d.entered()
	d.names, d.named = namesOf(from, d.things)
	d.page = d.usable(Page{})
	for _, m := range st.Bookmarks {
		if m.Subject > Front && m.Subject < subjects {
			d.marks = append(d.marks, d.usable(m).alone())
		}
	}
	return d
}

func (d *Desk) save() error {
	tools := d.kit.Tools()
	err := d.store.Write(State{Bookmarks: d.marks, Written: d.wrote, Tools: &tools})
	if err != nil {
		d.log.Printf("keeping the bookmarks: %v", err)
	}
	return err
}

// Page is what is showing.
func (d *Desk) Page() Page { return d.page }

// Show goes to the page a subject opens on (FR-009).
func (d *Desk) Show(s Subject) {
	d.page.Subject = s
	if t := d.topic(s); t != nil {
		t.open()
		return
	}
	d.page.Materials.View = AllMaterials
	d.First()
}

// First goes to the page its subject opens on: the table or the towers,
// the substances or the families of materials; a material's is its family's list.
func (d *Desk) First() {
	switch d.page.Subject {
	case Elements:
		d.page.Elements.View = TheTable
	case Nuclides:
		d.page.Nuclides.View = Towers
	case Phases:
		d.page.Phases.View = AllSubstances
	case Materials:
		d.page.Materials.first(d.Materials)
	default:
		if t := d.topic(d.page.Subject); t != nil {
			t.first()
		}
	}
}

// Inner reports whether another page of the subject leads to the one showing.
func (d *Desk) Inner() bool {
	at := d.page
	d.First()
	first := d.page
	d.page = at
	return first != at
}

// Move answers the arrows that go to what stands before and after what is
// showing: n is -1 or 1. It stays where there is none.
func (d *Desk) Move(n int) {
	switch d.page.Subject {
	case Elements:
		if z := d.page.Elements.Element + n; d.Table.Has(z) {
			d.page.Elements.Element = z
		}
	case Nuclides:
		d.moveNuclide(n)
	case Phases:
		of := d.inOrder()
		if i := slices.Index(of, d.page.Phases.Of) + n; i >= 0 && i < len(of) {
			view, warm := d.page.Phases.View, d.page.Phases.Warm
			d.OpenSubstance(of[i])
			d.page.Phases.View, d.page.Phases.Warm = view, warm
		}
	case Materials:
		d.moveMaterial(n)
	default:
		if t := d.topic(d.page.Subject); t != nil {
			t.move(n)
		}
	}
}

func (d *Desk) moveNuclide(n int) {
	at := &d.page.Nuclides
	if at.View == OneTower {
		if z := at.Z + n; d.Table.Has(z) {
			d.OpenTower(z)
		}
		return
	}
	of := d.Chart.Of(at.Z)
	if i := d.among(of) + n; i >= 0 && i < len(of) {
		d.choose(of[i])
	}
}

// Article is the title of the article about what is showing; empty when there is
// none.
func (d *Desk) Article() string {
	if t := d.topic(d.page.Subject); t != nil {
		return t.article()
	}
	switch d.page.Subject {
	case Elements:
		return d.Book.Elements[d.chosen().Symbol].Article
	case Phases:
		return d.substance().Name
	case Materials:
		return d.wordsOf(d.material()).Article
	case Front:
		return ""
	}
	n := d.nuclide()
	if p, ok := d.Book.Nuclides[d.name(n.Z, n.N)]; ok {
		return p.Article
	}
	if n.Z == 0 {
		return neutronName
	}
	return "Isotopes of " + d.Table.Of(n.Z).Lower()
}

// Keep bookmarks the page showing (FR-006) and says what came of it (FR-007).
func (d *Desk) Keep() string {
	before, mark := d.marks, d.page.alone()
	d.marks = append([]Page{mark}, slices.DeleteFunc(slices.Clone(d.marks), func(m Page) bool { return m == mark })...)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return NoteKept
}

// Drop removes the bookmark in place i and says so when it cannot.
func (d *Desk) Drop(i int) string {
	before := d.marks
	d.marks = slices.Delete(slices.Clone(d.marks), i, i+1)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return ""
}
