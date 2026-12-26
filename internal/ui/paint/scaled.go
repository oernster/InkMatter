package paint

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// scaled draws a page of a list of bars on a scale with its title, the page with the
// row last looked at where page is less than nought. A tap on a row asks for act and
// one on the arrows for turn. It answers where two buttons go beside them.
func (s *sheet) scaled(of application.ScaledPage, at layout.Scaled, colours []color.RGBA, page int, act, turn atlas.Act) []image.Rectangle {
	page, pages := leaf(page, at.Rows, len(of.Rows), max(0, of.Last))
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, start, atlas.ReadPx, atlas.LongPx)
	rows := of.Rows[page*at.Rows : min(len(of.Rows), (page+1)*at.Rows)]
	const over = 12 // from the words of the scale to it
	foot := at.Row(len(rows) - 1).Max.Y
	x := func(part float64) int { return at.From + int(part*float64(at.To-at.From)) }
	said := 0 // where the last words end: those that would touch it are passed over
	for _, t := range of.Ticks {
		s.Fill(image.Rect(x(t.At), at.Top, x(t.At)+2, foot), theme.Line)
		if half := s.WidthOf(t.Label, atlas.LeastPx, sans) / 2; x(t.At)-half > said {
			s.Say(t.Label, image.Pt(x(t.At), at.Top-over), atlas.LeastPx, sans, theme.Black, canvas.Middle)
			said = x(t.At) + half + over
		}
	}
	for i, r := range rows {
		s.scaledRow(at, i, r, colours[r.Of], [2]int{x(r.Low), x(r.High)}, act)
	}
	for _, m := range of.Marks {
		s.Dashed(stroke{{float64(x(m.At)), float64(at.Top)}, {float64(x(m.At)), float64(foot)}}, markWidth, faint, theme.Black)
		s.Haloed(m.Label, image.Pt(x(m.At), at.Top-over), atlas.LeastPx, canvas.SansBold, canvas.Middle)
	}
	for i, r := range rows {
		if letter := of.Keys[r.Of].Letter; letter != "" && !r.Withdrawn {
			s.lettered(at, i, [2]int{x(r.Low), x(r.High)}, letter, colours[r.Of])
		}
	}
	return s.Stepping(fmt.Sprintf("Page %d of %d", page+1, pages), turn, page > 0, page < pages-1, page-1, page+1)
}

const markWidth = 4

// The parts of a row: how far down its lines and its bar are, in parts of it.
const (
	oneLine              = .68
	upperLine, lowerLine = .43, .86
	barTop, barTall      = .2, .56
	barEdge              = 3
	fromBar              = 14
	narrowest            = 4 // a bar of next to nothing still shows
)

// scaledRow draws row i with a bar from the start of the scale to ends[0], dashed on
// to ends[1].
func (s *sheet) scaledRow(at layout.Scaled, i int, r application.ScaledRow, col color.RGBA, ends [2]int, act atlas.Act) {
	box := at.Row(i)
	down := func(part float64) int { return box.Min.Y + int(part*float64(box.Dy())) }
	upper, lower, formulaX := down(oneLine), down(oneLine), at.FormulaX
	if at.Under {
		upper, lower, formulaX = down(upperLine), down(lowerLine), at.Name.X
	}
	s.Shrunk(r.Name, image.Pt(at.Name.X, upper), at.Name.Room, canvas.SansBold, start, atlas.KeyPx, atlas.LeastPx)
	asideX := at.Name.X + at.Name.Room
	if formulaX > 0 {
		asideX = s.Shrunk(r.Formula, image.Pt(formulaX, lower), at.From-fromBar-formulaX, sans, start, atlas.AxisPx, atlas.LeastPx)
	}
	s.Label(r.Aside, image.Pt(at.From-fromBar, lower), at.From-fromBar-asideX, atlas.LeastPx, sans, canvas.End)

	bar, end := barOf(box, at.From, ends)
	switch {
	case r.Withdrawn:
		s.Dashed(around(image.Rect(bar.Min.X, bar.Min.Y, end, bar.Max.Y)), markWidth, unset, theme.Black)
	default:
		if ends[1] > bar.Max.X {
			s.Dashed(around(image.Rect(bar.Max.X, bar.Min.Y, end, bar.Max.Y)), barEdge, faint, theme.Black)
		}
		s.Panel(bar, 0, barEdge, col, theme.Black)
	}

	room := at.End - end - fromBar
	s.Shrunk(r.Value, image.Pt(at.End, upper), room, canvas.SansBold, canvas.End, atlas.AxisPx, atlas.LeastPx)
	if r.Standing != "" {
		const standsIn, apart = 150, 18 // from the end of the values; from a longer one
		x, words, style := at.End, r.Standing, canvas.Sans
		if !at.Under {
			x -= max(standsIn, s.WidthOf(r.Value, atlas.AxisPx, canvas.SansBold)+apart)
		}
		if r.Withdrawn {
			words, style = strings.ToUpper(words), canvas.SansBold
		}
		s.Label(words, image.Pt(x, lower), x-end-fromBar, atlas.LeastPx, style, canvas.End)
	}
	s.Fill(image.Rect(box.Min.X, box.Max.Y-2, box.Max.X, box.Max.Y), theme.Line)
	if r.At != application.NoRow {
		s.Spot(box, act, r.At)
	}
}

// barOf is the solid part of the bar in a row that starts at from, with where the
// dashed part ends.
func barOf(row image.Rectangle, from int, ends [2]int) (image.Rectangle, int) {
	down := func(part float64) int { return row.Min.Y + int(part*float64(row.Dy())) }
	bar := image.Rect(from, down(barTop), max(from+narrowest, ends[0]), down(barTop+barTall))
	return bar, max(bar.Max.X, ends[1])
}

// lettered writes what a row's colour says at the start of its bar, else after a bar
// too short for it.
func (s *sheet) lettered(at layout.Scaled, i int, ends [2]int, letter string, col color.RGBA) {
	const px, inside, after = atlas.LeastPx, 9, 5
	bar, end := barOf(at.Row(i), at.From, ends)
	y := bar.Min.Y + bar.Dy()/2 + screens.LabelDrop(px)
	if s.WidthOf(letter, px, canvas.SansBold)+inside+inside > bar.Dx() {
		s.Haloed(letter, image.Pt(end+after, y), px, canvas.SansBold, start)
		return
	}
	s.Say(letter, image.Pt(bar.Min.X+inside, y), px, canvas.SansBold, shared.On(col), start)
}

// keyed draws what the colours of a page mean along a line; it answers where that
// ends.
func (s *sheet) keyed(of []application.ScaleKey, colours []color.RGBA, at atlas.Column) int {
	const apart = 26
	x := at.X
	for i, k := range of {
		x = s.Swatch(x, at.TitleY, colours[i], k.Letter)
		x = s.Label(k.Name, image.Pt(x, at.TitleY), at.X+at.Room-x, atlas.AppNamePx, sans, start) + apart
	}
	return x
}

// ticked marks the scales of a graph along its left and its foot.
func (s *sheet) ticked(r image.Rectangle, across, up []application.Tick) {
	const long, under, beside = 10, 42, 16
	for _, t := range across {
		p := placed(r, t.At, 0)
		s.Fill(screens.Rect(int(p[0])-1, r.Max.Y, 3, long), theme.Black)
		s.Say(t.Label, image.Pt(int(p[0]), r.Max.Y+under), atlas.LeastPx, sans, theme.Black, canvas.Middle)
	}
	for _, t := range up {
		p := placed(r, 0, t.At)
		s.Fill(screens.Rect(r.Min.X-long, int(p[1])-1, long, 3), theme.Black)
		s.Say(t.Label, image.Pt(r.Min.X-beside, int(p[1])+screens.LabelDrop(atlas.LeastPx)), atlas.LeastPx, sans, theme.Black, canvas.End)
	}
}
