package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// pick draws a button of a choice, black when it is the one chosen.
func (s *sheet) pick(r image.Rectangle, label string, on bool, act Act, at, px int) {
	const inside = 10
	px = s.fitting(label, r.Dx()-inside-inside, canvas.SansBold, px, layout.AxisPx)
	if s.width(label, px, canvas.SansBold) > r.Dx()-inside {
		s.Cut = append(s.Cut, label)
	}
	if on {
		screens.ButtonOn(s.Canvas, r, label, px)
	} else {
		screens.Button(s.Canvas, r, label, px)
	}
	s.Spot(r, act, at)
}

// Setting draws the page a quantity is typed on (FR-061 to FR-063).
func (p *Painter) Setting(h application.Head, of application.SettingPage) Drawn {
	const (
		typedPx, unitPx, side, unitDown = 84, 72, 34, 100
		noteLines                       = 3
	)
	s, at := p.head(h), p.g.Setting
	s.shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, layout.NamePx, layout.LongPx)
	keys.Typed(s.Canvas, at.Typed, of.Typed, typedPx)
	s.StyledText(of.Unit, at.Typed.Max.X-side, at.Typed.Min.Y+unitDown, unitPx, canvas.Sans, theme.Black, canvas.End)
	s.shrunk(of.Range, image.Pt(at.Title.X, at.RangeY), at.Title.Room, canvas.Sans, canvas.Start, layout.FigurePx, layout.LongPx)
	board := at.Keys(of.Signed)
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.Spot(k.Box, Digit, i)
	}
	choice := func(c layout.Column, title string) [2]image.Rectangle {
		s.StyledText(title, c.X, c.TitleY, layout.FigurePx, canvas.SansBold, theme.Black, canvas.Start)
		return c.Halves()
	}
	then := at.Then
	if len(of.Units) > 0 {
		for i, r := range choice(at.Units, "Shown in") {
			s.pick(r, of.Units[i], i == of.UnitOn, Degrees, i, layout.ReadPx)
		}
	} else {
		then = at.Units
	}
	for i, r := range choice(then, "Then work out") {
		s.pick(r, of.Then[i].Label, of.Then[i].On, Work, int(of.Then[i].Of), layout.ReadPx)
	}
	s.passage(of.Note, image.Pt(then.X, at.Note-at.Then.TitleY+then.TitleY), then.Room, noteLines)
	s.press(at.Leave, Back, 0, "Leave it as it was")
	s.press(at.Set, Put, 0, "Set it")
	return s.foot(h)
}

// Path draws a figure along one pressure, else the pressure along one temperature
// (FR-066).
func (p *Painter) Path(h application.Head, of application.PathPage, says string) Drawn {
	s, at := p.head(h), p.g.Path
	s.heading(at.Name, of.Name, "")
	s.pick(at.Cold, "Set pressure", !of.Warm, Graph, 0, layout.FigurePx)
	s.pick(at.Warm, "Set temperature", of.Warm, Graph, 1, layout.FigurePx)
	s.quantity(at.Box.X, at.Box.TitleY, at.Box.Room, of.Box)
	y := at.WarmRows
	if !of.Warm {
		y = at.Rows.TitleY
		for i, label := range of.Figures {
			s.pick(at.Figures[i], label, i == of.On, Follow, i, at.FiguresPx)
		}
	}
	s.graph(at, of)
	s.rows(of.Rows, at.Rows, y, at.Step, at.Strip.Earlier.Min.Y, layout.LongPx)
	const most, close = 9, 10
	note := at.Note
	if note.TitleY == 0 {
		note.TitleY = y + len(of.Rows)*at.Step
	}
	if end := s.para(of.Note, image.Pt(note.X, note.TitleY), note.Room, most, at.NotePx, at.NotePx+close) - at.NotePx - close; end > at.Lowest {
		s.Cut = append(s.Cut, of.Note)
	}
	s.steps(at.Strip, of.Place, of.Earlier, of.Later)
	s.press(at.Strip.Buttons[0], Diagram, 0, "Back to the diagram", "The diagram")
	s.read(at.Strip.Buttons[1], says)
	return s.foot(h)
}

// graph draws a path's lines over its axes.
func (s *sheet) graph(at layout.Path, of application.PathPage) {
	const (
		thin, thick, rim   = 2, 9, 3
		px, down, beside   = layout.AppNamePx, 46, 14
		half               = 11
		radius, edge       = 18, 4
		inside, nearCorner = 30, 60
	)
	r := at.Plot
	var dome stroke
	for _, p := range of.Dome {
		dome = append(dome, point{min(max(p[0], 0), 1), min(max(p[1], 0), 1)})
	}
	if dome = drawn(r, dome); len(dome) > 0 {
		foot := float64(r.Max.Y)
		s.Polygon(append(append(stroke{{dome[0][0], foot}}, dome...), point{dome[len(dome)-1][0], foot}), theme.Dome)
	}
	for _, m := range of.Across.Marks {
		x := int(placed(r, m.At, 0)[0])
		s.Fill(image.Rect(x, r.Min.Y, x+thin, r.Max.Y), theme.Line)
		// The words of the last stay over the drawing's edge.
		w := s.width(m.Words, px, canvas.Sans)
		s.StyledText(m.Words, min(x, r.Max.X+inside-w/2), r.Max.Y+down, px, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range of.Up.Marks {
		y := int(placed(r, 0, m.At)[1])
		s.Fill(image.Rect(r.Min.X, y, r.Max.X, y+thin), theme.Line)
		s.StyledText(m.Words, r.Min.X-beside, max(y+half, r.Min.Y+half+half), px, canvas.Sans, theme.Black, canvas.End)
	}
	s.dashed(dome, rim, unset, theme.Black)
	var lines []stroke
	for _, c := range of.Curves {
		col := lineOf(c, of.Warm)
		for _, piece := range kept(c.Points) {
			line := drawn(r, piece)
			lines = append(lines, line)
			if c.Flat {
				s.dashed(line, thick, together, col)
			} else {
				screens.Strokes(s.Canvas, col, thick, line)
			}
		}
	}
	s.outline(r, screens.ButtonEdge, theme.Black)
	if len(of.Rows) > 0 { // it boils
		s.boils(r, of, radius, edge)
	}
	s.captions(at, of, lines)
}

func lineOf(c application.Curve, warm bool) color.RGBA {
	if c.Phase == fluids.Liquid && !warm && !c.Flat {
		return theme.LiquidLine
	}
	return theme.OtherLine
}

// boils marks where liquid turns to vapour: the two ends of the broken line, else
// those of the flat part.
func (s *sheet) boils(r image.Rectangle, of application.PathPage, radius, edge float64) {
	const px, aside, under, over = layout.LabelPx, 34, 14, 24
	if of.Warm {
		const down, step, up = 70, 46, 74
		flat := of.Curves[len(of.Curves)-1]
		ends := drawn(r, flat.Points)
		for _, at := range ends {
			s.dot(at, radius, edge, theme.OtherLine, theme.Black)
		}
		words := [2]string{"Liquid and vapour", "together"}
		if room := ends[1][0] - ends[0][0]; room < float64(s.width(words[0], layout.SmallPx, canvas.SansBold)) {
			return // too short to stand under
		}
		x, y := int(ends[0][0]+ends[1][0])/2, int(ends[0][1])+down
		if y+step > r.Max.Y {
			y = int(ends[0][1]) - up
		}
		for i, w := range words {
			s.haloed(w, image.Pt(x, y+i*step), layout.SmallPx, canvas.SansBold, canvas.Middle)
		}
		return
	}
	liquid, vapour := of.Curves[0], of.Curves[1]
	for i, c := range []application.Curve{liquid, vapour} {
		end := c.Points[0]
		down := -over
		if i == 0 {
			end, down = c.Points[len(c.Points)-1], under
		}
		at := placed(r, end[0], end[1])
		s.dot(at, radius, edge, lineOf(c, false), theme.Black)
		words := application.PhaseNames[c.Phase]
		x, a := int(at[0])+aside, canvas.Start
		if x+s.width(words, px, canvas.SansBold) > r.Max.X {
			x, a = int(at[0])-aside, canvas.End
		}
		y := min(max(int(at[1])+down, r.Min.Y+px), r.Max.Y-under)
		s.haloed(words, image.Pt(x, y), px, canvas.SansBold, a)
	}
}

// captions says what goes up and across in a corner that no line is near.
func (s *sheet) captions(at layout.Path, of application.PathPage, lines []stroke) {
	const px, inside, step, tall = 36, 20, 46, 40
	r := at.Plot
	words := []string{of.Up.Words}
	if of.Across.Words != "" {
		words = append(words, of.Across.Words)
	}
	wide := 0
	for _, w := range words {
		wide = max(wide, s.width(w, px, canvas.Sans))
	}
	high := (len(words)-1)*step + tall
	corner := func(right, low bool) image.Rectangle {
		x, y := r.Min.X+inside, r.Min.Y+inside
		if right {
			x = r.Max.X - inside - wide
		}
		if low {
			y = r.Max.Y - inside - high
		}
		return screens.Rect(x, y, wide, high)
	}
	free := func(c image.Rectangle) bool {
		c = c.Inset(-inside)
		for _, l := range lines {
			for _, p := range l {
				if image.Pt(int(p[0]), int(p[1])).In(c) {
					return false
				}
			}
		}
		return true
	}
	best := corner(true, false)
	for _, c := range []image.Rectangle{best, corner(false, false), corner(true, true), corner(false, true)} {
		if free(c) {
			best = c
			break
		}
	}
	for i, w := range words {
		s.haloed(w, image.Pt(best.Min.X, best.Min.Y+px+i*step), px, canvas.Sans, canvas.Start)
	}
}
