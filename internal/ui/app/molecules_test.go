package app

import (
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

func (p drawn) Molecules(h application.Head, of application.MoleculesPage, leafOf func([]int) ([]application.MoleculeDrawn, []application.AtomKind), page int) paint.Drawn {
	return p.said(p.Painter.Molecules(h, of, leafOf, page), "molecules: %s, page %d", of.Title, page)
}

func (p drawn) MoleculesBy(h application.Head, title string, of []application.MoleculeFamily) paint.Drawn {
	return p.said(p.Painter.MoleculesBy(h, title, of), "families of %d: %s", len(of), title)
}

func (p drawn) Molecule(h application.Head, of application.MoleculePage, says string) paint.Drawn {
	return p.said(p.Painter.Molecule(h, of, says), "molecule %s, its last atom at %.0f: %s", of.Name, last(of), says)
}

// last is where the last atom of a molecule stands, the middle for no shape.
func last(of application.MoleculePage) materials.Point {
	if len(of.Model.Balls) == 0 {
		return materials.Point{}
	}
	return of.Model.Balls[len(of.Model.Balls)-1].At
}

// FR-190 to FR-193: the list paged, a family chosen, one molecule opened, turned and
// its figures read.
func TestTheMolecules(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Molecules)
	r.does(paint.Turn, 1)
	r.sees("molecules: Molecules to know, page 1")
	r.does(paint.MoleculeFamilies, 0)
	r.sees("families of 14")
	r.does(paint.OpenMolecules, int(molecules.Hydrocarbons))
	r.sees("molecules: Hydrocarbons, page")
	of := testkit.Sources().Molecules
	at := of.Of(molecules.Hydrocarbons)
	one, two := of.All[at[0]].Name, of.All[at[1]].Name
	r.does(paint.OpenMolecule, at[0])
	was := r.sees("molecule " + one)
	r.does(paint.TurnMolecule, 0)
	if now := r.sees("molecule " + one); now == was {
		t.Errorf("another view is the same one: %v", now)
	}
	r.does(paint.Move, 1)
	r.sees("molecule " + two)
	r.does(paint.MoleculeFigures, 0)
	r.sees("sheet " + two)
	r.does(paint.OpenMolecule, at[1])
	r.sees("molecule " + two)
	r.does(paint.Go, layout.NavFirst)
	r.sees("molecules: Hydrocarbons, page")
}
