package app

import (
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/reader"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

const (
	iron   = "Iron"
	cobalt = "Cobalt"
)

// onIron is the app running on the page of iron.
func onIron(t *testing.T) *rig {
	r := opened(t, application.Elements)
	r.Does(paint.About, 0)
	r.Sees("element Iron")
	return r
}

// FR-012, NFR-NET-001: an article is asked for by a tap only, opens, turns with
// the tablet, goes back to its page and opens again with the network off.
func TestReading(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	if n := r.Web.Requests(); n != 0 {
		t.Errorf("%d requests before anything was asked for", n)
	}
	r.Does(atlas.Read, 0)
	r.Sees("article " + iron + " 0/")
	r.Whole(iron)
	r.Does(atlas.Turn, 1)
	r.Sees("article " + iron + " 1/")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("article " + iron)
	r.Does(atlas.Back, 0)
	r.Sees("element Iron")

	r.Web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	asked := r.Web.Requests()
	r.Does(atlas.Read, 0)
	r.Sees("article " + iron)
	if n := r.Web.Requests(); n != asked {
		t.Errorf("%d requests for an article that is kept", n-asked)
	}
}

// FR-013: why an article cannot be had is said on its page until the next tap.
func TestAnArticleThatCannotBeHad(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	for _, c := range []struct {
		err  error
		says string
	}{{commonkit.ErrDown, reader.SaysOffline}, {reading.ErrRefused, reader.SaysRefused}, {reading.ErrNoArticle, reader.SaysNone}} {
		r.Web.Set(func(w *commonkit.Web) { w.Err = c.err })
		r.Does(atlas.Read, 0)
		r.Sees("element Iron", c.says)
	}
	r.Does(atlas.Move, 1)
	if f := r.Sees("element Cobalt"); strings.Contains(f.Kind, reader.SaysNone) {
		t.Error("the next page still says it")
	}
}

// An article that comes once the reader has gone elsewhere does not open.
func TestAnArticleThatComesLate(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	held := make(chan struct{})
	r.Web.Set(func(w *commonkit.Web) { w.Held = held })
	r.Does(atlas.Read, 0)
	r.Sees(reader.SaysFetching)
	r.Does(atlas.Move, 1)
	r.Sees("element Cobalt")
	r.Does(atlas.Read, 0)
	r.Sees("Cobalt", reader.SaysFetching)
	close(held)
	r.Sees("article " + cobalt)
	r.Does(atlas.Back, 0)
	r.Sees("element Cobalt")
}

// A panic beside the run loop is said on the screen; a kept article that cannot
// be read is fetched again.
func TestReadingFaults(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	r.Web.Set(func(w *commonkit.Web) { w.Boom = true })
	r.Does(atlas.Read, 0)
	r.Sees("message "+InternalFault, "web bug")
	r.Web.Set(func(w *commonkit.Web) { w.Boom = false })
	r.Does(atlas.Menu, 0)
	r.Sees("menu")
	r.Screen.TapIn(layout.Portrait.Menu[atlas.MenuBack])
	r.Sees("element Iron")
	r.Lib.Boom(iron)
	r.Does(atlas.Read, 0)
	r.Sees("message " + InternalFault)
}
