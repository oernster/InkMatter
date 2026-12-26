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
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Chart draws every nuclide by its neutrons and protons (FR-040).
func (p *Painter) Chart(h worded.Head, of application.ChartPage) atlas.Drawn {
	const hintLines = 3
	s, at := p.head(h), p.g.Chart
	s.StyledText(worded.Count(len(of.Squares))+" nuclides", at.Count.X, at.Count.TitleY, atlas.CountPx, canvas.SansBold, theme.Black, canvas.Start)
	s.StyledText(byLife, at.Coloured.X, at.Coloured.Y, atlas.LabelPx, canvas.Sans, theme.Black, canvas.Start)
	s.lives(at.Keys[0], 0, at.Split, at.KeyStep, of.Counts)
	s.lives(at.Keys[1], at.Split, nuclides.BandCount, at.KeyStep, of.Counts)
	s.Passage(application.ChartHint, image.Pt(at.Hint.X, at.Hint.TitleY), at.Hint.Room, hintLines)
	if at.Note.Room > 0 {
		s.Note(application.ChartNote, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, 2, atlas.SmallPx)
	}
	s.Press(at.Pick, Pick, 0, "Go to an element")
	s.Panel(at.Box, 0, screens.ButtonEdge, theme.White, theme.Black)
	s.axes(at.Plot())
	s.plot(at.Plot(), of)
	s.Haloed("as many neutrons as protons", s.equal(at.Plot()), atlas.AppNamePx, canvas.Sans, canvas.End)
	s.Spot(at.Plot(), Chart, 0)
	return s.Finish(h)
}

// across and up are the pixels where a count of neutrons or protons starts on a
// chart in r.
func across(r image.Rectangle, n int) int {
	return r.Min.X + int(math.Round(float64(n)*float64(r.Dx())/layout.ChartWide))
}

func up(r image.Rectangle, z int) int {
	return r.Max.Y - int(math.Round(float64(z)*float64(r.Dy())/layout.ChartTall))
}

// ChartAt is how many protons and neutrons a pixel of the whole chart stands for.
func (p *Painter) ChartAt(at image.Point) (z, n int) {
	r := p.g.Chart.Plot()
	return (r.Max.Y - at.Y) * layout.ChartTall / r.Dy(), (at.X - r.Min.X) * layout.ChartWide / r.Dx()
}

// plot draws the squares, with the line along which protons and neutrons are as
// many under them.
func (s *sheet) plot(r image.Rectangle, of application.ChartPage) {
	const line = 3
	s.Line(float64(r.Min.X), float64(r.Max.Y), float64(across(r, of.MostZ)), float64(up(r, of.MostZ)), line, theme.Line)
	for _, q := range of.Squares {
		s.Fill(image.Rect(across(r, q.N), up(r, q.Z+1), across(r, q.N+1), up(r, q.Z)), theme.Life(q.Band))
	}
}

// equal is where the words about that line end.
func (s *sheet) equal(r image.Rectangle) image.Point {
	const neutrons, protons = 93, 97
	return image.Pt(across(r, neutrons), up(r, protons))
}

// axes draws a chart's two axes with their figures.
func (s *sheet) axes(r image.Rectangle) {
	const (
		step, wide                   = 20, 3
		figureDown, wordsDown, inset = 36, 70, 12
		half                         = 11 // from a figure's middle to its baseline
		wordX, wordY                 = 20, 30
	)
	for n := 0; n < layout.ChartWide; n += step {
		s.StyledText(strconv.Itoa(n), (across(r, n)+across(r, n+1))/2, r.Max.Y+figureDown, atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for z := 0; z < layout.ChartTall; z += step {
		s.StyledText(strconv.Itoa(z), r.Min.X-inset, (up(r, z)+up(r, z+1))/2+half, atlas.LeastPx, canvas.Sans, theme.Black, canvas.End)
	}
	s.Fill(image.Rect(r.Min.X-wide, r.Min.Y, r.Min.X, r.Max.Y+wide), theme.Black)
	s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+wide), theme.Black)
	s.StyledText("neutrons →", r.Max.X, r.Max.Y+wordsDown, atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	s.StyledText("↑ protons", r.Min.X+wordX, r.Min.Y+wordY, atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
}

// Region draws the part of the chart near enough to read with the nuclide chosen
// beside it (FR-041, FR-042).
func (p *Painter) Region(h worded.Head, of application.RegionPage) atlas.Drawn {
	const nameDown, lifeDown, inside = 54, 100, 2
	s, at := p.head(h), p.g.Region
	place := func(z, n int) image.Rectangle {
		return at.Cell(n-of.LeastN, application.RegionTall-1-(z-of.LeastZ))
	}
	for _, q := range of.Squares {
		r, col := place(q.Z, q.N), theme.Life(q.Band)
		ink, mid := shared.On(col), r.Min.X+r.Dx()/2
		s.Box(r, col)
		for _, w := range []struct {
			words    string
			down, px int
			st       canvas.Style
		}{{q.Name, nameDown, atlas.KeyPx, canvas.SansBold}, {q.Life, lifeDown, atlas.LeastPx, canvas.Sans}} {
			px := s.Fitting(w.words, r.Dx()-inside, w.st, w.px, atlas.LeastPx)
			if s.WidthOf(w.words, px, w.st) > r.Dx()-inside {
				s.Cut = append(s.Cut, w.words)
			}
			s.Say(w.words, image.Pt(mid, r.Min.Y+w.down), px, w.st, ink, canvas.Middle)
		}
		s.Spot(r, Ring, q.Z*apart+q.N)
	}
	s.Ringed(place(of.Z, of.N))
	s.Outline(at.Cell(0, 0).Union(at.Cell(application.RegionWide-1, application.RegionTall-1)), screens.ButtonEdge, theme.Black)
	s.sides(at, of)
	s.chosen(at, of)
	s.bands(at)
	for i, live := range []bool{of.Ways.Up, of.Ways.Down} {
		s.vertical([]image.Rectangle{at.Up, at.Down}[i], i == 0, live, i)
	}
	const left, right = 2, 3
	s.Arrow(at.Left, -1, of.Ways.Left, Shift, left)
	s.Arrow(at.Right, 1, of.Ways.Right, Shift, right)
	return s.Finish(h)
}

// vertical draws an arrow that points up or down.
func (s *sheet) vertical(r image.Rectangle, upward, live bool, at int) {
	const long, half = 0.26, 0.33 // of the shorter side
	col := theme.Black
	if !live {
		col = theme.Idle
	}
	s.Panel(r, 0, screens.ButtonEdge, theme.White, col)
	x, y, side := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2), float64(min(r.Dx(), r.Dy()))
	tip := long * side
	if upward {
		tip = -tip
	}
	s.Polygon([][2]float64{{x, y + tip}, {x - half*side, y - tip}, {x + half*side, y - tip}}, col)
	if live {
		s.Spot(r, Shift, at)
	}
}

// sides draws the counts of neutrons under the region and of protons beside it,
// those of the nuclide chosen in bold.
func (s *sheet) sides(at layout.Region, of application.RegionPage) {
	const down, wordsDown, beside, half = 40, 84, 14, 12
	style := func(on bool) canvas.Style {
		if on {
			return canvas.SansBold
		}
		return canvas.Sans
	}
	last := at.Cell(0, application.RegionTall-1)
	for i := range application.RegionWide {
		r := at.Cell(i, application.RegionTall-1)
		s.StyledText(strconv.Itoa(of.LeastN+i), r.Min.X+r.Dx()/2, r.Max.Y+down, atlas.AxisPx, style(of.LeastN+i == of.N), theme.Black, canvas.Middle)
	}
	for i := range application.RegionTall {
		r, z := at.Cell(0, i), of.LeastZ+application.RegionTall-1-i
		s.StyledText(strconv.Itoa(z), r.Min.X-beside, r.Min.Y+r.Dy()/2+half, atlas.AxisPx, style(z == of.Z), theme.Black, canvas.End)
	}
	s.StyledText("↑ protons, → neutrons", at.Corner.X, last.Max.Y+wordsDown, atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
}

// chosen draws the nuclide chosen with what can be done.
func (s *sheet) chosen(at layout.Region, of application.RegionPage) {
	s.Shrunk(of.Name, image.Pt(at.Chosen.X, at.Chosen.TitleY), at.Chosen.Room, canvas.SansBold, canvas.Start, atlas.TitlePx, atlas.LongPx)
	s.Shrunk(of.Made, image.Pt(at.Chosen.X, at.MadeY), at.Chosen.Room, canvas.Sans, canvas.Start, atlas.LabelPx, atlas.AxisPx)
	s.Rows(of.Rows, at.Chosen, at.RowsY, at.RowStep, at.About.Min.Y, at.RowPx)
	s.Press(at.About, OpenNuclide, 0, "All about it")
	s.Press(at.Whole, Whole, 0, "Whole chart")
}

// bands draws the short key of half-lives.
func (s *sheet) bands(at layout.Region) {
	const side, up, words, apart, step, edge = 34, 30, 44, 30, 52, 3
	x, y := at.Key.X, at.Key.Y
	for band := range nuclides.BandCount {
		said := application.BandWords[band].Short
		wide := words + s.StyledWidth(said, atlas.AppNamePx, canvas.Sans)
		if x+wide > at.KeyTo {
			x, y = at.Key.X, y+step
		}
		s.Panel(screens.Rect(x, y-up, side, side), 0, edge, theme.Life(band), theme.Black)
		s.StyledText(said, x+words, y, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Start)
		x += wide + apart
	}
}
