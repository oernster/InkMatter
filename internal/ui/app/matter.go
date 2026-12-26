package app

import (
	"context"
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/ui/paint"
)

func (a *App) phases(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Phases.View {
	case application.OneSubstance:
		return p.Substance(desk.Head(), desk.TheSubstance(), a.says())
	case application.OnePath:
		return p.Path(desk.Head(), desk.ThePath(), a.says())
	}
	return p.Substances(desk.Head(), desk.Substances())
}

func (a *App) materials(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Materials.View {
	case application.OneMaterial:
		return p.Material(desk.Head(), desk.TheMaterial(), a.says())
	case application.TwoMaterials:
		return p.Solids(desk.Head(), desk.MaterialsCompared())
	}
	return p.Shelves(desk.Head(), desk.Shelves())
}

// matter answers a tap on a page of the substances or of the materials.
func (a *App) matter(s paint.Spot, at image.Point) {
	desk, v := a.d.Desk, &a.view
	switch s.Act {
	case paint.OpenSubstance:
		desk.OpenSubstance(s.At)
	case paint.Diagram:
		desk.OpenSubstance(desk.Page().Phases.Of)
	case paint.Point:
		desk.Point(float64(at.X-s.Box.Min.X)/float64(s.Box.Dx()), float64(s.Box.Max.Y-at.Y)/float64(s.Box.Dy()))
	case paint.Graph:
		desk.Path(s.At > 0)
	case paint.Follow:
		desk.Follow(fluids.Figure(s.At))
	case paint.Set:
		a.view = view{kind: onTyping, entry: desk.Setting(application.Quantity(s.At))}
	case paint.Digit:
		k := a.painter().Geometry().Setting.Keys(desk.SettingOf(v.entry).Signed)[s.At]
		v.entry = v.entry.Type(k.Types, k.Does == keys.Delete)
	case paint.Degrees:
		v.entry = v.entry.Shown(s.At > 0)
	case paint.Work:
		v.entry.Worked = application.Quantity(s.At)
	case paint.Put:
		next, asks := desk.Put(v.entry)
		a.view = view{}
		if asks {
			a.view = view{kind: onTyping, entry: next}
		}
	case paint.OpenMaterial:
		if v.kind == onShelf {
			desk.BesideMaterial(int(v.want), s.At)
		} else {
			desk.OpenMaterial(s.At)
		}
		a.view = view{}
	case paint.AboutMaterial:
		desk.OpenMaterial(s.At)
	case paint.CompareMaterial:
		a.view = view{kind: onShelf, want: wanted(s.At)}
	}
}

// write opens the notebook of what is showing to be written in until the reader
// leaves it, else the list of everything written (FR-100, FR-101).
func (a *App) write(ctx context.Context) (gone bool) {
	n := a.d.Desk.Write()
	if n == nil {
		a.view = view{kind: onNotes}
		return false
	}
	gone = writing.Pad{
		Screen: a.d.Screen, Session: a.session(), Menu: a.menu,
		Drawer: func(l surface.Layout) writing.Drawer { return a.d.Painters.For(l).Pad() },
		Fault:  func(detail string) *image.RGBA { return a.painter().Message(InternalFault, detail).Frame },
	}.Run(ctx, n)
	a.d.Desk.Wrote()
	return gone
}
