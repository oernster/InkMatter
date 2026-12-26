package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of superconductors asks for.
const (
	OpenSuperconductor  atlas.Act = SuperconductorsActs + iota // the superconductor
	ListSuperconductors                                        // the family, less than nought for all of them
	SuperconductorsByYear
	EveryReport
)

const byTemperature = "By temperature"

// Superconductors draws a page of the list (FR-120, FR-121). family is the one it is
// of, less than nought for all; only then are there families to pick from.
func (p *Painter) Superconductors(h worded.Head, of application.ScaledPage, family, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Superconductors
	buttons := s.scaled(of, at.List, theme.Superconducting[:], page, OpenSuperconductor, atlas.Turn)
	s.Press(buttons[0], SuperconductorsByYear, 0, "By year")
	if family >= 0 {
		for i, k := range of.Keys {
			s.pick(at.Picks[i], k.Name, i == family, ListSuperconductors, i, atlas.LabelPx)
		}
		s.Press(buttons[1], ListSuperconductors, application.NoRow, byTemperature, "All")
		return s.Finish(h)
	}
	end := s.keyed(of.Keys, theme.Superconducting[:], at.Key)
	if at.Hint {
		right := at.Key.X + at.Key.Room
		s.Label("dashed: claim retracted", image.Pt(right, at.Key.TitleY), right-end, atlas.LeastPx, sans, canvas.End)
	}
	s.Press(buttons[1], ListSuperconductors, 0, "By family")
	return s.Finish(h)
}

// SuperconductorYears draws the reports by year (FR-121 to FR-123).
func (p *Painter) SuperconductorYears(h worded.Head, of application.YearsPage) atlas.Drawn {
	const radius, aside, edge = 6, 6, 4 // a family's dots stand a little to its own side
	s, at := p.head(h), p.g.Superconductors
	s.Shrunk(of.Title, image.Pt(at.YearsTitle.X, at.YearsTitle.TitleY), at.YearsTitle.Room, canvas.SansBold, start, atlas.ReadPx, atlas.LongPx)
	s.keyed(of.Keys, theme.Superconducting[:], at.YearsKey)
	r := at.Years
	for _, t := range of.Up {
		y := int(placed(r, 0, t.At)[1])
		s.Fill(image.Rect(r.Min.X, y-1, r.Max.X, y+1), theme.Line)
	}
	s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+edge), theme.Black)
	s.ticked(r, of.Across, of.Up)
	for _, d := range of.Dots {
		at := placed(r, d.Across, d.Up)
		s.Disc(at[0]+float64(d.Of-1)*aside, at[1], radius, theme.Superconducting[d.Of])
	}
	s.milestones(r, of)
	s.Note(of.Note, image.Pt(at.YearsNote.X, at.YearsNote.TitleY), at.YearsNote.Room, 2, atlas.AppNamePx)
	buttons := s.Stepping("All of them", atlas.Turn, false, false, 0, 0)
	s.Press(buttons[0], ListSuperconductors, application.NoRow, byTemperature)
	s.Press(buttons[1], ListSuperconductors, 0, "By family")
	return s.Finish(h)
}

// milestones draws the lines across the years, then the superconductors named among
// them, each with its name in the first seat that lies on nothing.
func (s *sheet) milestones(r image.Rectangle, of application.YearsPage) {
	const (
		ring, edge, reach = 13, 4, 16
		across, down      = 26, 36 // of what answers a tap, from its middle
		apart, tall, px   = 12, 34, atlas.AppNamePx
	)
	var taken []image.Rectangle
	for _, m := range of.Marks {
		y := int(placed(r, 0, m.At)[1])
		s.Dashed(stroke{{float64(r.Min.X), float64(y)}, {float64(r.Max.X), float64(y)}}, edge, faint, theme.Black)
		foot := y - apart
		if foot-tall < r.Min.Y { // no room over the line
			foot = y + tall
		}
		s.Haloed(m.Label, image.Pt(r.Min.X+apart, foot), px, canvas.SansBold, start)
		taken = append(taken, image.Rect(r.Min.X, y-edge, r.Max.X, y+edge), screens.Rect(r.Min.X, foot-tall, s.WidthOf(m.Label, px, canvas.SansBold)+apart, tall))
	}
	middle := func(m application.Milestone) image.Point {
		at := placed(r, m.Across, m.Up)
		return image.Pt(int(at[0]), int(at[1]))
	}
	for _, m := range of.Named {
		at := middle(m)
		if m.Withdrawn {
			atlas.Cross(s.Canvas, float64(at.X), float64(at.Y), reach)
		} else {
			s.dot(point{float64(at.X), float64(at.Y)}, ring, edge, theme.White, theme.Black)
		}
		s.Spot(image.Rect(at.X-across, at.Y-down, at.X+across, at.Y+down), OpenSuperconductor, m.At)
		taken = append(taken, image.Rect(at.X-reach, at.Y-reach, at.X+reach, at.Y+reach))
	}
	for _, m := range of.Named {
		at, wide := middle(m), s.WidthOf(m.Name, px, canvas.SansBold)
		left, over := at.X-reach-apart-wide, at.Y-reach-tall
		seats := []image.Point{{at.X - wide/2, over}, {left, over}, {left, at.Y - tall/2}, {left, at.Y + reach}}
		seat := slices.IndexFunc(seats, func(p image.Point) bool {
			box := screens.Rect(p.X, p.Y, wide, tall)
			return box.Min.X > r.Min.X && box.Max.X < r.Max.X && !slices.ContainsFunc(taken, box.Overlaps)
		})
		if seat < 0 {
			s.Cut = append(s.Cut, m.Name)
			continue
		}
		s.Haloed(m.Name, seats[seat].Add(image.Pt(0, tall-apart/2)), px, canvas.SansBold, start)
		taken = append(taken, screens.Rect(seats[seat].X, seats[seat].Y, wide, tall))
	}
}

// superconductorStep is from one figure of a superconductor to the next.
const superconductorStep = 60

// Superconductor draws one of them (FR-124, FR-125). says is what came of asking for
// its article, empty for nothing.
func (p *Painter) Superconductor(h worded.Head, of application.SuperconductorPage, says string) atlas.Drawn {
	const between, share = 30, 3 // a long formula has no more than a third of the line
	s, at := p.head(h), p.g.Superconductors
	px := s.Fitting(of.Formula, at.Name.Room/share, sans, atlas.ReadPx, atlas.AxisPx)
	formula := s.WidthOf(of.Formula, px, sans)
	s.Shrunk(of.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room-formula-between, canvas.SansBold, start, atlas.TitlePx, atlas.KeyPx)
	s.Label(of.Formula, image.Pt(at.Name.X+at.Name.Room, at.Name.TitleY), at.Name.Room, px, sans, canvas.End)
	if of.Field != nil {
		s.field(*of.Field)
	} else {
		y := s.Passage(application.NoField, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, 2)
		s.Passage(of.Words, image.Pt(at.Words.X, y+between), at.Words.Room, at.WordLines)
	}
	if pages := s.Grouped(of.Groups, at.Groups, at.GroupsFoot, superconductorStep, 0); pages > 1 {
		s.Cut = append(s.Cut, "the figures of "+of.Name)
	}
	buttons := s.Stepping(of.Place, atlas.Move, of.Earlier, of.Later, -1, 1)
	if of.Reported {
		s.Press(buttons[0], EveryReport, 0, "Every report")
		s.ReadIt(buttons[1], says)
	} else {
		s.ReadIt(s.g.Pager.Rest, says)
	}
	return s.Finish(h)
}

// field draws the field a superconductor bears by temperature.
func (s *sheet) field(of application.FieldCurve) {
	const (
		curve, mark, dotted = 8, 4, 13
		inside, down        = 14, 46
	)
	at := s.g.Superconductors
	r := at.Field
	s.Label("Field it can bear", at.FieldTitle, r.Dx(), atlas.SmallPx, canvas.SansBold, start)
	line := drawn(r, of.Line)
	s.Polygon(append(stroke{placed(r, 0, 0)}, line...), theme.NoResistance)
	screens.Strokes(s.Canvas, theme.FieldLine, curve, line)
	s.ticked(r, of.Across, of.Up)
	s.Outline(r, mark, theme.Black)
	const across, low, right, high = .3, .13, .8, .72 // where the words stand
	in, out := placed(r, across, low), placed(r, right, high)
	s.Haloed("No resistance", image.Pt(int(in[0]), int(in[1])), atlas.FigurePx, canvas.SansBold, canvas.Middle)
	s.Haloed("Resists", image.Pt(int(out[0]), int(out[1])), atlas.FigurePx, canvas.SansBold, canvas.Middle)
	if h := of.Helium; h != nil {
		top, foot := placed(r, h.At, 1), placed(r, h.At, 0)
		s.Dashed(stroke{top, foot}, mark, faint, theme.Black)
		if of.HeliumUp > 0 {
			s.dot(placed(r, h.At, of.HeliumUp), dotted, mark, theme.Helium, theme.Black)
		}
		x := s.clamped(h.Label, int(top[0])+inside, atlas.LeastPx, sans, r)
		s.Haloed(h.Label, image.Pt(x, r.Min.Y+down), atlas.LeastPx, sans, start)
	}
	s.Note(of.Note, image.Pt(at.FieldNote.X, at.FieldNote.TitleY), at.FieldNote.Room, 2, atlas.AxisPx)
}

// superconductorsTile draws a magnet floating over a superconductor, its field bent
// round it.
func (s *sheet) superconductorsTile(r image.Rectangle, _ application.SuperconductorsTile) {
	const wide, edge, line = 1.7, 4, 5
	size := min(float64(r.Dx())/wide, float64(r.Dy()))
	at := func(x, up float64) point {
		return point{float64(r.Min.X+r.Dx()/2) + x*size, float64(r.Max.Y) - up*size}
	}
	slab := func(half, top, foot float64) image.Rectangle {
		a, b := at(-half, top), at(half, foot)
		return image.Rect(int(a[0]), int(a[1]), int(b[0]), int(b[1]))
	}
	s.Panel(slab(.62, .24, .04), 0, edge, theme.Held, theme.Black)
	s.Panel(slab(.3, .66, .48), 0, edge, theme.Floating, theme.Black)
	for i, side := range []float64{-1, -1, 1, 1} {
		j := float64(i % 2)
		leaves, out := .16-.09*j, .4+.1*j
		screens.Strokes(s.Canvas, theme.MagnetField, line, append(
			bent(at(side*leaves, .66), at(side*(.2-.06*j), .86+.12*j), at(side*out, .86+.1*j), at(side*out, .57)),
			bent(at(side*out, .57), at(side*out, .28-.1*j), at(side*.3, .34-.04*j), at(side*leaves, .48))...))
	}
}

// bent is a smooth line from a to d that sets out for b and comes in from c.
func bent(a, b, c, d point) (out stroke) {
	const parts = 16
	for i := range parts + 1 {
		t := float64(i) / parts
		u := 1 - t
		of := func(k int) float64 { return u*u*u*a[k] + 3*u*u*t*b[k] + 3*u*t*t*c[k] + t*t*t*d[k] }
		out = append(out, point{of(0), of(1)})
	}
	return out
}
