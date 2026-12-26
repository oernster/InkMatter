package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// standing is where the towers stand with how tall each is.
func standing(i layout.Isometric, of []application.Tower) ([]layout.Standing, func(int) float64) {
	z := make([]int, len(of))
	for n, t := range of {
		z[n] = t.Z
	}
	return i.Stand(z), func(place int) float64 {
		slabs := 0
		for _, r := range of[place].Runs {
			slabs += r.Many
		}
		return float64(slabs) * i.Slab
	}
}

// TowerAt is the element whose tower is at a pixel; false for none.
func (p *Painter) TowerAt(of application.TowersPage, at image.Point) (z int, ok bool) {
	all, high := standing(p.g.Towers.Stand, of.Towers)
	place, ok := layout.Tapped(all, high, at)
	if !ok {
		return 0, false
	}
	return of.Towers[place].Z, true
}

// Towers draws the periodic table with a tower of slabs on each element, one for
// each of its nuclides (FR-039).
func (p *Painter) Towers(h worded.Head, of application.TowersPage) atlas.Drawn {
	s, at := p.head(h), p.g.Towers
	const under = 58
	s.StyledText(worded.Count(of.Total)+" nuclides", at.Count.X, at.Count.TitleY, atlas.CountPx, canvas.SansBold, theme.Black, canvas.Start)
	s.StyledText(byLife, at.Count.X, at.Count.TitleY+under, atlas.LabelPx, canvas.Sans, theme.Black, canvas.Start)
	s.towers(at.Stand, of.Towers)
	const first = 5 // of the key are in its first part
	s.lives(at.Keys[0], 0, first, at.Steps[0], of.Counts)
	s.lives(at.Keys[1], first, nuclides.BandCount, at.Steps[1], of.Counts)
	s.Passage(application.TowersNote, at.Note, at.NoteRoom, at.Lines)
	s.Press(at.Whole, Whole, 0, "Whole chart")
	s.Press(at.Pick, Pick, 0, "Go to an element")
	s.Spot(layout.Area(standing(at.Stand, of.Towers)), Tower, 0) // last: the buttons come first
	return s.Finish(h)
}

const byLife = "coloured by half-life"

// lives draws a part of the key of half-lives with how many have each.
func (s *sheet) lives(c atlas.Column, from, to, step int, counts [nuclides.BandCount]int) {
	for band := from; band < to; band++ {
		s.life(c, band, counts[band])
		c.TitleY += step
	}
}

// life draws one line of that key.
func (s *sheet) life(c atlas.Column, band, many int) {
	const apart = 16
	count := worded.Count(many)
	x, y := s.Swatch(c.X, c.TitleY, theme.Life(band), ""), c.TitleY
	room := c.X + c.Room - x - apart - s.WidthOf(count, atlas.KeyPx, canvas.SansBold)
	s.Label(application.BandWords[band].Long, image.Pt(x, y), room, atlas.KeyPx, canvas.Sans, canvas.Start)
	s.StyledText(count, c.X+c.Room, y, atlas.KeyPx, canvas.SansBold, theme.Black, canvas.End)
}

// towers draws the towers, the furthest back first, then the symbols on them. The
// towers are drawn on every core at once: one after another they took over two
// seconds on the tablet.
func (s *sheet) towers(i layout.Isometric, of []application.Tower) {
	all, high := standing(i, of)
	edge := int(math.Ceil(i.Line))
	s.Shared(layout.Area(all, high).Inset(-edge), func(c canvas.Canvas) {
		for _, t := range all {
			tower(c, i, t, of[t.Place])
		}
	})
	if i.Symbol == 0 {
		return
	}
	for n, t := range all {
		symbol := of[t.Place].Symbol
		at, clear := s.crown(all[n+1:], t, high, symbol, i.Symbol)
		if !clear {
			s.Cut = append(s.Cut, "the tower that hides "+symbol)
		}
		s.StyledText(symbol, at.X, at.Y, i.Symbol, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// tower draws one tower: its slabs from the bottom up, its top, then its edges.
func tower(c canvas.Canvas, i layout.Isometric, t layout.Standing, of application.Tower) {
	edged := func(shape []layout.Point) { screens.Strokes(c, theme.Black, i.Line, append(shape, shape[0])) }
	low := 0.0
	for _, r := range of.Runs {
		to := low + float64(r.Many)*i.Slab
		c.Polygon(t.Left(low, to), theme.Life(r.Band))
		c.Polygon(t.Right(low, to), theme.Life(r.Band))
		low = to
	}
	c.Polygon(t.Top(low), theme.White)
	edged(t.Left(0, low))
	edged(t.Right(0, low))
	edged(t.Top(low))
}

// crown is where a symbol goes on its tower: its middle, else to the side that no
// tower in front covers.
func (s *sheet) crown(front []layout.Standing, t layout.Standing, high func(int) float64, symbol string, px int) (image.Point, bool) {
	const moves = 6
	half, tall := float64(s.StyledWidth(symbol, px, canvas.SansBold))/2, float64(screens.LabelDrop(px))
	covered := func(c layout.Point) bool {
		for _, f := range front {
			for _, dx := range []float64{-half, 0, half} {
				for _, dy := range []float64{-tall, 0, tall} {
					if f.Holds(layout.Point{c[0] + dx, c[1] + dy}, high(f.Place)) {
						return true
					}
				}
			}
		}
		return false
	}
	var c layout.Point
	for move := range moves {
		c = t.Crown(high(t.Place), move)
		if !covered(c) {
			return image.Pt(int(c[0]), int(c[1]+tall)), true
		}
	}
	return image.Pt(int(c[0]), int(c[1]+tall)), false
}
