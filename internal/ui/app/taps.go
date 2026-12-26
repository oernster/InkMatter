package app

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/paint"
)

// Tap answers a tap on a page of a subject.
func (a *pages) Tap(l surface.Layout, s atlas.Spot, at image.Point) {
	p, desk := a.painters.For(l), a.desk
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
		if z, ok := p.TowerAt(desk.TheTowers(), at); ok {
			desk.OpenTower(z)
		}
	case paint.OpenTower:
		desk.OpenTower(s.At)
	case paint.Slab:
		if z, n, ok := p.SlabAt(desk.TheTower(), at); ok {
			desk.Ring(z, n)
			desk.OpenNuclide()
		}
	case paint.Chart:
		desk.Near(p.ChartAt(at))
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
		a.further(p, s, at)
	}
}

// cell answers a tap on an element in the table: it is chosen, unless the table
// was asking for one.
func (a *pages) cell(z int) {
	switch {
	case a.view.kind != onPick:
		a.desk.Choose(z)
		return
	case a.view.want == itsNuclides:
		a.desk.Whose(z)
	default:
		a.desk.Beside(int(a.view.want), z)
	}
	a.view = view{}
}
