package app

import (
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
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
	r.does(paint.About, 0)
	r.sees("element Iron")
	return r
}

// whole waits until an article with both its pictures is kept.
func (r *rig) whole(title string) {
	r.t.Helper()
	commonkit.Eventually(r.t, "the pictures are kept", func() bool {
		return r.web.Has(commonkit.PictureLink(title+".jpg")) && r.web.Has(commonkit.PictureLink(title+commonkit.LastPicture))
	})
	commonkit.Eventually(r.t, "the tablet may sleep", func() bool { return r.holds.Held() == 0 })
}

// FR-012, NFR-NET-001: an article is asked for by a tap only, opens, turns with
// the tablet, goes back to its page and opens again with the network off.
func TestReading(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	if n := r.web.Requests(); n != 0 {
		t.Errorf("%d requests before anything was asked for", n)
	}
	r.does(paint.Read, 0)
	r.sees("article " + iron + " 0/")
	r.whole(iron)
	r.does(paint.Turn, 1)
	r.sees("article " + iron + " 1/")
	r.screen.Turn(t, surface.Landscape)
	r.sees("article " + iron)
	r.does(paint.Back, 0)
	r.sees("element Iron")

	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	asked := r.web.Requests()
	r.does(paint.Read, 0)
	r.sees("article " + iron)
	if n := r.web.Requests(); n != asked {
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
		r.web.Set(func(w *commonkit.Web) { w.Err = c.err })
		r.does(paint.Read, 0)
		r.sees("element Iron", c.says)
	}
	r.does(paint.Move, 1)
	if f := r.sees("element Cobalt"); strings.Contains(f.Kind, reader.SaysNone) {
		t.Error("the next page still says it")
	}
}

// An article that comes once the reader has gone elsewhere does not open.
func TestAnArticleThatComesLate(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	held := make(chan struct{})
	r.web.Set(func(w *commonkit.Web) { w.Held = held })
	r.does(paint.Read, 0)
	r.sees(reader.SaysFetching)
	r.does(paint.Move, 1)
	r.sees("element Cobalt")
	r.does(paint.Read, 0)
	r.sees("Cobalt", reader.SaysFetching)
	close(held)
	r.sees("article " + cobalt)
	r.does(paint.Back, 0)
	r.sees("element Cobalt")
}

// A panic beside the run loop is said on the screen; a kept article that cannot
// be read is fetched again.
func TestReadingFaults(t *testing.T) {
	t.Parallel()
	r := onIron(t)
	r.web.Set(func(w *commonkit.Web) { w.Boom = true })
	r.does(paint.Read, 0)
	r.sees("message "+InternalFault, "web bug")
	r.web.Set(func(w *commonkit.Web) { w.Boom = false })
	r.does(paint.Menu, 0)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees("element Iron")
	r.lib.Boom(iron)
	r.does(paint.Read, 0)
	r.sees("message " + InternalFault)
}
