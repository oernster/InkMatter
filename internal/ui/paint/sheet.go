package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// everyFigure is the button to every figure of a thing.
const everyFigure = "Every figure"

// firstPage is what goes back from every figure of a thing to its first page.
var firstPage = map[application.Subject]Act{
	application.Elements: About, application.Phases: Diagram, application.Materials: AboutMaterial, application.Extremes: DrawExtreme,
	application.Superconductors: OpenSuperconductor, application.Crystals: OpenForm, application.Molecules: OpenMolecule,
}

// Sheet draws a page of every figure of a thing (FR-200, FR-202, FR-209). says is
// what came of asking for its article, empty for nothing.
func (p *Painter) Sheet(h application.Head, of application.SheetPage, page int, says string) Drawn {
	const between = 40
	s, at := p.head(h), p.g.Sheet
	symbol := s.width(of.Symbol, layout.TilePx, canvas.Sans)
	s.shrunk(of.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room-symbol-between, canvas.SansBold, canvas.Start, layout.TitlePx, layout.LongPx)
	s.line(of.Symbol, image.Pt(at.Name.X+at.Name.Room, at.Name.TitleY), layout.TilePx, canvas.Sans, theme.Black, canvas.End)
	s.label(of.Under, image.Pt(at.Name.X, at.UnderY), at.Name.Room, layout.KeyPx, canvas.Sans, canvas.Start)
	pages := s.grouped(of.Groups, at.Columns, at.Foot, sheetStep, page)
	buttons := s.pager(page, pages)
	s.press(buttons[0], firstPage[h.Subject], of.At, of.Back)
	s.read(buttons[1], says)
	return s.foot(h)
}

// pager draws the arrows between a list's pages with the place between them; it
// answers where two buttons go beside them.
func (s *sheet) pager(page, pages int) []image.Rectangle {
	page = min(page, pages-1)
	return s.stepping(fmt.Sprintf("Page %d of %d", page+1, pages), Turn, page > 0, page < pages-1, page-1, page+1)
}

// stepping draws the arrows to what stands before and after with words between
// them; before and after are what each asks for. It answers as pager does.
func (s *sheet) stepping(words string, act Act, earlier, later bool, before, after int) []image.Rectangle {
	at := s.g.Pager
	s.Arrow(at.Earlier, -1, earlier, act, before)
	s.Arrow(at.Later, 1, later, act, after)
	s.shrunk(words, image.Pt(at.Place.X, at.Place.TitleY), at.Place.Room, canvas.Sans, canvas.Middle, layout.LongPx, layout.LeastPx)
	return at.Buttons(2)
}

// put is a row or a heading where it goes: its page, its column and its top.
type put struct {
	page, column, y int
	title           string
	row             application.Row
	// notes and values go on lines of their own where they do not fit beside the
	// name.
	notes, values []string
}

const (
	sheetStep = 61
	sheetHead = 74
	noteStep  = 44 // from a line of a note to the next
	sheetPx   = layout.SmallPx
)

// laid places groups down columns, page after page. A heading never stands at the
// foot of a column without a figure under it.
func (s *sheet) laid(groups []application.Group, columns []layout.Column, foot, step int) (out []put, pages int) {
	page, column, y := 0, 0, columns[0].TitleY
	fits := func(tall int) {
		if y+tall <= foot {
			return
		}
		if column++; column == len(columns) {
			column, page = 0, page+1
		}
		y = columns[column].TitleY
	}
	for _, g := range groups {
		for i, r := range g.Rows {
			p := put{row: r}
			if room := columns[0].Room; !s.beside(r, room, sheetPx) {
				if s.left(r, room, sheetPx) < 0 {
					p.notes, p.row.Note = s.broken(r.Note, room, notePx, canvas.Sans), ""
				}
				if r.Value != "" && (!s.beside(p.row, room, sheetPx) || len(p.notes) > 0) {
					p.values = s.broken(r.Value, room, sheetPx, canvas.SansBold)
				}
			}
			tall := step*(1+len(p.values)) + noteStep*len(p.notes)
			if i == 0 {
				fits(sheetHead + tall)
				out = append(out, put{page: page, column: column, y: y, title: g.Title})
				y += sheetHead
			}
			fits(tall)
			p.page, p.column, p.y = page, column, y
			out = append(out, p)
			y += tall
		}
	}
	return out, page + 1
}

// grouped draws one page of groups of figures, the last where there are fewer; it
// answers how many there are.
func (s *sheet) grouped(groups []application.Group, columns []layout.Column, foot, step, page int) (pages int) {
	const (
		headDown, headTall, inside = 12, 52, 16
		titleDown, baseUp, ruleUp  = 51, 19, 4 // the last two from the next line
	)
	down, ruleDown := step-baseUp, step-ruleUp
	all, pages := s.laid(groups, columns, foot, step)
	page = min(page, pages-1)
	for _, r := range all {
		if r.page != page {
			continue
		}
		c := columns[r.column]
		if r.title != "" {
			s.Fill(image.Rect(c.X, r.y+headDown, c.X+c.Room, r.y+headDown+headTall), theme.Black)
			s.StyledText(r.title, c.X+inside, r.y+titleDown, layout.KeyPx, canvas.SansBold, theme.White, canvas.Start)
			continue
		}
		s.name(r.row, image.Pt(c.X, r.y+down), c.Room, sheetPx)
		y := r.y + down
		if r.values == nil {
			value, px := s.value(r.row, c.Room, sheetPx)
			s.line(value, image.Pt(c.X+c.Room, y), px, canvas.SansBold, theme.Black, canvas.End)
		}
		for _, l := range r.notes {
			y += noteStep
			s.label(l, image.Pt(c.X, y), c.Room, notePx, canvas.Sans, canvas.Start)
		}
		for _, l := range r.values {
			y += step
			s.label(l, image.Pt(c.X+c.Room, y), c.Room, sheetPx, canvas.SansBold, canvas.End)
		}
		s.Fill(image.Rect(c.X, y+ruleDown-down, c.X+c.Room, y+ruleDown-down+2), theme.Line)
	}
	return pages
}
