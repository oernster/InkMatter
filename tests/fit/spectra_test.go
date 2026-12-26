package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
)

// FR-140: every page of the list, by number and by name.
func TestTheListOfSpectraFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Spectra)
		for range 2 {
			r.EachPage("spectra", func(page int) atlas.Drawn { return r.p.Spectra(r.Head(), r.TheSpectra(page)) })
			r.SortSpectra()
		}
	})
}

// FR-141 and FR-142: every element's lines, the brightest and all of them.
func TestEverySpectrumFits(t *testing.T) {
	const parts = 6
	shared(t, parts, func(r rig, part int) {
		at := r.p.Geometry().Spectra
		for z := 1 + part; z <= elements.Count; z += parts {
			r.OpenSpectrum(z)
			of := r.TheSpectrum(at.LineRows * len(at.Lines))
			r.Letters(of.Name, of.Symbol+of.Title+of.Scale+of.Unit+of.Words+of.Note+of.Short+of.None)
			for _, l := range of.Lines {
				r.Letters(of.Name, l.At+l.Note+l.Value)
			}
			r.Fits(of.Name, r.p.Spectrum(r.Head(), of, says[z%len(says)]))
			if of.None != "" {
				continue
			}
			r.EveryLineOf()
			r.EachPage("every line of "+of.Name, func(page int) atlas.Drawn {
				return r.p.SpectrumLines(r.Head(), r.TheLines(page), says[page%len(says)])
			})
		}
	})
}

// FR-143 and FR-144: what is near a wavelength, each page of it, with as many
// letters typed as there may be.
func TestTheMatchesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Spectra)
		r.MatchALine()
		for _, typed := range []string{"", "5", "589.0", "589.00001", "400", "850.5", "1150", "999999999", "0.0000001"} {
			r.ClearWave()
			for _, l := range typed {
				r.TypeWave(string(l), false)
			}
			of := r.TheMatches(0)
			r.Letters("matching "+typed, of.Title+of.Range+of.Says+of.None)
			r.EachPage(fmt.Sprintf("near %q", typed), func(page int) atlas.Drawn { return r.p.SpectraMatches(r.Head(), r.TheMatches(page)) })
		}
	})
}
