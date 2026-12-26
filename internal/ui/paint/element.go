package paint

import (
	"image"
	"math"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Element draws one element's page (FR-026 to FR-031). says is what came of asking
// for its article, empty for nothing.
func (p *Painter) Element(h worded.Head, of application.ElementPage, says string) atlas.Drawn {
	const step, noteLines = 72, 4
	s, at := p.head(h), p.g.Element
	s.heading(at.Name, of.Name, of.Symbol+" · "+strconv.Itoa(of.Z))
	s.Passage(of.Words, image.Pt(at.Name.X, at.WordsY), at.Name.Room, at.Lines)
	s.Panel(at.Drawing, 0, screens.ButtonEdge, theme.White, theme.Black)
	s.shells(at, of)
	s.Note(application.Schematic, at.NoteAt, at.NoteRoom, noteLines, atlas.AxisPx)
	s.nature(at.Nature, of.Natural)
	s.Rows(of.Rows, at.Name, at.RowsTop, step, at.RowsFoot, atlas.FigurePx)
	s.steps(at.Strip, of.Place, of.Earlier, of.Later)
	s.Press(at.Strip.Buttons[0], Beneath, 0, "Nuclides")
	s.Press(at.Strip.Buttons[1], Compare, 1, "Compare")
	s.Press(at.Strip.Buttons[2], Everything, 0, atlas.EveryFigure, "All")
	s.ReadIt(at.Strip.Buttons[3], says)
	return s.Finish(h)
}

// heading draws a page's name with what goes at the other end of its line.
func (s *sheet) heading(c atlas.Column, name, end string) {
	const apart = 30
	room := c.Room
	if end != "" {
		s.Say(end, image.Pt(c.X+room, c.TitleY), atlas.CountPx, canvas.Sans, theme.Black, canvas.End)
		room -= apart + s.WidthOf(end, atlas.CountPx, canvas.Sans)
	}
	s.Shrunk(name, image.Pt(c.X, c.TitleY), room, canvas.SansBold, canvas.Start, atlas.NamePx, atlas.LongPx)
}

// shells draws how many electrons each shell holds as rings about a middle
// (FR-029). An electron is made smaller where a ring is crowded.
func (s *sheet) shells(at layout.Element, of application.ElementPage) {
	const (
		middle, inset      = 0.24, 20 // of the outer radius; a ring inside its share
		wide, ring, edge   = 4, 4, 3
		most, least, touch = 17.0, 7.0, 0.42 // an electron's radius; how much of its place it takes
	)
	x, y := float64(at.Drawing.Min.X+at.Drawing.Dx()/2), float64(at.Drawing.Min.Y+at.Drawing.Dy()/2)
	outer := float64(at.Outer)
	inner := outer * middle
	for i, many := range of.Shells {
		r := inner + (outer-inner)*float64(i+1)/float64(len(of.Shells)) - inset + most
		s.Ring(x, y, r, ring, theme.Shell)
		part := 2 * math.Pi / float64(many)
		electron := max(least, min(most, r*part*touch))
		for k := range many {
			sin, cos := math.Sincos(float64(k)*part - math.Pi/2)
			s.Disc(x+r*cos, y+r*sin, electron, theme.Black)
			s.Disc(x+r*cos, y+r*sin, electron-edge, theme.Electron)
		}
	}
	s.Disc(x, y, inner, theme.Black)
	s.Disc(x, y, inner-wide, theme.Nucleus)
	px := atlas.TitlePx
	s.StyledText(of.Symbol, int(x), int(y)+screens.LabelDrop(px), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// nature draws the shares an element's nuclides have in nature: a bar each for a
// few of them, two columns of figures for many.
func (s *sheet) nature(c atlas.Column, of []application.Part) {
	const (
		most, step     = 3, 76
		small, close   = atlas.KeyPx, 46
		between, h, up = 22, 40, 36
		apart, first   = 40, 58
	)
	s.StyledText(application.InNature, c.X, c.TitleY, atlas.FigurePx, canvas.SansBold, theme.Black, canvas.Start)
	y := c.TitleY
	switch {
	case len(of) == 0:
		s.Passage(application.NoneInNature, image.Pt(c.X, y+step), c.Room, 2)
	case len(of) <= most:
		name, figure := 0, 0
		for _, p := range of {
			name = max(name, s.WidthOf(p.Name, atlas.LongPx, canvas.SansBold)+between)
			figure = max(figure, s.WidthOf(p.Share, atlas.LongPx, canvas.Sans)+between)
		}
		full := c.Room - name - figure
		for _, p := range of {
			y += step
			s.Label(p.Name, image.Pt(c.X, y), name, atlas.LongPx, canvas.SansBold, canvas.Start)
			const thin, edge = 6, 3
			s.Panel(screens.Rect(c.X+name, y-up, max(thin, int(float64(full)*p.Of)), h), 0, edge, theme.Natural, theme.Black)
			s.Label(p.Share, image.Pt(c.X+c.Room, y), figure, atlas.LongPx, canvas.Sans, canvas.End)
		}
	default:
		column, rows := (c.Room-apart)/2, (len(of)+1)/2
		for i, p := range of {
			x, y := c.X+i/rows*(column+apart), y+first+i%rows*close
			end := s.Say(p.Name, image.Pt(x, y), small, canvas.SansBold, theme.Black, canvas.Start)
			s.Shrunk(p.Share, image.Pt(x+column, y), x+column-end-apart/2, canvas.Sans, canvas.End, small, atlas.LeastPx)
		}
	}
}

// Compared draws two elements side by side (FR-030).
func (p *Painter) Compared(h worded.Head, of application.ComparePage) atlas.Drawn {
	const (
		box, nameX, nameY, first = 110, 134, 72, 190
		barH, barEdge            = 22, 3
		unitDown, inside         = 48, 20
		noteX, close             = 14, 2
	)
	s, at := p.head(h), p.g.Compare
	left := func(i int) int { return at.Left + at.Label + i*(at.Each+at.Apart) }
	for i, z := range of.Z {
		r := screens.Rect(left(i), at.Top, box, box)
		col := theme.Set(elements.Families, int(elements.FamilyOf(z)))
		s.Panel(r, 0, screens.ButtonEdge, col, theme.Black)
		px := atlas.KindPx
		s.StyledText(of.Symbols[i], r.Min.X+box/2, r.Min.Y+box/2+screens.LabelDrop(px), px, canvas.SansBold, shared.On(col), canvas.Middle)
		s.Shrunk(of.Names[i], image.Pt(left(i)+nameX, at.Top+nameY), at.Each-nameX, canvas.SansBold, canvas.Start, atlas.CountPx, atlas.LongPx)
	}
	y := at.Top + first
	for _, row := range of.Rows {
		end := s.Label(row.Label, image.Pt(at.Left, y), at.Label-inside, atlas.LongPx, canvas.Sans, canvas.Start)
		if at.UnitBeside {
			to := at.Left + at.Label - inside
			s.Shrunk(row.Unit, image.Pt(to, y), to-end-inside, canvas.Sans, canvas.End, atlas.AppNamePx, atlas.LeastPx)
		} else {
			s.Label(row.Unit, image.Pt(at.Left, y+unitDown), at.Label-inside, atlas.AxisPx, canvas.Sans, canvas.Start)
		}
		for i, v := range row.Values {
			value, room := v.Value, at.Each
			// A remark goes beside its figure where there is room, else under the bar.
			beside := room - noteX - s.WidthOf(v.Note, atlas.LeastPx, canvas.Sans)
			under := !at.UnitBeside || s.WidthOf(v.Short, atlas.LongPx, canvas.SansBold) > beside
			if v.Note != "" && !under {
				room = beside
			}
			if s.WidthOf(value, atlas.LongPx, canvas.SansBold) > room {
				value = v.Short
			}
			end := s.Shrunk(value, image.Pt(left(i), y), room, canvas.SansBold, canvas.Start, atlas.FigurePx, atlas.LabelPx)
			switch {
			case v.Note == "":
			case under:
				px := s.Fitting(v.Note, at.Each, canvas.Sans, atlas.AxisPx, atlas.LeastPx)
				s.Para(v.Note, image.Pt(left(i), y+at.BarDown+barH+at.RemarkDown), at.Each, at.RemarkLines, px, px+close)
			default:
				s.Say(v.Note, image.Pt(end+noteX, y), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
			}
			if long := int(row.Bars[i] * float64(at.Each-inside)); long > 0 {
				s.Panel(screens.Rect(left(i), y+at.BarDown, max(long, barEdge+barEdge), barH), 0, barEdge, theme.Pair[i], theme.Black)
			}
		}
		y += at.Step
	}
	s.Note(of.Note, at.Note, at.NoteRoom, 2, atlas.AxisPx)
	s.Press(at.Buttons[0], Compare, 0, atlas.Opened("Change", of.Lower[0], of.Symbols[0])...)
	s.Press(at.Buttons[1], Compare, 1, atlas.Opened("Change", of.Lower[1], of.Symbols[1])...)
	s.Press(at.Buttons[2], About, 0, atlas.Opened("All about", of.Lower[0], of.Symbols[0])...)
	return s.Finish(h)
}
