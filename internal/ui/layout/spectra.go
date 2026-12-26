package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/spectra"
)

// Spectra is where the parts of that subject's pages sit: the list of the strips, one
// element's lines, all of them and the page a wavelength is matched on.
type Spectra struct {
	Title atlas.Column
	Rows  []image.Rectangle // an element's name with its strip
	Names int               // how much of a row the name takes
	Ruler int               // the foot of the last strip, where the scale stands

	Name         atlas.Column
	Strip, Chart image.Rectangle
	ScaleY       int             // what the chart says of itself
	Hues         image.Rectangle // the colours under its scale
	Heading      atlas.Column
	Lines        []atlas.Column // each from its top, which is their TitleY
	LineRows     int
	Words        atlas.Column // Room 0 where there is none for them
	WordLines    int
	Note         atlas.Column
	NoteLines    int

	UnderY    int
	Jumps     []image.Rectangle // to where each colour starts
	Every     []atlas.Column
	EveryRows int
	EveryStep int

	Match Setting // its title, the wavelength, what it may be and the keys
	Says  atlas.Column
	Found []image.Rectangle
}

// LineStep is from one line in figures to the next.
const LineStep = 61

func (g *Geometry) spectra() {
	const (
		title, listTop, name          = 194, 226, 206
		names, toRuler                = 330, 68 // the last from the pager
		stripTop, apart               = 236, 60
		hueTall, hueDown, headingDown = 26, 66, 156 // from the foot of the chart
		tableDown, noteUp             = 180, 32
		under, jumpTop, jumpTall      = 262, 284, 64
		jumpGap, everyGap             = 12, 18
	)
	x, w, foot := atlas.Margin, g.Room(), g.Pager.Earlier.Min.Y
	strip, chart, scale, lineRows := 190, image.Rect(x, 492, x+w, 722), 468, 5
	jumpRows, columns := 1, 4
	match := Setting{Board: rect(x, 520, 1000, foot-520-20)}
	says := atlas.Column{X: x + 1040, Room: w - 1040, TitleY: 560}
	if !g.Wide() {
		x, w = atlas.Side, atlas.SideRoom
		strip, chart, scale, lineRows = 210, image.Rect(x, 520, x+w, 780), 494, 6
		jumpRows, columns = 2, 3
		match.Board = rect(x, 520, w, 560)
		says = atlas.Column{X: x, Room: w, TitleY: 1140}
	}
	s := &g.Spectra
	s.Title, s.Names, s.Ruler = atlas.Column{X: x, Room: w, TitleY: title}, names, foot-toRuler
	s.Rows = atlas.Grid(image.Rect(x, listTop, x+w, s.Ruler), 1, application.SpectraEach, 0)

	s.Name = atlas.Column{X: x, Room: w, TitleY: name}
	s.Strip, s.Chart, s.ScaleY = rect(x, stripTop, w, strip), chart, scale
	s.Hues = rect(x, chart.Max.Y+hueDown, w, hueTall)
	s.Heading = atlas.Column{X: x, Room: w, TitleY: chart.Max.Y + headingDown}
	s.LineRows = lineRows
	s.Lines = spectraSide(x, w, 2, apart, chart.Max.Y+tableDown)
	table := chart.Max.Y + tableDown + lineRows*LineStep
	s.Note, s.NoteLines = atlas.Column{X: x, Room: w, TitleY: foot - noteUp}, 1
	if !g.Wide() {
		const wordsDown, noteFrom = 64, 1738
		s.Words, s.WordLines = atlas.Column{X: x, Room: w, TitleY: table + wordsDown}, 6
		s.Note, s.NoteLines = atlas.Column{X: x, Room: w, TitleY: noteFrom}, 3
	}

	s.UnderY = under
	across := (int(spectra.Hues) + jumpRows - 1) / jumpRows
	jumps := rect(x, jumpTop, w, jumpRows*(jumpTall+jumpGap)-jumpGap)
	s.Jumps = atlas.Grid(jumps, across, jumpRows, jumpGap)[:int(spectra.Hues)]
	top := jumps.Max.Y + everyGap
	s.EveryRows = application.LinesEach / columns
	s.Every = spectraSide(x, w, columns, apart, top)
	s.EveryStep = (g.Figures.Foot - top) / s.EveryRows

	const typedTop, typedTall, range_, saysDown = 256, 150, 470, 22
	match.Title, match.Typed, match.RangeY = atlas.Column{X: x, Room: w, TitleY: 222}, rect(x, typedTop, w, typedTall), range_
	s.Match, s.Says = match, says
	s.Found = atlas.Grid(image.Rect(says.X, says.TitleY+saysDown, says.X+says.Room, foot-saysDown), 1, application.MatchesEach, 0)
}

// spectraSide are n columns side by side from top.
func spectraSide(x, w, n, apart, top int) (out []atlas.Column) {
	each := (w - (n-1)*apart) / n
	for i := range n {
		out = append(out, atlas.Column{X: x + i*(each+apart), Room: each, TitleY: top})
	}
	return out
}
