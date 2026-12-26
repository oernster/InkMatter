package shot

import (
	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// spectra draws the strips, the lines of calcium, hydrogen and cerium, every one of iron's and
// two wavelengths matched: one near sodium's and one near nothing.
func spectra(add adds, p *paint.Painter, d *application.Desk) {
	const calcium, hydrogen, iron, cerium = 20, 1, 26, 58
	at := p.Geometry().Spectra
	one := func(name string, z int) {
		d.OpenSpectrum(z)
		add(name, p.Spectrum(d.Head(), d.TheSpectrum(at.LineRows*len(at.Lines)), ""))
	}
	d.Show(application.Spectra)
	add("spectra", p.Spectra(d.Head(), d.TheSpectra(0)))
	one("spectrum", calcium)
	one("spectrum-hydrogen", hydrogen)
	one("spectrum-crowded", cerium)
	d.OpenSpectrum(iron)
	d.EveryLineOf()
	add("spectrum-lines", p.SpectrumLines(d.Head(), d.TheLines(0), ""))
	match := func(name, typed string) {
		d.MatchALine()
		d.ClearWave()
		for _, l := range typed {
			d.TypeWave(string(l), false)
		}
		add(name, p.SpectraMatches(d.Head(), d.TheMatches(0)))
	}
	match("spectra-match", "589.0")
	match("spectra-match-none", "1150")
}
