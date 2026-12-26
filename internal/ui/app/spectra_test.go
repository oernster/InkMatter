package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn {
	return p.Said(p.Painter.Spectra(h, of), "spectra %d/%d from %s", of.Page, of.Pages, of.Rows[0].Name)
}

func (p drawn) Spectrum(h worded.Head, of application.SpectrumPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Spectrum(h, of, says), "spectrum %s, %s%s", of.Name, of.Place, says)
}

func (p drawn) SpectrumLines(h worded.Head, of application.LinesPage, says string) atlas.Drawn {
	return p.Said(p.Painter.SpectrumLines(h, of, says), "lines %s %d/%d", of.Name, of.Page, of.Pages)
}

func (p drawn) SpectraMatches(h worded.Head, of application.MatchPage) atlas.Drawn {
	first := ""
	if len(of.Rows) > 0 {
		first = of.Rows[0].Name
	}
	return p.Said(p.Painter.SpectraMatches(h, of), "match %q %d/%d: %s %s", of.Typed, of.Page, of.Pages, first, of.None)
}

// FR-140 and FR-141: the list turned and put in order, an element opened, the next
// one, every line of it and a colour jumped to; back leads to the page it was on.
func TestTheSpectra(t *testing.T) {
	t.Parallel()
	const calcium = 20
	r := opened(t, application.Spectra)
	r.Does(atlas.Turn, 1)
	r.Sees("spectra 1/10 from Aluminium")
	r.Does(paint.OpenSpectrum, calcium)
	r.Sees("spectrum Calcium, 20 of 118")
	r.Does(atlas.Move, 1)
	r.Sees("spectrum Scandium")
	r.Does(atlas.Move, -1)
	r.Sees("spectrum Calcium")
	r.Does(paint.EveryLine, 0)
	r.Sees("lines Calcium 0/")
	r.Does(atlas.Turn, 1)
	r.Sees("lines Calcium 1/")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("lines Calcium 1/")
	r.Does(paint.OpenSpectrum, 0)
	r.Sees("spectrum Calcium")
}

// The list goes by name and back by number, each from its first page.
func TestTheSpectraInOrder(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.Does(atlas.Turn, 1)
	r.Sees("spectra 1/10")
	r.Does(paint.SortSpectra, 0)
	r.Sees("spectra 0/10 from Actinium")
	r.Does(paint.SortSpectra, 0)
	r.Sees("spectra 0/10 from Hydrogen")
}

// FR-143 and FR-144: a wavelength typed names whose line it may be; the element
// opens from there.
func TestMatchingALine(t *testing.T) {
	t.Parallel()
	const sodium = 11
	board := layout.Portrait.Spectra.Match.Keys(false)
	r := opened(t, application.Spectra)
	r.Does(paint.MatchALine, 0)
	r.Sees(`match "" 0/1:`)
	types := func(typed, then string) {
		for i, l := range typed {
			r.Press(paint.WaveKey, board, string(l), keys.Typing)
			if i < len(typed)-1 {
				r.Sees("match")
			}
		}
		r.Sees(then)
	}
	types("589.0", `match "589.0" 0/4: Sodium`)
	r.Does(atlas.Turn, 1)
	r.Sees(`match "589.0" 1/4`)
	r.Press(paint.WaveKey, board, "", keys.Delete)
	r.Sees(`match "589." 0/`)
	r.Does(paint.ClearWave, 0)
	r.Sees(`match "" 0/1:`)
	types("1150", `match "1150" 0/1: Lanthanum No line is held`)
	r.Does(paint.ClearWave, 0)
	r.Sees(`match ""`)
	types("589", `match "589"`)
	r.Does(paint.OpenSpectrum, sodium)
	r.Sees("spectrum Sodium")
}
