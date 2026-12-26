package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Pad draws the notebooks (FR-100).
func (p *Painter) Pad() writing.Drawer { return p.pad }

// Notes draws a page of everything written, the start of each in the writer's own
// hand (FR-101).
func (p *Painter) Notes(of []application.Written, page int) Drawn {
	const inside, nameDown, sortDown, pagesDown, apart = 34, 92, 160, 216, 24
	s, at := p.headed(application.NotesTitle), p.g.Notes
	s.StyledText(application.LatestFirst, s.g.Width-layout.KindRight, layout.KindY, layout.SmallPx, canvas.Sans, theme.Black, canvas.End)
	if len(of) == 0 {
		const lines = 3
		r := at.Rows[0]
		s.passage(application.NoNotes, image.Pt(r.Min.X, r.Min.Y+nameDown), r.Dx(), lines)
	}
	pages := screens.Pages(len(of), len(at.Rows))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of), len(at.Rows), page)
	for i, n := range of[from:to] {
		r := at.Rows[i]
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		split := r.Min.X + at.Words
		s.Fill(image.Rect(split, r.Min.Y, split+screens.ButtonEdge, r.Max.Y), theme.Black)
		x, room := r.Min.X+inside, at.Words-inside-apart
		s.shrunk(n.Name, image.Pt(x, r.Min.Y+nameDown), room, canvas.SansBold, canvas.Start, layout.CountPx, layout.KeyPx)
		s.label(n.Sort, image.Pt(x, r.Min.Y+sortDown), room, layout.LongPx, canvas.Sans, canvas.Start)
		s.label(n.Pages, image.Pt(x, r.Min.Y+pagesDown), room, layout.LongPx, canvas.Sans, canvas.Start)
		s.hand(image.Rect(split+apart, r.Min.Y+apart/2, r.Max.X-apart, r.Max.Y-apart/2), n.Strokes)
		s.Spot(r, OpenNotes, from+i)
	}
	s.Arrow(at.Earlier, -1, page > 0, Turn, page-1)
	s.Arrow(at.Later, 1, page < pages-1, Turn, page+1)
	s.StyledText(fmt.Sprintf("Page %d of %d", page+1, pages), s.g.Width/2, at.PlaceY, layout.FigurePx, canvas.Sans, theme.Black, canvas.Middle)
	return s.along(contents, find, bookmarks)
}

// hand draws the start of what is written inside r on the lines of its paper: as
// large as on its own page, else as small as fits down to a half.
func (s *sheet) hand(r image.Rectangle, of []ink.Stroke) {
	const smallest = 0.5
	box := ink.Covered(of)
	scale := s.p.pad.Geometry().Scale
	fits := min(float64(r.Dx())/(box.X1-box.X0), float64(r.Dy())/(box.Y1-box.Y0))
	scale *= max(smallest, min(1, fits/scale))
	to := func(p ink.Point) ink.Point {
		return ink.Point{X: float64(r.Min.X) + (p.X-box.X0)*scale, Y: float64(r.Min.Y) + (p.Y-box.Y0)*scale, W: p.W * scale}
	}
	part := s.Img.SubImage(r).(*image.RGBA)
	for _, y := range writing.Lines(box.Y0, box.Y0+float64(r.Dy())/scale) {
		row := int(to(ink.Point{Y: y}).Y)
		s.Fill(image.Rect(r.Min.X, row, r.Max.X, row+1), theme.Line)
	}
	for _, st := range of {
		writing.Ink(part, st, to)
	}
}
