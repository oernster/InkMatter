// Package app is the atlas's own pages as the shared run loop shows them: which
// frame is drawn for what the desk is on and what a tap on one of them does.
package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkMatter hit a problem"

// Painter draws the atlas's frames in one layout.
type Painter interface {
	loop.Painter
	Geometry() layout.Geometry

	Front(of application.FrontPage) atlas.Drawn
	Table(h worded.Head, of application.TablePage) atlas.Drawn
	Element(h worded.Head, of application.ElementPage, says string) atlas.Drawn
	// Figures is a page of every figure of a thing.
	Figures(h worded.Head, of worded.Figures, page int, says string) atlas.Drawn
	Compared(h worded.Head, of application.ComparePage) atlas.Drawn
	Towers(h worded.Head, of application.TowersPage) atlas.Drawn
	// TowerAt is the element whose tower is at a place on the page of them.
	TowerAt(of application.TowersPage, at image.Point) (z int, ok bool)
	OneTower(h worded.Head, of application.OneTowerPage) atlas.Drawn
	// SlabAt is the nuclide whose slab is at a place on the page of one tower.
	SlabAt(of application.OneTowerPage, at image.Point) (z, n int, ok bool)
	Chart(h worded.Head, of application.ChartPage) atlas.Drawn
	// ChartAt is the protons and neutrons at a place on the whole chart.
	ChartAt(at image.Point) (z, n int)
	Region(h worded.Head, of application.RegionPage) atlas.Drawn
	Nucleus(h worded.Head, of application.NucleusPage) atlas.Drawn
	Chain(h worded.Head, of application.ChainPage) atlas.Drawn
	Nuclide(h worded.Head, of application.NuclidePage, says string) atlas.Drawn

	Substances(h worded.Head, of application.SubstancesPage, page int) atlas.Drawn
	Diagrams(h worded.Head, of []application.SubstanceTile, byName bool, page int) atlas.Drawn
	Substance(h worded.Head, of application.SubstancePage, says string) atlas.Drawn
	Setting(h worded.Head, of application.SettingPage) atlas.Drawn
	Path(h worded.Head, of application.PathPage, says string) atlas.Drawn
	Families(h worded.Head, of application.FamiliesPage) atlas.Drawn
	Family(h worded.Head, of application.FamilyPage, page int) atlas.Drawn
	Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn
	Material(h worded.Head, of application.MaterialPage, says string) atlas.Drawn
	Solids(h worded.Head, of application.MaterialsPage) atlas.Drawn

	superconductorsPainter
	spectraPainter
	crystalsPainter
	electromagnetismPainter
	extremesPainter
	moleculesPainter

	Properties(labels []string, on int) atlas.Drawn
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	loop.Tablet
	Desk     *application.Desk
	Painters loop.Painters[Painter]
}

// kind is what is showing.
type kind int

const (
	// onPage is the desk's own page; the others open over it and Back goes
	// back to it.
	onPage   kind = iota
	onShow        // the properties the table can be coloured by
	onPick        // the table, asking for an element
	onTyping      // a quantity
	onShelf       // the families, asking for a material
	onFamily      // one family, asking for one
)

// wanted is what the element or the material tapped on a page that asks is for: a
// place in the comparison or a look at the element's nuclides.
type wanted int

const (
	firstOfTwo wanted = iota
	secondOfTwo
	itsNuclides
)

// view is what is showing with all it needs to be drawn again as it was left.
type view struct {
	kind kind
	page int
	want wanted
	// family is the one opened while a material is asked for.
	family int
	entry  application.Entry
}

// pages are the atlas's own.
type pages struct {
	desk     *application.Desk
	painters loop.Painters[Painter]
	view     view
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *loop.Loop {
	return loop.New(d.Tablet, loop.Atlas{
		Fault: InternalFault, Desk: d.Desk, Pages: &pages{desk: d.Desk, painters: d.Painters},
		Painter: func(l surface.Layout) loop.Painter { return d.Painters.For(l) },
	})
}

// Turn goes to a page of the list showing; Leave back to the desk's own page.
func (a *pages) Turn(page int) { a.view.page = page }
func (a *pages) Leave()        { a.view = view{} }

// Page is what is showing, drawn.
func (a *pages) Page(l surface.Layout, says string) atlas.Drawn {
	p, desk, v := a.painters.For(l), a.desk, &a.view
	switch v.kind {
	case onShow:
		return p.Properties(desk.Choices())
	case onPick:
		return p.Table(desk.Head(), desk.Asking(a.question()))
	case onTyping:
		return p.Setting(desk.Head(), desk.SettingOf(v.entry))
	case onShelf:
		return p.Families(desk.Head(), desk.FamiliesAsking(int(v.want)))
	case onFamily:
		return p.Family(desk.Head(), desk.FamilyAsking(v.family, int(v.want)), v.page)
	}
	switch desk.Page().Subject {
	case application.Elements:
		return a.elements(p, says)
	case application.Nuclides:
		return a.nuclides(p, says)
	case application.Phases:
		return a.phases(p, says)
	case application.Materials:
		return a.materials(p, says)
	case application.Superconductors:
		return a.superconductors(p, says)
	case application.Spectra:
		return a.spectra(p, says)
	case application.Crystals:
		return a.crystals(p, says)
	case application.Electromagnetism:
		return a.electromagnetism(p)
	case application.Extremes:
		return a.extremes(p, says)
	case application.Molecules:
		return a.molecules(p, says)
	}
	return p.Front(desk.TheFront())
}

// question is what the table asks.
func (a *pages) question() string {
	if a.view.want == itsNuclides {
		return application.PickRegion
	}
	return a.desk.CompareWith(int(a.view.want))
}

func (a *pages) elements(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Elements.View {
	case application.OneElement:
		return p.Element(desk.Head(), desk.TheElement(), says)
	case application.AllOfElement:
		return p.Figures(desk.Head(), desk.TheElementSheet(), a.view.page, says)
	case application.TwoElements:
		return p.Compared(desk.Head(), desk.Compared())
	}
	return p.Table(desk.Head(), desk.TheTable())
}

func (a *pages) nuclides(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Nuclides.View {
	case application.WholeChart:
		return p.Chart(desk.Head(), desk.TheChart())
	case application.Closer:
		return p.Region(desk.Head(), desk.Region())
	case application.OneNuclide:
		return p.Nuclide(desk.Head(), desk.TheNuclide(), says)
	case application.AllOfNuclide:
		return p.Nucleus(desk.Head(), desk.TheNucleus())
	case application.ItsChain:
		return p.Chain(desk.Head(), desk.TheChain())
	case application.OneTower:
		return p.OneTower(desk.Head(), desk.TheTower())
	}
	return p.Towers(desk.Head(), desk.TheTowers())
}
