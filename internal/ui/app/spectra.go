package app

import (
	"image"

	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// spectraPainter draws the pages of spectra.
type spectraPainter interface {
	Spectra(h application.Head, of application.SpectraPage) paint.Drawn
	Spectrum(h application.Head, of application.SpectrumPage, says string) paint.Drawn
	SpectrumLines(h application.Head, of application.LinesPage, says string) paint.Drawn
	SpectraMatches(h application.Head, of application.MatchPage) paint.Drawn
}

func (a *App) spectra(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Spectra.View {
	case application.OneSpectrum:
		at := p.Geometry().Spectra
		return p.Spectrum(desk.Head(), desk.TheSpectrum(at.LineRows*len(at.Lines)), a.says())
	case application.EveryLine:
		return p.SpectrumLines(desk.Head(), desk.TheLines(a.view.page), a.says())
	case application.MatchLine:
		return p.SpectraMatches(desk.Head(), desk.TheMatches(a.view.page))
	}
	return p.Spectra(desk.Head(), desk.TheSpectra(a.view.page))
}

// spectraTap answers a tap on one of them. Each shows its first page.
func (a *App) spectraTap(s paint.Spot, _ image.Point) {
	desk := a.d.Desk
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
		k := a.painter().Geometry().Spectra.Match.Keys(false)[s.At]
		desk.TypeWave(k.Types, k.Does == keys.Delete)
	case paint.ClearWave:
		desk.ClearWave()
	}
	a.view = view{}
}
