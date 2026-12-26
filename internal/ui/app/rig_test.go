package app

import (
	"context"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

// places are those the last frame drawn answers taps in.
type places struct {
	mu  sync.Mutex
	now []paint.Spot
}

func (p *places) set(spots []paint.Spot) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = spots
}

func (p *places) find(act paint.Act, at int) (image.Rectangle, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act && s.At == at {
			return s.Box, true
		}
	}
	return image.Rectangle{}, false
}

// first is what the first place that does act is of.
func (p *places) first(act paint.Act) (at int, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act {
			return s.At, true
		}
	}
	return 0, false
}

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing.
type drawn struct {
	*paint.Painter
	places *places
	// boom makes the whole chart's page panic.
	boom bool
}

func (p drawn) frame(format string, args ...any) *image.RGBA {
	return commonkit.Frame(p.Geometry().Width, p.Geometry().Height, format, args...)
}

func (p drawn) said(d paint.Drawn, format string, args ...any) paint.Drawn {
	p.places.set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

func namesOf(rows []application.Listed) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return strings.Join(out, ", ")
}

func (p drawn) Message(title, detail string) paint.Drawn {
	return p.said(p.Painter.Message(title, detail), "message %s: %s", title, detail)
}

func (p drawn) Front(of application.TowersPage) paint.Drawn {
	return p.said(p.Painter.Front(of), "front")
}

func (p drawn) Table(h application.Head, of application.TablePage) paint.Drawn {
	return p.said(p.Painter.Table(h, of), "table by %d with %s: %s", of.Property, of.Name, of.Asks)
}

func (p drawn) Element(h application.Head, of application.ElementPage, says string) paint.Drawn {
	return p.said(p.Painter.Element(h, of, says), "element %s: %s", of.Name, says)
}

func (p drawn) Compared(h application.Head, of application.ComparePage) paint.Drawn {
	return p.said(p.Painter.Compared(h, of), "compared %s and %s", of.Names[0], of.Names[1])
}

func (p drawn) Towers(h application.Head, of application.TowersPage) paint.Drawn {
	return p.said(p.Painter.Towers(h, of), "towers")
}

func (p drawn) OneTower(h application.Head, of application.OneTowerPage) paint.Drawn {
	return p.said(p.Painter.OneTower(h, of), "tower of %s", of.Name)
}

func (p drawn) Chart(h application.Head, of application.ChartPage) paint.Drawn {
	if p.boom {
		panic("paint bug")
	}
	return p.said(p.Painter.Chart(h, of), "chart")
}

func (p drawn) Region(h application.Head, of application.RegionPage) paint.Drawn {
	return p.said(p.Painter.Region(h, of), "region from %d %d round %s", of.LeastZ, of.LeastN, of.Name)
}

func (p drawn) Nuclide(h application.Head, of application.NuclidePage, says string) paint.Drawn {
	passed := ""
	if of.Curve != nil {
		passed = of.Curve.Says
	}
	return p.said(p.Painter.Nuclide(h, of, says), "nuclide %s, %s: %s", of.Name, passed, says)
}

func (p drawn) Properties(labels []string, on int) paint.Drawn {
	return p.said(p.Painter.Properties(labels, on), "properties at %s", labels[on])
}

func (p drawn) Bookmarks(rows []application.Listed, keeps bool, note string, page int) paint.Drawn {
	return p.said(p.Painter.Bookmarks(rows, keeps, note, page), "bookmarks %d, page %d, keeps %v: %s", len(rows), page, keeps, note)
}

func (p drawn) Find(of application.Search, page int) paint.Drawn {
	return p.said(p.Painter.Find(of, page), "find %q, page %d: %s%s", of.Typed, page, namesOf(of.Rows), of.None)
}

func (p drawn) Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn {
	return p.said(p.Painter.Article(r, l, page), "article %s %d/%d", r.Topic.Title, page, l.Pages())
}

func (p drawn) Menu() *image.RGBA                       { return p.frame("menu") }
func (p drawn) About(screens.About) *image.RGBA         { return p.frame("about") }
func (p drawn) Licence(v story.View, _ int) *image.RGBA { return p.frame("licence %s", v.Title) }

// rig is the app over what is built in and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	t      *testing.T
	screen *commonkit.Screen
	places *places
	lib    *commonkit.Library
	web    *commonkit.Web
	store  *testkit.Kept
	boom   bool
	holds  commonkit.Holds
	log    *commonkit.Log
	done   chan struct{}
}

func newRig(t *testing.T) *rig {
	web := commonkit.NewWeb()
	return &rig{t: t, screen: commonkit.NewScreen(surface.Portrait), places: &places{}, lib: commonkit.NewLibrary(), web: web,
		store: &testkit.Kept{}, log: &commonkit.Log{}, done: make(chan struct{})}
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	painter := func(g layout.Geometry) Painter {
		return drawn{paint.New(g, fonts, screens.About{}), r.places, r.boom}
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := New(Deps{
		Desk:  application.Open(testkit.Sources(), r.store, r.log),
		Stock: reading.Stock{Source: r.web, Library: r.lib, Pictures: r.web, Log: r.log},
		Has:   paint.Has(fonts), Log: r.log,
		Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
		Screen:   r.screen, After: time.After, Awake: r.holds.Hold,
	})
	go func() {
		defer close(r.done)
		a.Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); commonkit.Stopped(r.t, r.done) })
}

// opened is the app running, showing a subject.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.sees("front")
	if s != application.Front {
		r.does(paint.Open, r.tile(s))
		r.sees(map[application.Subject]string{application.Elements: "table", application.Nuclides: "towers"}[s])
	}
	return r
}

func (r *rig) tile(s application.Subject) int {
	for i, o := range application.Subjects {
		if o == s {
			return i
		}
	}
	r.t.Fatalf("no tile opens %v", s)
	return 0
}

func (r *rig) sees(parts ...string) commonkit.Shown {
	r.t.Helper()
	return r.screen.Sees(r.t, parts...)
}

func (r *rig) box(act paint.Act, at int) image.Rectangle {
	r.t.Helper()
	box, ok := r.places.find(act, at)
	if !ok {
		r.t.Fatalf("nothing showing does %d at %d", act, at)
	}
	return box
}

// does taps the place that does act on the frame showing.
func (r *rig) does(act paint.Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.box(act, at))
}

// along taps so far across the place that does act.
func (r *rig) along(act paint.Act, part float64) {
	r.t.Helper()
	box := r.box(act, 0)
	r.screen.Tap(image.Pt(box.Min.X+int(part*float64(box.Dx())), box.Min.Y+box.Dy()/2))
}

// taps taps a place on the frame showing.
func (r *rig) taps(at image.Point) { r.screen.Tap(at) }

// menu opens the corner menu and taps a button of it.
func (r *rig) menu(button int) {
	r.t.Helper()
	r.does(paint.Menu, 0)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[button])
}

// key taps the key of a board that types or does something.
func (r *rig) key(board []keys.Key, types string, does keys.Doing) {
	r.t.Helper()
	for i, k := range board {
		if k.Types == types && k.Does == does {
			r.does(paint.Key, i)
			return
		}
	}
	r.t.Fatalf("no key types %q", types)
}

// types taps a key for each letter or digit, seeing it drawn before the next.
func (r *rig) types(board []keys.Key, word string) {
	r.t.Helper()
	for _, l := range word {
		r.key(board, string(l), keys.Typing)
		r.sees()
	}
}
