package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

// turning draws the arrows of a list of the substances, the button to the other
// way of showing them and the one that sorts them.
func (s *sheet) turning(page, pages int, other string, to int, byName bool) {
	at := s.Pager(page, pages)
	s.Press(at[0], ListAs, to, other)
	sorts := "By name"
	if byName {
		sorts = "As first shown"
	}
	s.Press(at[1], Sort, 0, sorts)
}

// Substances draws a page of the substances by where each can be a liquid
// (FR-208).
func (p *Painter) Substances(h worded.Head, of application.SubstancesPage, page int) atlas.Drawn {
	const (
		baseline, barTop, barTall = .68, .22, .56
		over, markUp, roomUp      = 6, 18, 54
		thin, thick, edge, least  = 2, 4, 3, 8
		apart                     = 10
	)
	s, at := p.head(h), p.g.Substances
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, start, atlas.ReadPx, atlas.LongPx)
	page, pages := leaf(page, at.Rows, len(of.Of), of.Chosen)
	here := of.Of[page*at.Rows : min(len(of.Of), (page+1)*at.Rows)]
	step := float64(at.Bars.Dy()) / float64(at.Rows)
	foot := at.Bars.Min.Y + int(step*float64(len(here)))
	along := func(part float64) int { return at.Bars.Min.X + int(part*float64(at.Bars.Dx())) }
	for _, m := range of.Across.Marks {
		x := along(m.At)
		s.Fill(image.Rect(x, at.Bars.Min.Y-over, x+thin, foot), theme.Line)
		s.StyledText(m.Words, x, at.Bars.Min.Y-markUp, atlas.AppNamePx, sans, theme.Black, canvas.Middle)
	}
	x := along(of.Room.At)
	s.Fill(image.Rect(x, at.Bars.Min.Y-over, x+thick, foot), theme.Marker)
	s.StyledText(of.Room.Words, x, at.Bars.Min.Y-roomUp, atlas.AppNamePx, canvas.SansBold, theme.Black, canvas.Middle)
	for i, l := range here {
		top := float64(at.Bars.Min.Y) + step*float64(i)
		base, end := int(top+step*baseline), int(top+step)
		s.Shrunk(l.Name, image.Pt(at.Title.X, base), at.Formulas-at.Title.X-apart, canvas.SansBold, start, atlas.KeyPx, atlas.LeastPx)
		s.Shrunk(l.Formula, image.Pt(at.Formulas, base), at.Bars.Min.X-at.Formulas-apart, sans, start, atlas.KeyPx, atlas.LeastPx-6)
		from, to := along(l.Span[0]), along(l.Span[1])
		s.Panel(image.Rect(from, int(top+step*barTop), max(to, from+least), int(top+step*(barTop+barTall))), 0, edge, theme.Bar, theme.Black)
		right := at.Title.X + at.Title.Room
		s.Shrunk(l.Words, image.Pt(right, base), right-at.Bars.Max.X-apart, sans, canvas.End, atlas.AxisPx, atlas.LeastPx-6)
		s.Fill(image.Rect(at.Title.X, end, right, end+thin), theme.Line)
		s.Spot(image.Rect(at.Title.X, int(top), right, end), OpenSubstance, l.At)
	}
	s.turning(page, pages, "As diagrams", 1, of.ByName)
	return s.Finish(h)
}
