// Package app is the atlas's run loop: it draws what is showing in the layout
// the tablet is held in, answers taps from the places the frame was drawn with
// and has the articles asked for fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkMatter hit a problem"

// Painter draws the atlas's frames in one layout.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Message(title, detail string) paint.Drawn

	Front(of application.FrontPage) paint.Drawn
	Table(h application.Head, of application.TablePage) paint.Drawn
	Element(h application.Head, of application.ElementPage, says string) paint.Drawn
	// Sheet is a page of every figure of a thing.
	Sheet(h application.Head, of application.SheetPage, page int, says string) paint.Drawn
	Compared(h application.Head, of application.ComparePage) paint.Drawn
	Towers(h application.Head, of application.TowersPage) paint.Drawn
	// TowerAt is the element whose tower is at a place on the page of them.
	TowerAt(of application.TowersPage, at image.Point) (z int, ok bool)
	OneTower(h application.Head, of application.OneTowerPage) paint.Drawn
	// SlabAt is the nuclide whose slab is at a place on the page of one tower.
	SlabAt(of application.OneTowerPage, at image.Point) (z, n int, ok bool)
	Chart(h application.Head, of application.ChartPage) paint.Drawn
	// ChartAt is the protons and neutrons at a place on the whole chart.
	ChartAt(at image.Point) (z, n int)
	Region(h application.Head, of application.RegionPage) paint.Drawn
	Nucleus(h application.Head, of application.NucleusPage) paint.Drawn
	Chain(h application.Head, of application.ChainPage) paint.Drawn
	Nuclide(h application.Head, of application.NuclidePage, says string) paint.Drawn

	Substances(h application.Head, of application.SubstancesPage, page int) paint.Drawn
	Diagrams(h application.Head, of []application.SubstanceTile, byName bool, page int) paint.Drawn
	Substance(h application.Head, of application.SubstancePage, says string) paint.Drawn
	Setting(h application.Head, of application.SettingPage) paint.Drawn
	Path(h application.Head, of application.PathPage, says string) paint.Drawn
	Families(h application.Head, of application.FamiliesPage) paint.Drawn
	Family(h application.Head, of application.FamilyPage, page int) paint.Drawn
	Ranked(h application.Head, of application.RankedPage, page int) paint.Drawn
	Material(h application.Head, of application.MaterialPage, says string) paint.Drawn
	Solids(h application.Head, of application.MaterialsPage) paint.Drawn

	superconductorsPainter
	spectraPainter
	crystalsPainter
	electromagnetismPainter
	extremesPainter
	moleculesPainter

	// Pad draws the notebooks and Notes the list of them.
	Pad() writing.Drawer
	Notes(of []application.Written, page int) paint.Drawn

	Properties(labels []string, on int) paint.Drawn
	Bookmarks(rows []application.Listed, keeps, written bool, note string, page int) paint.Drawn
	Find(of application.Search, page int) paint.Drawn

	Lay(v story.View) screens.StoryLayout
	Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn
}

// Painters are the painters for both layouts (FR-008).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Desk  *application.Desk
	Stock reading.Stock
	// Has reports whether the font has a letter.
	Has      func(rune) bool
	Log      application.Logger
	Painters Painters
	Screen   writing.Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// kind is what is showing.
type kind int

const (
	// onPage is the desk's own page; the others open over it and Back goes
	// back to it.
	onPage kind = iota
	onBookmarks
	onFind
	onShow   // the properties the table can be coloured by
	onPick   // the table, asking for an element
	onTyping // a quantity
	onShelf  // the families, asking for a material
	onFamily // one family, asking for one
	onNotes  // the list of them
	onArticle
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
	kind  kind
	page  int
	note  string // said until the next tap
	typed string
	want  wanted
	// family is the one opened while a material is asked for.
	family int
	entry  application.Entry
}

// App runs one session. Only the run loop's goroutine touches it; the work
// beside the loop answers through channels.
type App struct {
	d     Deps
	view  view
	spots []paint.Spot

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
}

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *App {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return d.Stock.Pictures.Picture(ctx, w.Link)
	}
	return &App{d: d, pictures: reader.NewLoader(read, d.Awake, d.Log), fetcher: reader.NewFetcher(d.Stock, d.Awake, d.Log)}
}

// Run shows the atlas until ctx ends, the window closes or the menu closes it.
func (a *App) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	a.draw(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(ctx)
		case f := <-a.fetcher.Fetched():
			a.guard(func() { a.tookArticle(ctx, f) })
		case b := <-a.pictures.Loaded():
			a.guard(func() { a.tookPictures(ctx, b) })
		case p := <-a.d.Screen.Taps():
			if a.tap(ctx, p) {
				return
			}
		}
	}
}

// draw shows what is showing in the layout the screen is in.
func (a *App) draw(ctx context.Context) {
	a.guard(func() { a.show(a.frame(ctx)) })
}

func (a *App) show(d paint.Drawn) {
	a.spots = d.Spots
	a.session().Show(d.Frame)
}

// frame is what is showing, drawn.
func (a *App) frame(ctx context.Context) paint.Drawn {
	p, desk, v := a.painter(), a.d.Desk, &a.view
	switch v.kind {
	case onBookmarks:
		rows, keeps := desk.Bookmarks()
		return p.Bookmarks(rows, keeps, desk.HasNotes(), v.note, v.page)
	case onFind:
		return p.Find(desk.Find(v.typed), v.page)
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
	case onNotes:
		return p.Notes(desk.Notes(), v.page)
	case onArticle:
		v.page = a.article.Turn(ctx, a.pictures, nil, a.d.Screen.Layout(), p.Lay, v.page)
		return p.Article(a.article.Reading, a.article.Laid, v.page)
	}
	switch desk.Page().Subject {
	case application.Elements:
		return a.elements(p)
	case application.Nuclides:
		return a.nuclides(p)
	case application.Phases:
		return a.phases(p)
	case application.Materials:
		return a.materials(p)
	case application.Superconductors:
		return a.superconductors(p)
	case application.Spectra:
		return a.spectra(p)
	case application.Crystals:
		return a.crystals(p)
	case application.Electromagnetism:
		return a.electromagnetism(p)
	case application.Extremes:
		return a.extremes(p)
	case application.Molecules:
		return a.molecules(p)
	}
	return p.Front(desk.TheFront())
}

// question is what the table asks.
func (a *App) question() string {
	if a.view.want == itsNuclides {
		return application.PickRegion
	}
	return a.d.Desk.CompareWith(int(a.view.want))
}

func (a *App) elements(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Elements.View {
	case application.OneElement:
		return p.Element(desk.Head(), desk.TheElement(), a.says())
	case application.AllOfElement:
		return p.Sheet(desk.Head(), desk.TheElementSheet(), a.view.page, a.says())
	case application.TwoElements:
		return p.Compared(desk.Head(), desk.Compared())
	}
	return p.Table(desk.Head(), desk.TheTable())
}

func (a *App) nuclides(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Nuclides.View {
	case application.WholeChart:
		return p.Chart(desk.Head(), desk.TheChart())
	case application.Closer:
		return p.Region(desk.Head(), desk.Region())
	case application.OneNuclide:
		return p.Nuclide(desk.Head(), desk.TheNuclide(), a.says())
	case application.AllOfNuclide:
		return p.Nucleus(desk.Head(), desk.TheNucleus())
	case application.ItsChain:
		return p.Chain(desk.Head(), desk.TheChain())
	case application.OneTower:
		return p.OneTower(desk.Head(), desk.TheTower())
	}
	return p.Towers(desk.Head(), desk.TheTowers())
}

// says is how the article about the page showing is coming.
func (a *App) says() string { return a.fetcher.Says(a.d.Desk.Article()) }

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	a.show(a.painter().Message(InternalFault, detail))
}
