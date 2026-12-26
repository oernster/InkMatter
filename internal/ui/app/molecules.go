package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/paint"
)

// moleculesPainter draws the pages of molecules.
type moleculesPainter interface {
	Molecules(h worded.Head, of application.MoleculesPage, leafOf func([]int) ([]application.MoleculeDrawn, []application.AtomKind), page int) atlas.Drawn
	MoleculesBy(h worded.Head, title string, of []application.MoleculeFamily) atlas.Drawn
	Molecule(h worded.Head, of application.MoleculePage, says string) atlas.Drawn
}

func (a *pages) molecules(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Molecules.View {
	case application.MoleculeFamilies:
		title, all := desk.TheMoleculeFamilies()
		return p.MoleculesBy(desk.Head(), title, all)
	case application.OneMolecule:
		return p.Molecule(desk.Head(), desk.TheMolecule(), says)
	case application.AllOfMolecule:
		return p.Figures(desk.Head(), desk.TheMoleculeSheet(), a.view.page, says)
	}
	return p.Molecules(desk.Head(), desk.TheMolecules(), desk.MoleculesLeaf, a.view.page)
}

// moleculesTap answers a tap on one of them.
func (a *pages) moleculesTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	a.view = view{}
	switch s.Act {
	case paint.OpenMolecules:
		desk.OpenMolecules(molecules.Family(s.At))
	case paint.MoleculeFamilies:
		desk.MoleculesByFamily()
	case paint.OpenMolecule:
		desk.OpenMolecule(s.At)
	case paint.TurnMolecule:
		desk.TurnMolecule()
	case paint.MoleculeFigures:
		desk.MoleculeFigures()
	}
}
