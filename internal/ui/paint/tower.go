package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// SlabAt is the nuclide whose slab of a tower is at a pixel; false for none.
func (p *Painter) SlabAt(of application.OneTowerPage, at image.Point) (z, n int, ok bool) {
	slab, ok := p.g.Tower(len(of.Slabs)).SlabAt(at)
	if !ok {
		return 0, 0, false
	}
	return of.Slabs[slab].Z, of.Slabs[slab].N, true
}

// OneTower draws an element's tower with each nuclide named beside its slab
// (FR-050).
func (p *Painter) OneTower(h worded.Head, of application.OneTowerPage) atlas.Drawn {
	s, at := p.head(h), p.g.Tower(len(of.Slabs))
	for _, one := range at.Pieces {
		s.piece(one, of.Slabs, at.Px)
		s.Spot(one.Area(), Slab, 0)
	}
	top := at.Pieces[len(at.Pieces)-1].Crown()
	s.StyledText(of.Symbol, int(top[0]), int(top[1])+screens.LabelDrop(atlas.ReadPx), atlas.ReadPx, canvas.SansBold, theme.Black, canvas.Middle)
	if at.ByIt {
		s.byTower(at, of)
	} else {
		s.aroundTower(at, of)
	}
	const inside = 10
	w := at.Words
	s.Arrow(w.Earlier, -1, of.Earlier, atlas.Move, -1)
	s.Arrow(w.Later, 1, of.Later, atlas.Move, 1)
	middle := image.Pt((w.Earlier.Max.X+w.Later.Min.X)/2, w.Earlier.Min.Y+w.Earlier.Dy()/2+screens.LabelDrop(atlas.LabelPx))
	s.Label(of.Place, middle, w.Later.Min.X-w.Earlier.Max.X-inside, atlas.LabelPx, canvas.Sans, canvas.Middle)
	s.Press(w.Chart, OnChart, 0, "On the chart")
	s.Press(w.Element, About, of.Z, "All about "+of.Lower, "All about it")
	return s.Finish(h)
}

// byTower draws an element's name over its key beside its tower.
func (s *sheet) byTower(at layout.OneTower, of application.OneTowerPage) {
	const saidDown, keyDown, keyStep, noteDown, noteLines, noteUp, noteWide = 64, 132, 52, 30, 4, 20, 590
	c := at.Words.Name
	s.Shrunk(of.Name, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, atlas.NamePx, atlas.CountPx)
	s.Label(of.Said, image.Pt(c.X, c.TitleY+saidDown), c.Room, atlas.LabelPx, canvas.Sans, canvas.Start)
	key := atlas.Column{X: c.X, Room: c.Room, TitleY: c.TitleY + keyDown}
	for band := range nuclides.BandCount {
		if of.Counts[band] > 0 {
			s.life(key, band, of.Counts[band])
			key.TitleY += keyStep
		}
	}
	note := application.TowerNote
	if len(at.Pieces) > 1 {
		note = application.PiecesNote
	}
	if y := s.Note(note, image.Pt(c.X, key.TitleY+noteDown), min(c.Room, noteWide), noteLines, atlas.SmallPx); y-noteUp > at.Words.Chart.Min.Y {
		s.Cut = append(s.Cut, "the note beside "+of.Name)
	}
}

// aroundTower draws an element's name over its tower.
func (s *sheet) aroundTower(at layout.OneTower, of application.OneTowerPage) {
	const apart = 40
	c := at.Words.Name
	end := s.Label(of.Name, image.Pt(c.X, c.TitleY), c.Room, atlas.NamePx, canvas.SansBold, canvas.Start) + apart
	end = s.Label(of.Said, image.Pt(end, c.TitleY), c.X+c.Room-end, atlas.LabelPx, canvas.Sans, canvas.Start) + apart
	room, said := c.X+c.Room-end, application.PiecesNote
	if s.WidthOf(said, atlas.KeyPx, canvas.Sans) > room {
		said = application.PiecesShort
	}
	s.Shrunk(said, image.Pt(c.X+c.Room, c.TitleY), room, canvas.Sans, canvas.End, atlas.KeyPx, atlas.LeastPx)
}

// piece draws a part of a tower with its words.
func (s *sheet) piece(p layout.Piece, of []application.Small, px int) {
	const thin, thick, apart = 2.5, 4, 24 // the slabs' lines, the outline and the least between a name and a half-life
	line := func(shape []layout.Point, black bool, wide float64) {
		col := theme.Black
		if !black {
			col = theme.White
		}
		screens.Strokes(s.Canvas, col, wide, append(shape, shape[0]))
	}
	for i := range p.Many {
		one := of[p.From+i]
		for _, face := range [][]layout.Point{p.Left(i, i+1), p.Right(i, i+1)} {
			s.Polygon(face, theme.Life(one.Band))
			line(face, one.Band != nuclides.StableBand, thin) // a black line would not part two black slabs
		}
		from, to := p.Words(i)
		y := int(from[1]) + screens.LabelDrop(px)
		s.Say(one.Name, image.Pt(int(from[0]), y), px, canvas.SansBold, theme.Black, canvas.Start)
		s.Say(one.Life, image.Pt(int(to[0]), y), px, canvas.Sans, theme.Black, canvas.End)
		if s.WidthOf(one.Name, px, canvas.SansBold)+apart+s.WidthOf(one.Life, px, canvas.Sans) > int(p.Reach) || p.Slab < layout.LeastSlab {
			s.Cut = append(s.Cut, one.Name+" "+one.Life)
		}
	}
	s.Polygon(p.Top(), theme.White)
	for _, face := range [][]layout.Point{p.Left(0, p.Many), p.Right(0, p.Many), p.Top()} {
		line(face, true, thick)
	}
}
