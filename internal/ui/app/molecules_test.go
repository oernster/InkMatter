package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

func (p drawn) Molecules(h worded.Head, of application.MoleculesPage, leafOf func([]int) ([]application.MoleculeDrawn, []application.AtomKind), page int) atlas.Drawn {
	return p.Said(p.Painter.Molecules(h, of, leafOf, page), "molecules: %s, page %d", of.Title, page)
}

func (p drawn) MoleculesBy(h worded.Head, title string, of []application.MoleculeFamily) atlas.Drawn {
	return p.Said(p.Painter.MoleculesBy(h, title, of), "families of %d: %s", len(of), title)
}

func (p drawn) Molecule(h worded.Head, of application.MoleculePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Molecule(h, of, says), "molecule %s, its last atom at %.0f: %s", of.Name, last(of), says)
}

// last is where the last atom of a molecule stands, the middle for no shape.
func last(of application.MoleculePage) solid.Point {
	if len(of.Model.Balls) == 0 {
		return solid.Point{}
	}
	return of.Model.Balls[len(of.Model.Balls)-1].At
}

// FR-190 to FR-193: the list paged, a family chosen, one molecule opened, turned and
// its figures read.
func TestTheMolecules(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Molecules)
	r.Does(atlas.Turn, 1)
	r.Sees("molecules: Molecules to know, page 1")
	r.Does(paint.MoleculeFamilies, 0)
	r.Sees("families of 14")
	r.Does(paint.OpenMolecules, int(molecules.Hydrocarbons))
	r.Sees("molecules: Hydrocarbons, page")
	of := testkit.Sources().Molecules
	at := of.Of(molecules.Hydrocarbons)
	one, two := of.All[at[0]].Name, of.All[at[1]].Name
	r.Does(paint.OpenMolecule, at[0])
	was := r.Sees("molecule " + one)
	r.Does(paint.TurnMolecule, 0)
	if now := r.Sees("molecule " + one); now == was {
		t.Errorf("another view is the same one: %v", now)
	}
	r.Does(atlas.Move, 1)
	r.Sees("molecule " + two)
	r.Does(paint.MoleculeFigures, 0)
	r.Sees("sheet " + two)
	r.Does(paint.OpenMolecule, at[1])
	r.Sees("molecule " + two)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("molecules: Hydrocarbons, page")
}
