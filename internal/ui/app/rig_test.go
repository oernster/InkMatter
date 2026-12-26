package app

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

// places are those the last frame drawn answers taps in: a page's and a
// notebook's.
type places struct {
	page commonkit.Places[paint.Act]
	pad  commonkit.Places[writing.Act]
}

// rig is the app over what is built in and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	t      *testing.T
	screen *commonkit.Screen
	places *places
	lib    *commonkit.Library
	web    *commonkit.Web
	store  *testkit.Kept
	books  *commonkit.Notebooks[string]
	boom   bool
	holds  commonkit.Holds
	log    *commonkit.Log
	done   chan struct{}
}

func newRig(t *testing.T) *rig {
	web := commonkit.NewWeb()
	return &rig{t: t, screen: commonkit.NewScreen(surface.Portrait), places: &places{}, lib: commonkit.NewLibrary(), web: web,
		store: &testkit.Kept{}, books: &commonkit.Notebooks[string]{}, log: &commonkit.Log{}, done: make(chan struct{})}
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
		Desk:  application.Open(testkit.Sources(), r.store, r.books, r.log),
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
		page, old := map[application.Subject]string{application.Elements: "table", application.Nuclides: "towers", application.Phases: "substances", application.Materials: "families"}[s]
		if !old { // the page a further subject opens on has the subject's name
			page = strings.ToLower(s.String())
		}
		r.sees(page)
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
	return r.places.page.Find(r.t, act, at)
}

// pens taps the place of a notebook that does act.
func (r *rig) pens(act writing.Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.places.pad.Find(r.t, act, at))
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
	r.press(paint.Key, board, types, does)
}

func (r *rig) press(act paint.Act, board []keys.Key, types string, does keys.Doing) {
	r.t.Helper()
	for i, k := range board {
		if k.Types == types && k.Does == does {
			r.does(act, i)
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
