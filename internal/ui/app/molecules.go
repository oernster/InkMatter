package app

import (
	"image"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/paint"
)

// moleculesPainter draws the pages of molecules.
type moleculesPainter interface {
	Molecules(h application.Head, of application.MoleculesPage, leafOf func([]int) ([]application.MoleculeDrawn, []application.AtomKind), page int) paint.Drawn
	MoleculesBy(h application.Head, title string, of []application.MoleculeFamily) paint.Drawn
	Molecule(h application.Head, of application.MoleculePage, says string) paint.Drawn
}

func (a *App) molecules(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Molecules.View {
	case application.MoleculeFamilies:
		title, all := desk.TheMoleculeFamilies()
		return p.MoleculesBy(desk.Head(), title, all)
	case application.OneMolecule:
		return p.Molecule(desk.Head(), desk.TheMolecule(), a.says())
	case application.AllOfMolecule:
		return p.Sheet(desk.Head(), desk.TheMoleculeSheet(), a.view.page, a.says())
	}
	return p.Molecules(desk.Head(), desk.TheMolecules(), desk.MoleculesLeaf, a.view.page)
}

// moleculesTap answers a tap on one of them.
func (a *App) moleculesTap(s paint.Spot, _ image.Point) {
	desk := a.d.Desk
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
