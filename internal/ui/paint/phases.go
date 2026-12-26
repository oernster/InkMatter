package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// The dashes round what has no edge of its own: the supercritical part of a
// diagram, a figure worked out, the edge of the dome.
var (
	faint    = dashes{10, 10}
	unset    = dashes{14, 10}
	together = dashes{26, 16}
)

// Diagrams draws a page of the substances' small diagrams (FR-060).
func (p *Painter) Diagrams(h application.Head, of []application.SubstanceTile, byName bool, page int) Drawn {
	const (
		w, hi, up, toWords, letterY          = 72, 54, 42, 88, 2
		inside, nameDown, top, foot, linesUp = 24, 58, 84, 116, 44
		radius                               = 9
	)
	s, at := p.head(h), p.g.Phases
	x := at.Key.X
	for _, k := range application.PhaseKey() {
		col := theme.Phase(k.Phase)
		s.Panel(screens.Rect(x, at.Key.TitleY-up, w, hi), 0, screens.ButtonEdge, col, theme.Black)
		s.StyledText(k.Letter, x+w/2, at.Key.TitleY-letterY, layout.AxisPx, canvas.SansBold, shared.On(col), canvas.Middle)
		x = at.Apart + s.StyledText(k.Words, x+toWords, at.Key.TitleY, layout.LongPx, canvas.Sans, theme.Black, canvas.Start)
	}
	if at.Hint {
		s.StyledText("Tap one to open it.", at.Key.X+at.Key.Room, at.Key.TitleY, layout.LongPx, canvas.Sans, theme.Black, canvas.End)
	}
	each := len(at.Tiles)
	pages := (len(of) + each - 1) / each
	page = min(page, pages-1)
	for i, t := range of[page*each : min(len(of), (page+1)*each)] {
		r := at.Tiles[i]
		room := r.Dx() - inside - inside
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		s.line(t.Formula, image.Pt(r.Max.X-inside, r.Min.Y+nameDown), layout.LongPx, canvas.Sans, theme.Black, canvas.End)
		s.label(t.Name, image.Pt(r.Min.X+inside, r.Min.Y+nameDown), room-inside-s.width(t.Formula, layout.LongPx, canvas.Sans), layout.FigurePx, canvas.SansBold, canvas.Start)
		plot := image.Rect(r.Min.X+inside, r.Min.Y+top, r.Max.X-inside, r.Max.Y-foot)
		s.diagram(plot, t.Diagram, radius)
		s.regions(plot, t.Diagram.Letters)
		for n, words := range t.Notes {
			s.shrunk(words, image.Pt(r.Min.X+inside, r.Max.Y-(len(t.Notes)-n)*linesUp+linesUp/2), room, canvas.Sans, canvas.Start, layout.AxisPx, layout.LeastPx)
		}
		s.Spot(r, OpenSubstance, t.At)
	}
	s.turning(page, pages, "As a list", 0, byName)
	return s.foot(h)
}

// regions names the phases where they stand, by their letters when they have them.
func (s *sheet) regions(r image.Rectangle, of []application.Region) {
	const px, long, longPx = layout.LabelPx, 8, layout.AxisPx
	for _, g := range of {
		at, words, size := placed(r, g.Across, g.Up), g.Letter, px
		if words == "" {
			words = g.Words
			if len(words) > long {
				size = longPx
			}
		}
		s.StyledText(words, int(at[0]), int(at[1])+screens.LabelDrop(size), size, canvas.SansBold, shared.On(theme.Phase(g.Phase)), canvas.Middle)
	}
}

// stands is where a temperature and a pressure are on a diagram over r.
func stands(r image.Rectangle, on application.Scale, p fluids.Point) point {
	across, up := on.Place(p)
	return placed(r, across, up)
}

// diagram draws a substance's phases over r with its triple point and its critical
// one, radius across.
func (s *sheet) diagram(r image.Rectangle, d application.Diagram, radius float64) {
	const thick, edge = 5, 3
	at := func(p fluids.Point) point { return stands(r, d.Scale, p) }
	line := func(of []fluids.Point) (out stroke) {
		for _, p := range of {
			out = append(out, at(p))
		}
		return out
	}
	back := func(of stroke) (out stroke) {
		for i := range of {
			out = append(out, of[len(of)-1-i])
		}
		return out
	}
	left, right, top, foot := float64(r.Min.X), float64(r.Max.X), float64(r.Min.Y), float64(r.Max.Y)
	triple, critical := at(d.Triple), at(d.Critical)
	boil, melt := line(d.Boiling), line(d.Melting)
	if !d.Superfluid {
		melt = append(stroke{triple}, melt...)
	}
	if d.NoMelt {
		melt = append(melt, point{triple[0], top}) // to fill beside, never drawn
	}
	// The melting line in two: what of it is colder than the critical point and
	// what is not.
	cold := melt
	for i, p := range melt {
		if p[0] > critical[0] {
			cold = melt[:i]
			break
		}
	}
	hot, end := melt[len(cold):], melt[len(melt)-1]
	super := stroke{critical, {right, critical[1]}, {right, top}}
	roof := top // over the critical point
	liquid := append(stroke{}, boil...)
	if len(hot) > 0 {
		roof = cold[len(cold)-1][1]
		super = append(append(super, point{end[0], top}), back(hot)...)
		liquid = append(liquid, point{critical[0], roof})
	} else {
		liquid = append(liquid, point{critical[0], top}, point{end[0], top})
	}
	s.Fill(r, theme.Phase(fluids.Vapour))
	s.Polygon(append(super, point{critical[0], roof}), theme.Phase(fluids.Supercritical))
	s.Polygon(append(liquid, back(cold)...), theme.Phase(fluids.Liquid))
	if d.Superfluid {
		s.Fill(image.Rect(r.Min.X, r.Min.Y, int(triple[0]), r.Max.Y), theme.Superfluid)
		s.Polygon(append(stroke{{triple[0], top}, {end[0], top}}, back(melt)...), theme.Phase(fluids.Solid))
		s.dashed(stroke{{triple[0], foot}, {triple[0], top}}, screens.ButtonEdge, unset, theme.Black)
	} else if d.NoFrost {
		s.Polygon(append(append(stroke{{left, triple[1]}}, melt...), point{end[0], top}, point{left, top}), theme.Phase(fluids.Solid))
		grey, side := triple[1], stroke{{left, triple[1]}, triple, {triple[0], foot}}
		if d.NoMelt {
			grey, side = top, stroke{{triple[0], top}, {triple[0], foot}}
		}
		s.Fill(image.Rect(r.Min.X, int(grey), int(triple[0]), r.Max.Y), theme.Unheld)
		s.dashed(side, screens.ButtonEdge, unset, theme.Black)
	} else {
		frost := line(d.Frost)
		s.Polygon(append(append(append(stroke{{left, foot}}, frost...), melt...), point{end[0], top}, point{left, top}), theme.Phase(fluids.Solid))
		for len(frost) > 1 && frost[1][1] >= foot-1 { // off the diagram
			frost = frost[1:]
		}
		screens.Strokes(s.Canvas, theme.Black, thick, frost)
	}
	screens.Strokes(s.Canvas, theme.Black, thick, boil)
	if !d.NoMelt {
		screens.Strokes(s.Canvas, theme.Black, thick, melt)
	}
	s.dashed(stroke{{critical[0], roof}, critical, {right, critical[1]}}, edge, faint, theme.Black)
	s.outline(r, screens.ButtonEdge, theme.Black)
	for _, p := range []point{triple, critical} {
		s.dot(p, radius, edge, theme.Black, theme.White)
	}
}

// edges draws the marks along the foot and the side of a drawing with their words.
func (s *sheet) edges(r image.Rectangle, across, up []application.Mark) {
	const long, px, down, beside, half, thin = 12, layout.AppNamePx, 48, 20, 11, 2
	for _, m := range across {
		x := int(placed(r, m.At, 0)[0])
		s.Fill(image.Rect(x, r.Max.Y, x+thin, r.Max.Y+long), theme.Black)
		s.StyledText(m.Words, x, r.Max.Y+down, px, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range up {
		y := int(placed(r, 0, m.At)[1])
		s.Fill(image.Rect(r.Min.X-long, y, r.Min.X, y+thin), theme.Black)
		s.StyledText(m.Words, r.Min.X-beside, y+half, px, canvas.Sans, theme.Black, canvas.End)
	}
}

// Substance draws one substance with the state set (FR-061 to FR-065). says is what
// came of asking for its article, empty for nothing.
func (p *Painter) Substance(h application.Head, of application.SubstancePage, says string) Drawn {
	const radius = 13
	s, at := p.head(h), p.g.Substance
	s.heading(at.Name, of.Name, of.Formula)
	s.diagram(at.Plot, of.Diagram, radius)
	s.edges(at.Plot, of.Diagram.Across, of.Diagram.Up)
	s.regions(at.Plot, of.Diagram.Names)
	s.points(at.Plot, of)
	if of.Pin != nil {
		s.pin(stands(at.Plot, of.Diagram.Scale, *of.Pin))
	}
	s.Spot(at.Plot, Point, 0)
	s.band(at.Band, of.Phases, of.Nothing)
	s.quantities(at.Boxes, of.Boxes)
	switch {
	case len(of.Rows) > 0:
		s.rows(of.Rows, at.One, at.One.TitleY, at.OneStep, at.Lowest, layout.LongPx)
		s.under(at.OneNote, at.One.TitleY+len(of.Rows)*at.OneStep, of.Note, at.Lowest)
	case len(of.Pairs) > 0:
		s.under(at.TwoNote, s.pairs(at, of), of.Note, at.Lowest)
	default:
		const lines = 8
		s.passage(of.Note, image.Pt(at.One.X, at.One.TitleY), at.One.Room, lines)
	}
	s.steps(at.Strip, of.Place, of.Earlier, of.Later)
	s.press(at.Strip.Buttons[0], Graph, 0, "Draw a path")
	s.press(at.Strip.Buttons[1], Everything, 0, everyFigure)
	s.read(at.Strip.Buttons[2], says)
	return s.foot(h)
}

// under draws a note in its own place; where it has none, from y on; it ends by
// lowest.
func (s *sheet) under(c layout.Column, y int, words string, lowest int) {
	const px, step, most = layout.AxisPx, 42, 8
	if c.TitleY > 0 {
		y = c.TitleY
	}
	if end := s.para(words, image.Pt(c.X, y), c.Room, most, px, step) - step; end > lowest {
		s.Cut = append(s.Cut, words)
	}
}

// steps draws the arrows between the pages of a sort with the place between them.
func (s *sheet) steps(at layout.Strip, place string, earlier, later bool) {
	s.Arrow(at.Earlier, -1, earlier, Move, -1)
	s.Arrow(at.Later, 1, later, Move, 1)
	s.label(place, at.Place, at.Later.Min.X-at.Earlier.Max.X, layout.FigurePx, canvas.Sans, canvas.Middle)
}

// points names the triple point and the critical one beside their dots.
func (s *sheet) points(r image.Rectangle, of application.SubstancePage) {
	const (
		px, small, step         = 36, layout.AxisPx, 42
		aside, tripleY, criticY = 30, 44, 104
	)
	d := of.Diagram
	for i, p := range []fluids.Point{d.Triple, d.Critical} {
		at := stands(r, d.Scale, p)
		x, y := int(at[0])+aside, int(at[1])+tripleY
		if i > 0 {
			x, y = int(at[0])-aside, int(at[1])+criticY
		}
		words := of.Points[i]
		s.haloed(words.Name, image.Pt(s.clamped(words.Figures, x, small, canvas.Sans, r), y), px, canvas.SansBold, canvas.Start)
		s.haloed(words.Figures, image.Pt(s.clamped(words.Figures, x, small, canvas.Sans, r), y+step), small, canvas.Sans, canvas.Start)
	}
}

// pin marks where the state stands.
func (s *sheet) pin(at point) {
	const outer, inner, wide, thin = 25, 13, 5, 3
	s.dot(at, outer, wide, theme.White, theme.Black)
	s.dot(at, inner, thin, theme.Marker, theme.Black)
}

// band names the phases, side by side where two stand together; nothing is what it
// says where there is none.
func (s *sheet) band(r image.Rectangle, of []application.Region, nothing string) {
	const px = layout.KindPx
	if len(of) == 0 {
		s.Panel(r, 0, screens.ButtonEdge, theme.Idle, theme.Black)
		s.StyledText(nothing, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px), px, canvas.SansBold, theme.Black, canvas.Middle)
		return
	}
	each := r.Dx() / len(of)
	for i, g := range of {
		part, col := screens.Rect(r.Min.X+i*each, r.Min.Y, each, r.Dy()), theme.Phase(g.Phase)
		s.Panel(part, 0, screens.ButtonEdge, col, theme.Black)
		s.StyledText(g.Words, part.Min.X+each/2, part.Min.Y+r.Dy()/2+screens.LabelDrop(px), px, canvas.SansBold, shared.On(col), canvas.Middle)
	}
}

// quantities draws the three boxes one under another: a whole edge round one that
// a tap sets, a dashed one round what is worked out.
func (s *sheet) quantities(c layout.Column, of []application.Box) {
	const step = 104
	for i, b := range of {
		s.quantity(c.X, c.TitleY+i*step, c.Room, b)
	}
}

func (s *sheet) quantity(x, y, room int, b application.Box) {
	const (
		tall, wide, narrow, least     = 88, 470, 400, 780
		apart, inside                 = 20, 12
		alone, over, howDown, figures = 58, 42, 78, 60
	)
	w := wide
	if room < least {
		w = narrow
	}
	r := screens.Rect(x+room-w, y, w, tall)
	down := alone
	if b.How != "" {
		down = over
		s.label(b.How, image.Pt(x, y+howDown), room-w-apart, layout.AppNamePx, canvas.Sans, canvas.Start)
	}
	s.label(b.Label, image.Pt(x, y+down), room-w-apart, layout.LongPx, canvas.Sans, canvas.Start)
	if b.How != "" {
		s.dashed(around(r), screens.ButtonEdge, unset, theme.Black)
	} else {
		screens.Boxed(s.Canvas, r, screens.ButtonEdge)
	}
	s.shrunk(b.Value, image.Pt(r.Min.X+w/2, y+figures), w-inside-inside, canvas.SansBold, canvas.Middle, layout.LongPx, layout.LeastPx)
	if b.Sets {
		s.Spot(r, Set, int(b.Of))
	}
}

// pairs draws the figures of two phases side by side; it answers where a note may
// start.
func (s *sheet) pairs(at layout.Substance, of application.SubstancePage) int {
	const (
		column, apart, headDown      = 240, 16, 64
		unitBeside, unitUnder        = 12, 40
		rule, ruleUnder, thin, after = 22, 58, 2, 14
	)
	c := at.Two
	right := func(i int) int { return c.X + c.Room - (len(of.Phases)-1-i)*column }
	for i, p := range of.Phases {
		s.StyledText(p.Words, right(i), c.TitleY, layout.AxisPx, canvas.SansBold, theme.Black, canvas.End)
	}
	y := c.TitleY + headDown
	for _, row := range of.Pairs {
		end := s.label(row.Label, image.Pt(c.X, y), c.Room-column-column, layout.LabelPx, canvas.Sans, canvas.Start)
		down := rule
		if at.UnitUnder {
			down = ruleUnder
			s.label(row.Unit, image.Pt(c.X, y+unitUnder), c.Room-column-column, layout.AppNamePx, canvas.Sans, canvas.Start)
		} else {
			s.label(row.Unit, image.Pt(end+unitBeside, y), right(0)-column-end+apart+apart, layout.LeastPx, canvas.Sans, canvas.Start)
		}
		for i, v := range row.Values {
			s.shrunk(v, image.Pt(right(i), y), column-apart, canvas.SansBold, canvas.End, layout.LabelPx, layout.AxisPx)
		}
		s.Fill(image.Rect(c.X, y+down, c.X+c.Room, y+down+thin), theme.Line)
		y += at.TwoStep
	}
	return y + after
}
