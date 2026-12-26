package app

import (
	"context"
	"image"

	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored. The controls along the foot and the menu answer a little beyond
// their edges too.
func (a *App) tap(ctx context.Context, at image.Point) (gone bool) {
	s, ok := spots.Hit(a.spots, at, func(act paint.Act) bool { return act == paint.Go || act == paint.Menu })
	if !ok {
		return false
	}
	if s.Act == paint.Menu {
		gone = a.menu(ctx)
	} else {
		faulted := true
		a.guard(func() { gone = a.answer(ctx, s, at); faulted = false })
		if faulted {
			return false // the screen that says so stays
		}
	}
	if !gone {
		a.draw(ctx)
	}
	return gone
}

// answer does what a tap asks; gone reports that the run is over.
func (a *App) answer(ctx context.Context, s paint.Spot, at image.Point) (gone bool) {
	desk, v := a.d.Desk, &a.view
	if s.Act == paint.Read {
		a.read(ctx)
		return false
	}
	// Whatever was being fetched or said of an article is let go.
	a.fetcher.Forget()
	v.note = ""
	switch s.Act {
	case paint.Go:
		return a.navigate(ctx, s.At)
	case paint.Back:
		a.view = view{}
	case paint.Turn:
		v.page = s.At
	case paint.Open:
		desk.Show(application.Subjects[s.At])
	case paint.Move:
		desk.Move(s.At)
	case paint.Key:
		a.key(s.At)
	case paint.Look:
		desk.Look(s.At)
		a.view = view{}
	case paint.Keep:
		v.note = desk.Keep()
	case paint.Bookmark:
		desk.Return(s.At)
		a.view = view{}
	case paint.Remove:
		v.note = desk.Drop(s.At)
	case paint.AllNotes:
		a.view = view{kind: onNotes}
	case paint.OpenNotes:
		desk.OpenNotes(s.At)
		a.view = view{}
		return a.write(ctx)
	default:
		a.explore(s, at)
	}
	return false
}

// explore answers a tap on a page of a subject.
func (a *App) explore(s paint.Spot, at image.Point) {
	desk := a.d.Desk
	switch s.Act {
	case paint.Cell:
		a.cell(s.At)
	case paint.Show:
		a.view = view{kind: onShow}
	case paint.Shade:
		desk.Colour(elements.Property(s.At))
		a.view = view{}
	case paint.About:
		z := s.At
		if z == 0 {
			z = desk.Page().Elements.Element
		}
		desk.OpenElement(z)
	case paint.Everything:
		desk.Everything()
		a.view = view{}
	case paint.Compare:
		a.view = view{kind: onPick, want: wanted(s.At)}
	case paint.Pick:
		a.view = view{kind: onPick, want: itsNuclides}
	case paint.Beneath:
		desk.NuclidesOf(desk.Page().Elements.Element)
	case paint.Tower:
		if z, ok := a.painter().TowerAt(desk.TheTowers(), at); ok {
			desk.OpenTower(z)
		}
	case paint.OpenTower:
		desk.OpenTower(s.At)
	case paint.Slab:
		if z, n, ok := a.painter().SlabAt(desk.TheTower(), at); ok {
			desk.Ring(z, n)
			desk.OpenNuclide()
		}
	case paint.Chart:
		desk.Near(a.painter().ChartAt(at))
	case paint.Whole:
		desk.Whole()
	case paint.Ring:
		desk.Ring(paint.Ringed(s.At))
	case paint.Shift:
		desk.Shift(paint.Shifted(s.At))
	case paint.OpenNuclide:
		desk.OpenNuclide()
	case paint.Becomes:
		desk.Becomes()
	case paint.OnChart:
		desk.OnChart()
	case paint.Pass:
		desk.Pass(s.At)
	case paint.Along:
		desk.Along(float64(at.X-s.Box.Min.X) / float64(s.Box.Dx()))
	default:
		a.further(s, at)
	}
}

// cell answers a tap on an element in the table: it is chosen, unless the table
// was asking for one.
func (a *App) cell(z int) {
	switch {
	case a.view.kind != onPick:
		a.d.Desk.Choose(z)
		return
	case a.view.want == itsNuclides:
		a.d.Desk.Whose(z)
	default:
		a.d.Desk.Beside(int(a.view.want), z)
	}
	a.view = view{}
}

// lastLookedAt is the page of a family's list that has the material last looked
// at.
const lastLookedAt = -1

// navigate answers a control along the foot of a page.
func (a *App) navigate(ctx context.Context, control int) (gone bool) {
	a.view = view{}
	switch control {
	case layout.NavContents:
		a.d.Desk.Show(application.Front)
	case layout.NavFirst:
		a.d.Desk.First()
		a.view.page = lastLookedAt
	case layout.NavFind:
		a.view.kind = onFind
	case layout.NavNotes:
		return a.write(ctx)
	case layout.NavBookmarks:
		a.view.kind = onBookmarks
	}
	return false
}

// key answers a key of the search's keyboard.
func (a *App) key(at int) {
	k := a.painter().Geometry().Lists.Keys[at]
	types := k.Types
	if k.Does == keys.Space {
		types = " "
	}
	a.view.typed, a.view.page = application.Entered(a.view.typed, types, k.Does == keys.Delete), 0
}

// menu shows the corner menu and does what was chosen (FR-010): the figures'
// sources go back to it as About and the licence do.
func (a *App) menu(ctx context.Context) (gone bool) {
	for {
		c, _ := a.session().MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
		if c == layout.MenuFigures {
			if c, _ = a.session().Licence(ctx, a.d.Desk.Figures(), nil, nil); c == screens.Back {
				continue
			}
		} else if c == layout.MenuClose {
			a.d.Log.Printf("closed from the menu")
			return true
		}
		return c == screens.Gone
	}
}
