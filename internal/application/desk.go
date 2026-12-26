// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left, the bookmarks and the words and
// figures of each page, ready to be drawn.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/extremes"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/spectra"
	"inkmatter/internal/domain/superconductors"
	"inkmatter/internal/domain/words"
)

// Sources are what the pages show: the elements, the nuclides with the day their
// table was taken, the fluids, the materials and the words.
type Sources struct {
	Table     *elements.Table
	Chart     *nuclides.Chart
	Dated     string
	Fluids    []fluids.Substance
	Materials []materials.Material
	Book      words.Book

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
	*atlas.Desk[Subject, Page]
	page Page
	// towers and squares never change, so they are made once; names are what a
	// search reads.
	towers  []Tower
	squares []Square
	firmest [][2]float64 // the curve of how firmly nuclei are held
	names   atlas.Names
	// families are the places of each family's materials, by name.
	families [materials.Families][]int
	// diagrams are each worked out when first shown.
	diagrams []*Diagram
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{
		Sources: from, towers: towersOf(from), squares: squaresOf(from), firmest: firmestOf(from), diagrams: make([]*Diagram, len(from.Fluids)), families: byFamily(from.Materials),
	}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	d.names = namesOf(from, d.Things())
	return d
}
