package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Front draws the front page: a tile for each subject with a drawing of its own
// (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, dot, phasesTall, aside = 4, 9, 1 / 1.55, 30
	s, at := p.sheet(), p.g.Front
	mid := s.g.Width / 2
	s.Middled(p.mark, at.Mark)
	s.StyledText(p.Name(), mid, at.NameY, atlas.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(application.Subtitle, mid, at.TagY, atlas.LabelPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	for i, subject := range application.Subjects {
		t := at.Tiles[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Elements:
			const tall = 0.72 // of its width
			s.families(shaped(t.Art, tall))
		case application.Nuclides:
			s.towers(small(t.Art), of.Towers.Towers)
		case application.Phases:
			r := shaped(t.Art, phasesTall)
			s.diagram(r, of.Diagram, dot)
			s.regions(r, of.Diagram.Letters)
		case application.Materials:
			s.solid(t.Art, of.Solid, tileView(of.Solid))
		case application.Superconductors:
			s.superconductorsTile(t.Art, of.Superconductors)
		case application.Spectra:
			s.spectraTile(t.Art, of.Spectra)
		case application.Crystals:
			s.crystalsTile(t.Art, of.Crystals)
		case application.Electromagnetism:
			s.electromagnetismTile(t.Art, of.Electromagnetism)
		case application.Extremes:
			s.extremesTile(t.Art, of.Extremes)
		case application.Molecules:
			s.moleculesTile(t.Art, of.Molecules)
		}
		s.Shrunk(subject.String(), image.Pt(t.Box.Min.X+t.Box.Dx()/2, t.NameY), t.Box.Dx()-aside, canvas.SansBold, canvas.Middle, atlas.TilePx, atlas.LabelPx)
		s.Spot(t.Box, atlas.Open, i)
	}
	return s.Along(atlas.Bookmarks, atlas.Find)
}

// shaped is as much of the middle of r as has a height of tall for each unit of
// its width.
func shaped(r image.Rectangle, tall float64) image.Rectangle {
	w := min(r.Dx(), int(float64(r.Dy())/tall))
	h := int(float64(w) * tall)
	x, y := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// families draws a small periodic table in its families' colours.
func (s *sheet) families(r image.Rectangle) {
	cells := layout.CellsIn(r)
	for z := 1; z <= elements.Count; z++ {
		s.Box(cells.Cell(elements.Place(z)), theme.Set(elements.Families, int(elements.FamilyOf(z))))
	}
}

// small is how the towers stand inside r.
func small(r image.Rectangle) layout.Isometric {
	const (
		slab, slope, pitch, line = 0.045, 0.5, 1.6, 2
		deep                     = 33*slope + 2 // cells from the furthest corner to the nearest
		wide                     = 32.4         // cells from side to side
		off, over                = 1.8, 1.6     // the corner from the middle; the tallest over it
	)
	across := math.Cos(math.Pi / 6)
	cell := min(float64(r.Dx())/(wide*across), float64(r.Dy())/deep)
	return layout.Isometric{
		X: float64(r.Min.X+r.Dx()/2) - off*cell*across, Y: float64(r.Min.Y) + (float64(r.Dy())-deep*cell)/2 + over*cell,
		Side: cell, Slab: slab * cell, Slope: slope, Pitch: pitch, Line: line,
	}
}
