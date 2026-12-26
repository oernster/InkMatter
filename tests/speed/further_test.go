package speed

import (
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/paint"
)

const (
	cerium    = 58 // the most lines of any element
	diamond   = 0  // the forms of crystals counted over every composition
	kyanite   = 16
	lastWave  = "589.0"
	icePhases = 0
)

// further are the pages of the six subjects of phase 3: every list, with the fullest of each.
func further(d *application.Desk) []page {
	return []page{
		{"superconductors", func() { d.Show(application.Superconductors) }, func(p *paint.Painter) atlas.Drawn {
			of, family := d.TheSuperconductors()
			return p.Superconductors(d.Head(), of, family, 0)
		}},
		{"superconductor-years", func() { d.SuperconductorsByYear() }, func(p *paint.Painter) atlas.Drawn {
			return p.SuperconductorYears(d.Head(), d.TheYears())
		}},
		{"superconductor", func() { d.OpenSuperconductor(0) }, func(p *paint.Painter) atlas.Drawn {
			return p.Superconductor(d.Head(), d.TheSuperconductor(), "")
		}},
		{"spectra", func() { d.Show(application.Spectra) }, func(p *paint.Painter) atlas.Drawn {
			return p.Spectra(d.Head(), d.TheSpectra(0))
		}},
		{"spectrum", func() { d.OpenSpectrum(cerium) }, func(p *paint.Painter) atlas.Drawn {
			at := p.Geometry().Spectra
			return p.Spectrum(d.Head(), d.TheSpectrum(at.LineRows*len(at.Lines)), "")
		}},
		{"spectrum-lines", func() { d.EveryLineOf() }, func(p *paint.Painter) atlas.Drawn {
			return p.SpectrumLines(d.Head(), d.TheLines(0), "")
		}},
		{"match", func() {
			d.MatchALine()
			d.ClearWave()
			for _, l := range lastWave {
				d.TypeWave(string(l), false)
			}
		}, func(p *paint.Painter) atlas.Drawn { return p.SpectraMatches(d.Head(), d.TheMatches(0)) }},
		{"crystals", func() { d.Show(application.Crystals) }, func(p *paint.Painter) atlas.Drawn {
			title, rows := d.TheCrystals()
			return p.Crystals(d.Head(), title, rows)
		}},
		{"forms", func() { d.OpenComposition(diamond) }, func(p *paint.Painter) atlas.Drawn {
			return p.Forms(d.Head(), d.TheForms(), "")
		}},
		{"structures", func() { d.EveryForm() }, func(p *paint.Painter) atlas.Drawn {
			title, all := d.EveryStructure()
			return p.EveryForm(d.Head(), title, all, diamond, 0)
		}},
		{"form", func() { d.OpenForm(kyanite) }, func(p *paint.Painter) atlas.Drawn {
			return p.Form(d.Head(), d.TheForm(), "")
		}},
		{"conductors", func() { d.Show(application.Electromagnetism) }, func(p *paint.Painter) atlas.Drawn {
			return p.Conductors(d.Head(), d.TheScale(), d.Apart(), 0)
		}},
		{"magnets", func() { d.ShowMagnetism(true) }, func(p *paint.Painter) atlas.Drawn {
			return p.Magnets(d.Head(), d.TheScale(), 0)
		}},
		{"ice", func() { d.OpenExtreme(d.Extremes.Of[icePhases].Key) }, func(p *paint.Painter) atlas.Drawn {
			return p.Extremes(d.Head(), d.TheExtreme(), "")
		}},
		{"molecules", func() { d.OpenMolecules(molecules.Every) }, func(p *paint.Painter) atlas.Drawn {
			return p.Molecules(d.Head(), d.TheMolecules(), d.MoleculesLeaf, 0)
		}},
		{"molecule-families", func() { d.MoleculesByFamily() }, func(p *paint.Painter) atlas.Drawn {
			title, all := d.TheMoleculeFamilies()
			return p.MoleculesBy(d.Head(), title, all)
		}},
		{"molecule", func() { d.OpenMolecule(0) }, func(p *paint.Painter) atlas.Drawn {
			return p.Molecule(d.Head(), d.TheMolecule(), "")
		}},
	}
}
