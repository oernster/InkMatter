package paint

import (
	"image"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/spectra"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of spectra asks for.
const (
	OpenSpectrum atlas.Act = SpectraActs + iota // the element
	EveryLine                                   // all that are held of the one showing
	MatchALine                                  // the page a wavelength is typed on
	SortSpectra                                 // by name, else by atomic number
	WaveKey                                     // the key's place
	ClearWave
)

const (
	// thinList and thinPage are how wide the faintest line is on a strip of the list
	// and of a page; the brightest is lineSwell wider. Where such lines would cover
	// half of a strip they are as thin as thinCrowd, the brightest crowdSwell wider.
	thinList, thinPage    = 5, 6
	lineSwell             = 6
	thinCrowd, crowdSwell = 2, 2
	rulerEach             = 50 // nm from one mark of a scale to the next
)

// spectralStrip draws lines on black over r.
func (s *sheet) spectralStrip(r image.Rectangle, of []application.StripLine, thin int) {
	s.Fill(r, theme.Dark)
	swell := float64(lineSwell)
	if crowded(len(of), thin, r) {
		thin, swell = thinCrowd, crowdSwell
	}
	for _, l := range of {
		w := thin + int(swell*l.Strength)
		x := r.Min.X + int(l.Across*float64(r.Dx())) - w/2
		s.Fill(image.Rect(x, r.Min.Y, x+w, r.Max.Y).Intersect(r), theme.Hue(l.Hue))
	}
}

// crowded reports whether n marks so wide would cover half of r.
func crowded(n, wide int, r image.Rectangle) bool { return 2*n*wide > r.Dx() }

// nanometres draws the marks of a scale of wavelengths under r from y, the unit after each
// figure or once before them all.
func (s *sheet) nanometres(r image.Rectangle, y int, each bool) {
	const long, thick, down, before, first = 12, 3, 48, 16, 400
	unit := ""
	if each {
		unit = " nm"
	} else {
		s.StyledText("nm", r.Min.X-before, y+down, atlas.AppNamePx, canvas.Sans, theme.Black, canvas.End)
	}
	for at := first; at <= spectra.Longest; at += rulerEach {
		x := r.Min.X + int(application.AcrossSpectrum(float64(at))*float64(r.Dx()))
		tick, words, a := x, x, canvas.Middle
		if at == spectra.Longest { // at the very edge
			tick, a = x-thick, canvas.End
		}
		s.Fill(image.Rect(tick, y, tick+thick, y+long), theme.Black)
		s.StyledText(strconv.Itoa(at)+unit, words, y+down, atlas.AppNamePx, canvas.Sans, theme.Black, a)
	}
}

// Spectra draws a page of the strips of every element (FR-140).
func (p *Painter) Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn {
	const between, up, down = 4, 14, 10 // two strips; a name's baseline under a row's middle
	s, at := p.head(h), p.g.Spectra
	s.titledBeside(at.Title, application.SpectraTitle, application.SpectraAir, atlas.ReadPx, atlas.KeyPx)
	for i, r := range of.Rows {
		box := at.Rows[i]
		mid := box.Min.Y + box.Dy()/2
		s.Shrunk(r.Name, image.Pt(box.Min.X, mid+up), at.Names-between, canvas.SansBold, canvas.Start, atlas.LabelPx, atlas.AxisPx)
		strip := image.Rect(box.Min.X+at.Names, box.Min.Y+between, box.Max.X, box.Max.Y-between)
		switch {
		case len(r.Of) > 0:
			s.spectralStrip(strip, r.Of, thinList)
		case r.Held:
			s.spectralStrip(strip, nil, thinList)
			s.StyledText(application.NoneSeen, strip.Min.X+strip.Dx()/2, mid+down, atlas.AxisPx, canvas.Sans, theme.White, canvas.Middle)
		default:
			s.Panel(strip, 0, 2, theme.White, theme.Line)
			s.StyledText(application.NoLines, strip.Min.X+strip.Dx()/2, mid+down, atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
		}
		s.Spot(box, OpenSpectrum, r.Z)
	}
	scale := at.Rows[0]
	scale.Min.X += at.Names
	s.nanometres(scale, at.Ruler, false)
	buttons := s.Pager(of.Page, of.Pages)
	s.Press(buttons[0], MatchALine, 0, application.MatchTitle)
	if of.ByName {
		s.Press(buttons[1], SortSpectra, 0, "By number")
	} else {
		s.Press(buttons[1], SortSpectra, 0, "By name")
	}
	return s.Finish(h)
}

// titledBeside draws a title with a smaller line at the end of its room.
func (s *sheet) titledBeside(c atlas.Column, title, words string, px, small int) {
	const between = 40
	room := c.Room - s.WidthOf(words, small, canvas.Sans) - between
	s.Shrunk(title, image.Pt(c.X, c.TitleY), room, canvas.SansBold, canvas.Start, px, atlas.KeyPx)
	s.Say(words, image.Pt(c.X+c.Room, c.TitleY), small, canvas.Sans, theme.Black, canvas.End)
}

// Spectrum draws one element's lines (FR-141). says is what came of asking for its
// article, empty for nothing.
func (p *Painter) Spectrum(h worded.Head, of application.SpectrumPage, says string) atlas.Drawn {
	const noneLines, noneDown = 4, 90
	s, at := p.head(h), p.g.Spectra
	s.titledBeside(at.Name, of.Name, of.Symbol, atlas.TitlePx, atlas.TilePx)
	if of.None == "" {
		s.spectralParts(at, of)
	} else {
		s.Passage(of.None, image.Pt(at.Name.X, at.Name.TitleY+noneDown), at.Name.Room, noneLines)
	}
	buttons := s.Stepping(of.Place, atlas.Move, of.Earlier, of.Later, -1, 1)
	if of.None == "" {
		s.Press(buttons[0], EveryLine, 0, "Every line")
	} else {
		s.Press(buttons[0], MatchALine, 0, application.MatchTitle)
	}
	s.ReadIt(buttons[1], says)
	return s.Finish(h)
}

func (s *sheet) spectralParts(at layout.Spectra, of application.SpectrumPage) {
	const rung, bar, least, axis, noteDown = 2, 8, 8, 3, 6
	s.spectralStrip(at.Strip, of.Strip, thinPage)
	r := at.Chart
	if of.Steps > 0 {
		s.Label(of.Scale, image.Pt(r.Max.X, at.ScaleY), r.Dx(), atlas.AppNamePx, canvas.Sans, canvas.End)
	} else {
		s.Label(of.Scale, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), r.Dx(), atlas.SmallPx, canvas.Sans, canvas.Middle)
	}
	for i := range of.Steps {
		y := r.Max.Y - (i+1)*r.Dy()/of.Steps
		s.Fill(image.Rect(r.Min.X, y, r.Max.X, y+rung), theme.Rung)
	}
	for _, b := range of.Bars {
		x := r.Min.X + int(b.Across*float64(r.Dx())) - bar/2
		up := max(least, int(b.Up*float64(r.Dy())))
		box := image.Rect(x, r.Max.Y-up, x+bar, r.Max.Y).Intersect(r)
		if crowded(len(of.Bars), bar, r) { // their edges would hide them
			s.Fill(box, theme.Hue(b.Hue))
		} else {
			s.Box(box, theme.Hue(b.Hue))
		}
	}
	s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+axis), theme.Black)
	s.nanometres(r, r.Max.Y, true)
	for _, b := range spectra.Bands() {
		from, to := application.AcrossSpectrum(b.From), application.AcrossSpectrum(b.To)
		wide := float64(at.Hues.Dx())
		s.Fill(image.Rect(at.Hues.Min.X+int(from*wide), at.Hues.Min.Y, at.Hues.Min.X+int(to*wide), at.Hues.Max.Y), theme.Hue(b.Hue))
	}
	s.titledBeside(at.Heading, of.Title, of.Unit, atlas.SmallPx, atlas.AppNamePx)
	for i, l := range of.Lines {
		s.spectrumLine(at.Lines[i/at.LineRows], i%at.LineRows, layout.LineStep, l)
	}
	if at.Words.Room > 0 {
		s.Passage(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, at.WordLines)
		s.Note(of.Note, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, at.NoteLines, atlas.LeastPx+noteDown)
		return
	}
	s.Shrunk(of.Short, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.LeastPx)
}

// spectrumLine draws a line in figures, the row of so many down a column.
func (s *sheet) spectrumLine(c atlas.Column, row, step int, l application.StatedLine) {
	const swatch, toWords, toNote, between, baseUp, ruleUp = 40, 56, 16, 12, 20, 2
	y := c.TitleY + (row+1)*step
	base := y - (step-swatch)/2 - baseUp/2
	s.Panel(screens.Rect(c.X, y-(step+swatch)/2, swatch, swatch), 0, screens.ButtonEdge, theme.Hue(l.Hue), theme.Black)
	px := atlas.SmallPx
	if !strings.ContainsAny(l.Value, "0123456789") { // words are longer than any figure
		px = atlas.AppNamePx
	}
	value := s.WidthOf(l.Value, px, canvas.Sans)
	room := c.Room - toWords - value - between
	if l.Note != "" {
		room -= toNote + s.WidthOf(l.Note, atlas.LeastPx, canvas.Sans)
	}
	end := s.Shrunk(l.At, image.Pt(c.X+toWords, base), room, canvas.SansBold, canvas.Start, atlas.SmallPx, atlas.AxisPx)
	if l.Note != "" {
		s.Shrunk(l.Note, image.Pt(end+toNote, base), c.X+c.Room-value-between-end-toNote, canvas.Sans, canvas.Start, atlas.AppNamePx, atlas.LeastPx)
	}
	s.Say(l.Value, image.Pt(c.X+c.Room, base), px, canvas.Sans, theme.Black, canvas.End)
	s.Fill(image.Rect(c.X, y-ruleUp, c.X+c.Room, y), theme.Line)
}

// SpectrumLines draws a page of every line held of an element (FR-141).
func (p *Painter) SpectrumLines(h worded.Head, of application.LinesPage, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Spectra
	s.titledBeside(at.Name, of.Name, of.Symbol, atlas.TitlePx, atlas.TilePx)
	s.Shrunk(of.Under, image.Pt(at.Name.X, at.UnderY), at.Name.Room, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.LeastPx)
	for i, j := range of.Hues {
		s.toHue(at.Jumps[i], j)
	}
	for i, l := range of.Lines {
		s.spectrumLine(at.Every[i/at.EveryRows], i%at.EveryRows, at.EveryStep, l)
	}
	buttons := s.Pager(of.Page, of.Pages)
	s.Press(buttons[0], OpenSpectrum, 0, "Its spectrum")
	s.ReadIt(buttons[1], says)
	return s.Finish(h)
}

// toHue draws the button to where a colour starts, with a thick edge where that is on
// the page.
func (s *sheet) toHue(r image.Rectangle, j application.HuePage) {
	const thick, inside = 10, 12
	edge := float64(screens.ButtonEdge)
	if j.On {
		edge = thick
	}
	col := theme.Hue(j.Hue)
	s.Panel(r, 0, edge, col, theme.Black)
	px := s.Fitting(j.Name, r.Dx()-inside-inside, canvas.SansBold, atlas.AxisPx, atlas.LeastPx)
	if s.WidthOf(j.Name, px, canvas.SansBold) > r.Dx()-inside {
		s.Cut = append(s.Cut, j.Name)
	}
	s.StyledText(j.Name, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px), px, canvas.SansBold, shared.On(col), canvas.Middle)
	s.Spot(r, atlas.Turn, j.Page)
}

// SpectraMatches draws the page a wavelength is typed on with what it may be of (FR-143,
// FR-144).
func (p *Painter) SpectraMatches(h worded.Head, of application.MatchPage) atlas.Drawn {
	const typedPx, unitPx, side, unitDown, noneLines, noneRow = 84, 72, 34, 100, 3, 1
	s, at := p.head(h), p.g.Spectra
	m := at.Match
	s.Shrunk(of.Title, image.Pt(m.Title.X, m.Title.TitleY), m.Title.Room, canvas.SansBold, canvas.Start, atlas.NamePx, atlas.LongPx)
	keys.Typed(s.Canvas, m.Typed, of.Typed, typedPx)
	s.StyledText(of.Unit, m.Typed.Max.X-side, m.Typed.Min.Y+unitDown, unitPx, canvas.Sans, theme.Black, canvas.End)
	s.Shrunk(of.Range, image.Pt(m.Title.X, m.RangeY), m.Title.Room, canvas.Sans, canvas.Start, atlas.FigurePx, atlas.LongPx)
	board := m.Keys(false)
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.Spot(k.Box, WaveKey, i)
	}
	first := 0
	if of.None != "" {
		s.Warn(of.None, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, noneLines)
		first = noneRow
	} else {
		s.Shrunk(of.Says, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, canvas.SansBold, canvas.Start, atlas.FigurePx, atlas.SmallPx)
	}
	for i, r := range of.Rows {
		s.waveMatch(at.Found[first+i], r)
	}
	buttons := s.Pager(of.Page, of.Pages)
	s.Press(buttons[0].Union(buttons[1]), ClearWave, 0, "Type another")
	return s.Finish(h)
}

// waveMatch draws an element with a line near: its name over the line, how far off that is
// at the end.
func (s *sheet) waveMatch(r image.Rectangle, m application.MatchRow) {
	const nameDown, underDown, swatch, toWords, between = 50, 94, 56, 78, 20
	s.Panel(screens.Rect(r.Min.X, r.Min.Y+(r.Dy()-swatch)/2, swatch, swatch), 0, screens.ButtonEdge, theme.Hue(m.Hue), theme.Black)
	x, off := r.Min.X+toWords, s.WidthOf(m.Off, atlas.LabelPx, canvas.Sans)
	s.Shrunk(m.Name, image.Pt(x, r.Min.Y+nameDown), r.Max.X-x-off-between, canvas.SansBold, canvas.Start, atlas.FigurePx, atlas.LongPx)
	s.Say(m.Off, image.Pt(r.Max.X, r.Min.Y+nameDown), atlas.LabelPx, canvas.Sans, theme.Black, canvas.End)
	s.Shrunk(m.At, image.Pt(x, r.Min.Y+underDown), r.Max.X-x, canvas.Sans, canvas.Start, atlas.SmallPx, atlas.LeastPx)
	s.Fill(image.Rect(r.Min.X, r.Max.Y-2, r.Max.X, r.Max.Y), theme.Line)
	s.Spot(r, OpenSpectrum, m.Z)
}

// spectraTile draws a few strips one over another.
func (s *sheet) spectraTile(r image.Rectangle, of application.SpectraTile) {
	const apart = 12
	for i, strip := range of.Strips {
		top, foot := r.Min.Y+i*r.Dy()/len(of.Strips), r.Min.Y+(i+1)*r.Dy()/len(of.Strips)
		s.spectralStrip(image.Rect(r.Min.X, top+apart/2, r.Max.X, foot-apart/2), strip, thinPage)
	}
}
