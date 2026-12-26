package app

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Spectra(h application.Head, of application.SpectraPage) paint.Drawn {
	return p.said(p.Painter.Spectra(h, of), "spectra %d/%d from %s", of.Page, of.Pages, of.Rows[0].Name)
}

func (p drawn) Spectrum(h application.Head, of application.SpectrumPage, says string) paint.Drawn {
	return p.said(p.Painter.Spectrum(h, of, says), "spectrum %s, %s%s", of.Name, of.Place, says)
}

func (p drawn) SpectrumLines(h application.Head, of application.LinesPage, says string) paint.Drawn {
	return p.said(p.Painter.SpectrumLines(h, of, says), "lines %s %d/%d", of.Name, of.Page, of.Pages)
}

func (p drawn) SpectraMatches(h application.Head, of application.MatchPage) paint.Drawn {
	first := ""
	if len(of.Rows) > 0 {
		first = of.Rows[0].Name
	}
	return p.said(p.Painter.SpectraMatches(h, of), "match %q %d/%d: %s %s", of.Typed, of.Page, of.Pages, first, of.None)
}

// FR-140 and FR-141: the list turned and put in order, an element opened, the next
// one, every line of it and a colour jumped to; back leads to the page it was on.
func TestTheSpectra(t *testing.T) {
	t.Parallel()
	const calcium = 20
	r := opened(t, application.Spectra)
	r.does(paint.Turn, 1)
	r.sees("spectra 1/10 from Aluminium")
	r.does(paint.OpenSpectrum, calcium)
	r.sees("spectrum Calcium, 20 of 118")
	r.does(paint.Move, 1)
	r.sees("spectrum Scandium")
	r.does(paint.Move, -1)
	r.sees("spectrum Calcium")
	r.does(paint.EveryLine, 0)
	r.sees("lines Calcium 0/")
	r.does(paint.Turn, 1)
	r.sees("lines Calcium 1/")
	r.screen.Turn(t, surface.Landscape)
	r.sees("lines Calcium 1/")
	r.does(paint.OpenSpectrum, 0)
	r.sees("spectrum Calcium")
}

// The list goes by name and back by number, each from its first page.
func TestTheSpectraInOrder(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectra)
	r.does(paint.Turn, 1)
	r.sees("spectra 1/10")
	r.does(paint.SortSpectra, 0)
	r.sees("spectra 0/10 from Actinium")
	r.does(paint.SortSpectra, 0)
	r.sees("spectra 0/10 from Hydrogen")
}

// FR-143 and FR-144: a wavelength typed names whose line it may be; the element
// opens from there.
func TestMatchingALine(t *testing.T) {
	t.Parallel()
	const sodium = 11
	board := layout.Portrait.Spectra.Match.Keys(false)
	r := opened(t, application.Spectra)
	r.does(paint.MatchALine, 0)
	r.sees(`match "" 0/1:`)
	types := func(typed, then string) {
		for i, l := range typed {
			r.press(paint.WaveKey, board, string(l), keys.Typing)
			if i < len(typed)-1 {
				r.sees("match")
			}
		}
		r.sees(then)
	}
	types("589.0", `match "589.0" 0/4: Sodium`)
	r.does(paint.Turn, 1)
	r.sees(`match "589.0" 1/4`)
	r.press(paint.WaveKey, board, "", keys.Delete)
	r.sees(`match "589." 0/`)
	r.does(paint.ClearWave, 0)
	r.sees(`match "" 0/1:`)
	types("1150", `match "1150" 0/1: Lanthanum No line is held`)
	r.does(paint.ClearWave, 0)
	r.sees(`match ""`)
	types("589", `match "589"`)
	r.does(paint.OpenSpectrum, sodium)
	r.sees("spectrum Sodium")
}
