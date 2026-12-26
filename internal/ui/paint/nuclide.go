package paint

import (
	"image"
	"math"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Nuclide draws one nuclide's page (FR-043 to FR-048). says is what came of asking
// for its article, empty for nothing.
func (p *Painter) Nuclide(h worded.Head, of application.NuclidePage, says string) atlas.Drawn {
	const afterWords = 36
	s, at := p.head(h), p.g.Nuclide
	s.heading(at.Name, of.Name, "")
	y := s.Passage(of.Words, image.Pt(at.Name.X, at.WordsY), at.Name.Room, at.Lines) + afterWords
	s.Rows(of.Rows, at.Rows, max(y, at.Rows.TitleY), at.RowStep, at.RowsFoot, atlas.LongPx)
	s.Panel(at.Curve, 0, screens.ButtonEdge, theme.White, theme.Black)
	if of.Curve != nil {
		s.curve(at, *of.Curve)
	} else {
		const inset, lines = 60, 3
		s.Passage(of.Still, image.Pt(at.Curve.Min.X+inset, at.Curve.Min.Y+at.Curve.Dy()/2), at.Curve.Dx()-inset-inset, lines)
	}
	const placeDown, aside = 16, 20
	before, after := atlas.Ends(at.Turns, at.ArrowW)
	s.Arrow(before, -1, of.Earlier, atlas.Move, -1)
	s.Arrow(after, 1, of.Later, atlas.Move, 1)
	if len(of.Tower) > 0 {
		s.Press(image.Rect(before.Max.X+aside, before.Min.Y, after.Min.X-aside, before.Max.Y), OpenTower, of.Z, of.Tower...)
	} else {
		middle := image.Pt(at.Turns.Min.X+at.Turns.Dx()/2, at.Turns.Min.Y+at.Turns.Dy()/2+placeDown)
		s.Shrunk(of.Place, middle, after.Min.X-before.Max.X-placeDown, canvas.Sans, canvas.Middle, atlas.LongPx, atlas.LeastPx)
	}
	s.Press(at.Chart, OnChart, 0, "On the chart")
	if of.Element != "" {
		s.Press(at.Element, About, of.Z, of.Element, "The element")
	}
	s.Press(at.All, Everything, 0, atlas.EveryFigure)
	s.ReadIt(at.Read, says)
	return s.Finish(h)
}

// curve draws the share left against the half-lives passed with the marker and the
// arrows that move it (FR-046).
func (s *sheet) curve(at layout.Nuclide, m application.Marker) {
	const (
		titleX, titleY                 = 24, 52
		quarters, points               = 4, 120
		beside, figureDown             = 14, 42
		wordsDown, half                = 88, 11
		thin, thick, stem              = 2, 6, 5
		radius, edge                   = 18, 5
		sayX, sayUp                    = 34, 26
		timeDown, saysDown, betweenEnd = 44, 92, 165
	)
	r := at.Plot()
	x := func(passed float64) float64 { return float64(r.Min.X) + passed*float64(r.Dx())/application.HalfLives }
	y := func(left float64) float64 { return float64(r.Max.Y) - left*float64(r.Dy()) }
	s.StyledText(application.CurveTitle, at.Curve.Min.X+titleX, at.Curve.Min.Y+titleY, atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Start)
	line := make([][2]float64, 0, points+3)
	for i := range points + 1 {
		passed := float64(i) * application.HalfLives / points
		line = append(line, [2]float64{x(passed), y(math.Exp2(-passed))})
	}
	s.Polygon(append(line[:len(line):len(line)], [2]float64{x(application.HalfLives), y(0)}, [2]float64{x(0), y(0)}), theme.Left)
	for q := range quarters + 1 {
		at := int(y(float64(q) / quarters))
		s.Fill(image.Rect(r.Min.X, at, r.Max.X, at+thin), theme.Line)
		s.StyledText(strconv.Itoa(q*100/quarters)+"%", r.Min.X-beside, at+half, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.End)
	}
	screens.Strokes(s.Canvas, theme.Black, thick, line)
	s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+thin+1), theme.Black)
	for i := range application.HalfLives + 1 {
		s.StyledText(strconv.Itoa(i), int(x(float64(i))), r.Max.Y+figureDown, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.StyledText("half-lives passed", r.Max.X, r.Max.Y+wordsDown, atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)

	mx, my := x(m.Passed), y(math.Exp2(-m.Passed))
	s.Line(mx, my, mx, y(0), stem, theme.Black)
	s.Disc(mx, my, radius, theme.Black)
	s.Disc(mx, my, radius-edge, theme.Marker)
	// The words stand over the marker to its right, else to its left near the end.
	a, sx := canvas.Start, int(mx)+sayX
	if sx+s.StyledWidth(m.Share, atlas.LongPx, canvas.SansBold) > r.Max.X {
		a, sx = canvas.End, int(mx)-sayX
	}
	s.Haloed(m.Share, image.Pt(sx, int(my)-sayUp), atlas.LongPx, canvas.SansBold, a)
	s.Spot(image.Rect(r.Min.X-radius, r.Min.Y, r.Max.X+radius, r.Max.Y), Along, 0)

	back, on := atlas.Ends(at.Mover, at.ArrowW)
	s.Arrow(back, -1, m.Earlier, Pass, -1)
	s.Arrow(on, 1, m.Later, Pass, 1)
	middle, room := at.Mover.Min.X+at.Mover.Dx()/2, at.Mover.Dx()-betweenEnd-betweenEnd
	s.Shrunk(m.Time, image.Pt(middle, at.Mover.Min.Y+timeDown), room, canvas.SansBold, canvas.Middle, atlas.KindPx, atlas.LongPx)
	s.Label(m.Says, image.Pt(middle, at.Mover.Min.Y+saysDown), room, atlas.AxisPx, canvas.Sans, canvas.Middle)
	s.StyledText(application.Chance, at.Curve.Min.X, at.ChanceY, atlas.KeyPx, canvas.Sans, theme.Black, canvas.Start)
}
