package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of extreme phases asks for: the list of a substance's phases, else its drawing.
const (
	ListExtremes Act = ExtremesActs + iota
	DrawExtreme
)

// sketched are the dashes of an edge that nobody has published (FR-181).
var sketched = dashes{16, 12}

// Extremes draws one substance's phases, the page the subject opens on (FR-180 to FR-182). says is what
// came of asking for its article, empty for nothing.
func (p *Painter) Extremes(h application.Head, of application.ExtremePage, says string) Drawn {
	s, at := p.head(h), p.g.Extremes
	s.heading(at.Name, of.Name, of.Formula)
	s.extreme(at.Plot, of.Drawing, 1)
	s.edges(at.Plot, of.Drawing.Across, of.Drawing.Up)
	s.extremeNames(at.Plot, of.Drawing)
	if s.grouped(of.Groups, at.Columns, at.Foot, sheetStep, 0) > 1 {
		s.Cut = append(s.Cut, "the figures of "+of.Name)
	}
	s.para(of.Note, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, at.NoteLines, at.NotePx, at.NoteStep)
	buttons := s.stepping(of.Place, Move, of.Earlier, of.Later, -1, 1)
	s.press(buttons[0], ListExtremes, 0, "All the phases")
	s.read(buttons[1], says)
	return s.foot(h)
}

// extreme draws the phases over r, its dots and lines so much of their size.
func (s *sheet) extreme(r image.Rectangle, of application.ExtremeDrawing, size float64) {
	const solid, dashed, radius, edge = 6, 5, 12, 3
	for _, f := range of.Fields {
		s.Polygon(drawn(r, f.Ring), theme.Extreme(f.Key))
	}
	for _, l := range of.Lines {
		if line := drawn(r, l.Points); l.Sketch {
			s.dashed(line, dashed*size, dashes{sketched.on * size, sketched.off * size}, theme.Black)
		} else {
			screens.Strokes(s.Canvas, theme.Black, solid*size, line)
		}
	}
	s.outline(r, screens.ButtonEdge, theme.Black)
	for _, d := range of.Dots {
		at := placed(r, d.At[0], d.At[1])
		switch {
		case d.Name != "":
			s.dot(at, radius*size+edge, edge, theme.Marker, theme.Black)
		case d.Open:
			s.dot(at, radius*size, edge, theme.White, theme.Black)
		default:
			s.dot(at, radius*size, edge, theme.Black, theme.White)
		}
	}
}

// extremeNames names the phases where they stand and the dots that have a name.
func (s *sheet) extremeNames(r image.Rectangle, of application.ExtremeDrawing) {
	const (
		big, small, px = 50, layout.AxisPx, layout.AppNamePx
		aside, over    = 26, 14
	)
	for _, f := range of.Fields {
		size, at := small, placed(r, f.At[0], f.At[1])
		if f.Big {
			size = big
		}
		s.StyledText(f.Name, int(at[0]), int(at[1])+screens.LabelDrop(size), size, canvas.SansBold, shared.On(theme.Extreme(f.On)), canvas.Middle)
	}
	for _, d := range of.Dots {
		if d.Name != "" {
			at := placed(r, d.At[0], d.At[1])
			s.StyledText(d.Name, int(at[0])+aside, int(at[1])-over, px, canvas.SansBold, theme.Black, start)
		}
	}
}

// extremesTile draws the phases of ice small.
func (s *sheet) extremesTile(r image.Rectangle, of application.ExtremesTile) {
	const tall, size = 1 / 1.6, 0.7
	s.extreme(shaped(r, tall), of.Drawing, size)
}
