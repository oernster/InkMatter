package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Front draws the front page: a tile for each subject (FR-001). The one of the
// nuclides has their towers on it.
func (p *Painter) Front(towers application.TowersPage) Drawn {
	const edge = 4
	s, at := p.sheet(), p.g.Front
	mid := s.g.Width / 2
	s.picture(p.mark, at.Mark)
	s.StyledText(p.about.Title, mid, at.NameY, layout.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(application.Subtitle, mid, at.TagY, layout.LabelPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	for i, of := range application.Subjects {
		t := at.Tiles[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		if of == application.Elements {
			s.families(t.Art)
		} else {
			s.towers(small(t.Box), towers.Towers)
		}
		s.StyledText(of.String(), t.Box.Min.X+t.Box.Dx()/2, t.NameY, layout.TilePx, canvas.SansBold, theme.Black, canvas.Middle)
		s.Spot(t.Box, Open, i)
	}
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	wide := s.StyledWidth(find.label, layout.ReadPx, canvas.Sans)
	s.alone(bookmarks, layout.Margin)
	s.alone(find, mid-wide/2-layout.TilePx)
	return s.menu()
}

// alone draws one control along the foot.
func (s *sheet) alone(of control, x int) {
	const signX, signY, wordX, wordY = 28, 38, 70, 57
	y := s.g.NavY
	of.sign.draw(s.Within(1, image.Pt(x+signX, y+signY)))
	end := s.StyledText(of.label, x+wordX, y+wordY, layout.ReadPx, canvas.Sans, theme.Black, canvas.Start)
	s.Spot(image.Rect(x, y, end, s.g.MenuControl.Max.Y), Go, of.nav)
}

// families draws a small periodic table in its families' colours.
func (s *sheet) families(r image.Rectangle) {
	cells := layout.CellsIn(r)
	for z := 1; z <= elements.Count; z++ {
		s.box(cells.Cell(elements.Place(z)), theme.Set(elements.Families, int(elements.FamilyOf(z))))
	}
}

// small is how the towers stand on a tile.
func small(box image.Rectangle) layout.Isometric {
	const (
		slab, slope, pitch, line = 0.045, 0.5, 1.6, 2
		side, head, name         = 120, 190, 130 // of the tile, kept free
		deep                     = 33*slope + 2  // cells from the furthest corner to the nearest
		wide                     = 32.4          // cells from side to side
		off, over                = 1.8, 1.6      // the corner from the middle; the tallest over it
	)
	across := math.Cos(math.Pi / 6)
	cell := min(float64(box.Dx()-side)/(wide*across), float64(box.Dy()-head)/deep)
	return layout.Isometric{
		X: float64(box.Min.X+box.Dx()/2) - off*cell*across, Y: float64(box.Min.Y) + (float64(box.Dy()-name)-deep*cell)/2 + over*cell,
		Side: cell, Slab: slab * cell, Slope: slope, Pitch: pitch, Line: line,
	}
}
