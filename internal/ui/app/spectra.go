package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// spectraPainter draws the pages of spectra.
type spectraPainter interface {
	Spectra(h worded.Head, of application.SpectraPage) atlas.Drawn
	Spectrum(h worded.Head, of application.SpectrumPage, says string) atlas.Drawn
	SpectrumLines(h worded.Head, of application.LinesPage, says string) atlas.Drawn
	SpectraMatches(h worded.Head, of application.MatchPage) atlas.Drawn
}

func (a *pages) spectra(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Spectra.View {
	case application.OneSpectrum:
		at := p.Geometry().Spectra
		return p.Spectrum(desk.Head(), desk.TheSpectrum(at.LineRows*len(at.Lines)), says)
	case application.EveryLine:
		return p.SpectrumLines(desk.Head(), desk.TheLines(a.view.page), says)
	case application.MatchLine:
		return p.SpectraMatches(desk.Head(), desk.TheMatches(a.view.page))
	}
	return p.Spectra(desk.Head(), desk.TheSpectra(a.view.page))
}

// spectraTap answers a tap on one of them. Each shows its first page.
func (a *pages) spectraTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	switch s.Act {
	case paint.OpenSpectrum:
		z := s.At
		if z == 0 { // back from every line of the one showing
			z = desk.Page().Spectra.Of
		}
		desk.OpenSpectrum(z)
	case paint.EveryLine:
		desk.EveryLineOf()
	case paint.MatchALine:
		desk.MatchALine()
	case paint.SortSpectra:
		desk.SortSpectra()
	case paint.WaveKey:
		k := p.Geometry().Spectra.Match.Keys(false)[s.At]
		desk.TypeWave(k.Types, k.Does == keys.Delete)
	case paint.ClearWave:
		desk.ClearWave()
	}
	a.view = view{}
}
