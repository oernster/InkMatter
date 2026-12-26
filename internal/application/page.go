package application

import (
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

// Subject is a part of the atlas with a tile of its own. What is kept has its
// number, so a new one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Elements
	Nuclides
	Phases
	Materials
	Superconductors
	Spectra
	Crystals
	Electromagnetism
	Extremes
	Molecules
	subjects
)

// Subjects are those with a tile on the front page (FR-001).
var Subjects = []Subject{Elements, Nuclides, Phases, Materials, Superconductors, Spectra, Crystals, Electromagnetism, Extremes, Molecules}

// ElementsView is a page about the elements.
type ElementsView int

const (
	TheTable ElementsView = iota
	OneElement
	TwoElements
	AllOfElement
	elementsViews
)

// NuclidesView is a page about the nuclides.
type NuclidesView int

const (
	Towers NuclidesView = iota
	WholeChart
	Closer
	OneNuclide
	OneTower
	AllOfNuclide
	ItsChain
	nuclidesViews
)

// ElementsAt is where the reader is among the elements: the element chosen, the
// one beside it when two are compared and the property the table is coloured by.
type ElementsAt struct {
	View     ElementsView
	Element  int
	Also     int
	Property elements.Property
}

// NuclidesAt is where the reader is among the nuclides: the one chosen, the
// corner of the region with the fewest protons and neutrons, the tenths of a
// half-life passed at the marker.
type NuclidesAt struct {
	View         NuclidesView
	Z, N         int
	LeastZ       int
	LeastN       int
	PassedTenths int
}

// Page is what is showing with where each subject was left since the atlas
// opened. A bookmark is one with its own subject's place alone.
type Page struct {
	Subject   Subject
	Elements  ElementsAt
	Nuclides  NuclidesAt
	Phases    PhasesAt
	Materials MaterialsAt

	Superconductors  SuperconductorsAt
	Spectra          SpectraAt
	Crystals         CrystalsAt
	Electromagnetism ElectromagnetismAt
	Extremes         ExtremesAt
	Molecules        MoleculesAt
}

// What each subject shows the first time (FR-009).
const (
	iron           = 26
	carbon         = 6
	inCarbon14     = 8 // neutrons
	tenths         = 10
	firstHalfLives = 2
	mostHalfLives  = 6
)

// The region's size in nuclides (FR-041).
const (
	RegionWide = 10
	RegionTall = 8
)

// alone is p with nothing of the subject not showing.
func (p Page) alone() Page {
	return Page{Subject: p.Subject}.with(p)
}

// with is p with the place in its subject that from has.
func (p Page) with(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Elements:
		p.Elements = from.Elements
	case Nuclides:
		p.Nuclides = from.Nuclides
	case Phases:
		p.Phases = from.Phases
	case Materials:
		p.Materials = from.Materials
	case Superconductors:
		p.Superconductors = from.Superconductors
	case Spectra:
		p.Spectra = from.Spectra
	case Crystals:
		p.Crystals = from.Crystals
	case Electromagnetism:
		p.Electromagnetism = from.Electromagnetism
	case Extremes:
		p.Extremes = from.Extremes
	case Molecules:
		p.Molecules = from.Molecules
	}
	return p
}

// usable is p with whatever does not hold replaced by where its subject opens
// the first time.
func (d *Desk) usable(p Page) Page {
	e, n := &p.Elements, &p.Nuclides
	if !d.Table.Has(e.Element) {
		*e = ElementsAt{Element: iron}
	}
	if !d.Table.Has(e.Also) {
		e.Also = 0
	}
	if e.Property < 0 || e.Property >= elements.Properties {
		e.Property = elements.Families
	}
	if e.View < 0 || e.View >= elementsViews || e.View == TwoElements && e.Also == 0 {
		e.View = TheTable
	}
	if _, ok := d.Chart.At(n.Z, n.N); !ok || (n.Z == 0 && n.N == 0) {
		*n = NuclidesAt{Z: carbon, N: inCarbon14, PassedTenths: firstHalfLives * tenths}
		n.centre(d.Chart)
	}
	if n.View < 0 || n.View >= nuclidesViews || n.View == OneTower && n.Z == 0 {
		n.View = Towers
	}
	n.PassedTenths = min(max(0, n.PassedTenths), mostHalfLives*tenths)
	n.LeastZ, n.LeastN = n.held(d.Chart, n.LeastZ, n.LeastN)
	if !n.showing(n.Z, n.N) {
		n.centre(d.Chart)
	}
	p.Phases, p.Materials = d.usablePhases(p.Phases), d.usableMaterials(p.Materials)
	for _, s := range further {
		d.topic(s).usable(&p)
	}
	return p
}

// centre puts the region about the nuclide chosen, as near as the chart's edges
// let it.
func (n *NuclidesAt) centre(c *nuclides.Chart) {
	n.LeastZ, n.LeastN = n.held(c, n.Z-RegionTall/2, n.N-RegionWide/2)
}

// held is a corner moved to where the region lies on the chart.
func (n *NuclidesAt) held(c *nuclides.Chart, leastZ, leastN int) (z, of int) {
	return min(max(0, leastZ), max(0, c.MostZ+1-RegionTall)), min(max(0, leastN), max(0, c.MostN+1-RegionWide))
}

// showing reports whether the region holds z protons and n neutrons.
func (n *NuclidesAt) showing(z, of int) bool {
	return z >= n.LeastZ && z < n.LeastZ+RegionTall && of >= n.LeastN && of < n.LeastN+RegionWide
}

// Return shows the bookmark in place i.
func (d *Desk) Return(i int) {
	d.page = d.page.with(d.marks[i])
}
