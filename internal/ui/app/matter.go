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
	case application.AllDiagrams:
		return p.Diagrams(desk.Head(), desk.Diagrams(), desk.Page().Phases.ByName, a.view.page)
	case application.AllOfSubstance:
		return p.Sheet(desk.Head(), desk.TheSubstanceSheet(), a.view.page, a.says())
	}
	return p.Substances(desk.Head(), desk.TheSubstances(), a.view.page)
}

func (a *App) materials(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Materials.View {
	case application.OneMaterial:
		return p.Material(desk.Head(), desk.TheMaterial(), a.says())
	case application.TwoMaterials:
		return p.Solids(desk.Head(), desk.MaterialsCompared())
	case application.OneFamily:
		return p.Family(desk.Head(), desk.TheFamily(), a.view.page)
	case application.RankedMaterials:
		return p.Ranked(desk.Head(), desk.TheRanking(), a.view.page)
	case application.AllOfMaterial:
		return p.Sheet(desk.Head(), desk.TheMaterialSheet(), a.view.page, a.says())
	}
	return p.Families(desk.Head(), desk.TheFamilies())
}

// matter answers a tap on a page of the substances or of the materials.
func (a *App) matter(s paint.Spot, at image.Point) {
	desk, v := a.d.Desk, &a.view
	switch s.Act {
	case paint.OpenSubstance:
		desk.OpenSubstance(s.At)
		a.view = view{}
	case paint.Diagram:
		desk.OpenSubstance(desk.Page().Phases.Of)
		a.view = view{}
	case paint.ListAs:
		desk.List(s.At > 0)
		a.view = view{}
	case paint.Sort:
		desk.Sort()
		a.view = view{}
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
	case paint.OpenFamily:
		if v.kind == onShelf {
			v.kind, v.family = onFamily, s.At
			return
		}
		desk.OpenFamily(s.At)
		a.view = view{}
	case paint.ToFamilies:
		desk.First()
		a.view = view{}
	case paint.Rank:
		desk.Rank(s.At > 0)
		a.view = view{}
	case paint.RankBy:
		desk.RankBy(s.At)
		a.view = view{}
	case paint.OpenMaterial:
		if v.kind == onFamily {
			desk.BesideMaterial(int(v.want), s.At)
		} else {
			desk.OpenMaterial(s.At)
		}
		a.view = view{}
	case paint.AboutMaterial:
		desk.OpenMaterial(s.At)
		a.view = view{}
	case paint.CompareMaterial:
		a.view = view{kind: onShelf, want: wanted(s.At)}
	}
}

// write opens the notebook of what is showing to be written in until the reader
// leaves it (FR-100).
func (a *App) write(ctx context.Context) (gone bool) {
	n := a.d.Desk.Write()
	gone = writing.Pad{
		Screen: a.d.Screen, Session: a.session(), Menu: a.menu,
		Drawer: func(l surface.Layout) writing.Drawer { return a.d.Painters.For(l).Pad() },
		Fault:  func(detail string) *image.RGBA { return a.painter().Message(InternalFault, detail).Frame },
	}.Run(ctx, n)
	a.d.Desk.Wrote()
	return gone
}
