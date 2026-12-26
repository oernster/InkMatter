package paint

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Nucleus draws every figure of a nuclide (FR-205).
func (p *Painter) Nucleus(h worded.Head, of application.NucleusPage) atlas.Drawn {
	s, at := p.head(h), p.g.Nucleus
	s.Shrunk(of.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, canvas.Start, atlas.TitlePx, atlas.LongPx)
	s.firmness(at, of)
	s.squeezed(of.Groups, at.Rows, at.Foot)
	to := s.Stepping("Next to it", atlas.Move, of.Earlier, of.Later, -1, 1)
	s.Press(to[0], OpenNuclide, 0, "Its curve")
	s.Press(to[1], Becomes, 0, "What it becomes", "Its decays")
	return s.Finish(h)
}

// squeezed draws groups of figures in one column, nearer together where there are
// many.
func (s *sheet) squeezed(groups []worded.Group, c atlas.Column, foot int) {
	const nearest = 41
	columns, step := []atlas.Column{c}, atlas.FiguresStep
	for step > nearest && s.PagesOf(groups, columns, foot, step) > 1 {
		step--
	}
	if s.Grouped(groups, columns, foot, step, 0) > 1 {
		s.Cut = append(s.Cut, "the figures at the foot")
	}
}

// firmness draws the curve of how firmly nuclei are held with the nuclide on it.
func (s *sheet) firmness(at layout.Nucleus, of application.NucleusPage) {
	const (
		mostA, mostMeV      = 280.0, 9.5
		eachA, eachMeV      = 50, 3
		beside, half, under = 14, 11, 44
		alongUp             = 88
		thick, foot         = 7, 4
		small, large, edge  = 12, 16, 4
		namePx              = 36
		wordsDown, wordsUp  = 64, 30
		apart, near         = 190, 60 // how near iron's words may come to the nuclide's
	)
	r := at.Plot
	place := func(a, e float64) point { return placed(r, a/mostA, e/mostMeV) }
	s.StyledText(application.CurveOfFirmness, at.Title.X, at.Title.Y, atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Start)
	for e := 0; float64(e) < mostMeV; e += eachMeV {
		y := int(place(0, float64(e))[1])
		s.Fill(image.Rect(r.Min.X, y, r.Max.X, y+2), theme.Line)
		s.StyledText(strconv.Itoa(e), r.Min.X-beside, y+half, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.End)
	}
	for a := 0; a < mostA; a += eachA {
		s.StyledText(strconv.Itoa(a), int(place(float64(a), 0)[0]), r.Max.Y+under, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.StyledText(application.AlongFirmness, r.Max.X, r.Max.Y+alongUp, atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	line := make(stroke, 0, len(of.Line))
	for _, one := range of.Line {
		line = append(line, place(one[0], one[1]))
	}
	screens.Strokes(s.Canvas, theme.LiquidLine, thick, line)
	s.Fill(image.Rect(r.Min.X, r.Max.Y-foot/2, r.Max.X, r.Max.Y+foot/2), theme.Black)

	mark := func(h application.Held, radius float64, col color.RGBA, named bool) {
		p := place(h.A, h.MeV)
		s.dot(p, radius, edge, col, theme.Black)
		if !named {
			return
		}
		y := int(p[1]) + wordsDown
		if y > r.Max.Y {
			y = int(p[1]) - wordsUp
		}
		x := s.clamped(h.Name, int(p[0]), namePx, canvas.SansBold, r)
		s.Haloed(h.Name, image.Pt(x, y), namePx, canvas.SansBold, canvas.Start)
	}
	ironNamed := true
	if of.Of != nil {
		one, iron := place(of.Of.A, of.Of.MeV), place(of.Iron.A, of.Iron.MeV)
		ironNamed = math.Abs(one[0]-iron[0]) > apart || math.Abs(one[1]-iron[1]) > near
	}
	mark(of.Iron, small, theme.Black, ironNamed)
	if of.Of != nil {
		mark(*of.Of, large, theme.Marker, true)
	}
}

// Chain draws what a nuclide becomes (FR-206, FR-207): boxes by their protons and
// mass where there is room for them, else a list.
func (p *Painter) Chain(h worded.Head, of application.ChainPage) atlas.Drawn {
	s, at := p.head(h), p.g.Chain
	s.Shrunk(of.Title, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, canvas.Start, atlas.TitlePx, atlas.LongPx)
	if boxes, key, ok := gridded(at, of.Steps); ok {
		s.boxes(boxes, of.Steps)
		s.sorts(key, of)
	} else {
		s.listing(at, of)
	}
	to := s.Stepping(fmt.Sprintf("%d in all", len(of.Steps)), atlas.Move, false, false, 0, 0)
	s.Press(to[0], OpenNuclide, 0, "Its curve")
	s.Press(to[1], Everything, 0, "Its figures")
	return s.Finish(h)
}

// gridded is where each step's box stands with the place for the key; false where
// there is no room for either.
func gridded(at layout.Chain, steps []application.ChainStep) (boxes []image.Rectangle, key image.Rectangle, ok bool) {
	if at.Grid.Empty() {
		return nil, key, false
	}
	var masses []int
	mostZ, leastZ := steps[0].Z, steps[0].Z
	for _, one := range steps {
		if !slices.Contains(masses, one.A) {
			masses = append(masses, one.A)
		}
		mostZ, leastZ = max(mostZ, one.Z), min(leastZ, one.Z)
	}
	const least = 13 // between two boxes; drawn as far apart as eleven of them leave
	across := at.Wide + least
	if (mostZ-leastZ+1)*across > at.Grid.Dx() || len(masses)*at.Down > at.Grid.Dy() {
		return nil, key, false
	}
	for _, one := range steps {
		x, y := at.Grid.Min.X+(mostZ-one.Z)*across, at.Grid.Min.Y+slices.Index(masses, one.A)*at.Down
		boxes = append(boxes, image.Rect(x, y, x+at.Wide, y+at.Tall))
	}
	for _, key = range at.Keys {
		if !slices.ContainsFunc(boxes, key.Overlaps) && !crossed(boxes, key) {
			return boxes, key, true
		}
	}
	return nil, key, false
}

// crossed reports whether a line between two boxes goes over r.
func crossed(boxes []image.Rectangle, r image.Rectangle) bool {
	const points = 40
	for i := range len(boxes) - 1 {
		a, b := middle(boxes[i]), middle(boxes[i+1])
		for n := range points {
			if a.Add(b.Sub(a).Mul(n).Div(points)).In(r) {
				return true
			}
		}
	}
	return false
}

func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }

func (s *sheet) boxes(boxes []image.Rectangle, steps []application.ChainStep) {
	const thick, inside = 6, 8
	const nameUp, figure, unit = 18, 14, 44 // from the middle to the baselines
	for i := range len(boxes) - 1 {
		a, b := middle(boxes[i]), middle(boxes[i+1])
		s.Line(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y), thick, theme.Black)
	}
	for i, r := range boxes {
		one, at := steps[i], middle(r)
		col := theme.Sort(one.Sort)
		ink := shared.On(col)
		s.Box(r, col)
		put := func(words string, y, px int, st canvas.Style) {
			s.Say(words, image.Pt(at.X, at.Y+y), s.Fitting(words, r.Dx()-inside-inside, st, px, atlas.LeastPx-inside), st, ink, canvas.Middle)
		}
		put(one.Short, -nameUp, atlas.AxisPx, canvas.SansBold)
		put(one.Lines[0], figure, atlas.LeastPx, canvas.Sans)
		put(one.Lines[1], unit, atlas.LeastPx, canvas.Sans)
	}
}

// sorts draws the key of a chain's colours with its note under it.
func (s *sheet) sorts(r image.Rectangle, of application.ChainPage) {
	const step, wide, tall, words, down, toNote, lines = 62, 60, 46, 78, 36, 56, 6
	y := r.Min.Y
	for _, one := range of.Sorts {
		s.Box(image.Rect(r.Min.X, y, r.Min.X+wide, y+tall), theme.Sort(one))
		s.Label(application.SortWords[one].Means, image.Pt(r.Min.X+words, y+down), r.Dx()-words, atlas.AppNamePx, canvas.Sans, canvas.Start)
		y += step
	}
	if low := s.Note(of.Note, image.Pt(r.Min.X, y+toNote), r.Dx(), lines, atlas.AppNamePx); low-atlas.AppNamePx > r.Max.Y {
		s.Cut = append(s.Cut, of.Note)
	}
}

// listing draws a chain down its lists, as many lines in each.
func (s *sheet) listing(at layout.Chain, of application.ChainPage) {
	const (
		most, between    = 100, 16
		boxW, narrow     = 270, 200 // of a room; of half of it
		apart, thick     = 30, 8
		doesPart, inside = 0.26, 14
	)
	each := (len(of.Steps) + len(at.Lists) - 1) / len(at.Lists)
	step := min(most, (at.ListFoot-at.Lists[0].TitleY)/max(1, each))
	namePx := min(atlas.CountPx, step/2)
	textPx := min(atlas.LongPx, step/2+1)
	for i, one := range of.Steps {
		c, line := at.Lists[i/each], i%each
		w, lasts := boxW, one.Life
		if len(at.Lists) > 1 {
			w, lasts = narrow, strings.TrimSpace(strings.Join(one.Lines[:], " "))
		}
		y := c.TitleY + line*step
		r := image.Rect(c.X, y, c.X+w, y+step-between)
		base := y + r.Dy()/2 + screens.LabelDrop(textPx)
		if i < len(of.Steps)-1 && line < each-1 {
			x := float64(middle(r).X)
			s.Line(x, float64(r.Max.Y), x, float64(y+step), thick, theme.Black)
		}
		col := theme.Sort(one.Sort)
		s.Box(r, col)
		s.StyledText(one.Short, middle(r).X, y+r.Dy()/2+screens.LabelDrop(namePx), s.Fitting(one.Short, w-inside-inside, canvas.SansBold, namePx, atlas.LeastPx), canvas.SansBold, shared.On(col), canvas.Middle)
		x, end := r.Max.X+apart, c.X+c.Room
		does := int(float64(c.Room) * doesPart)
		px := s.Fitting(one.Does, does, canvas.Sans, min(textPx, atlas.SmallPx), atlas.LeastPx-inside/2)
		s.Label(one.Does, image.Pt(end, base), does, px, canvas.Sans, canvas.End)
		end -= does + apart
		life := s.Fitting(lasts, (end-x)*3/5, canvas.SansBold, textPx, atlas.LeastPx)
		start := end - s.WidthOf(lasts, life, canvas.SansBold)
		s.Say(lasts, image.Pt(end, base), life, canvas.SansBold, theme.Black, canvas.End)
		s.Shrunk(one.Name, image.Pt(x, base), start-inside-x, canvas.Sans, canvas.Start, textPx, atlas.LeastPx-inside/2)
	}
	s.Note(of.Note, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, at.NoteLines, atlas.AxisPx)
}
