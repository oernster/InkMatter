package fit

import (
	"image/color"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/theme"
)

// FR-190 to FR-193: every molecule from both sides with its figures, a colour for
// each of its elements and no two of them alike.
func TestTheMoleculesFit(t *testing.T) {
	const parts = 3
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Molecules)
		many := len(r.TheMolecules().Of)
		for i := part; i < many; i += parts {
			r.OpenMolecule(i)
			page := r.TheMolecule()
			r.Letters(page.Name, page.Name+page.Formula+page.Caption+page.Why+page.Note+r.Head().Credit)
			colours := map[color.RGBA]string{}
			for _, a := range page.Key {
				c, ok := theme.Atom(a.Symbol)
				if other := colours[c]; !ok || other != "" {
					r.Errorf("%s: the colour of %s is that of %q", page.Name, a.Symbol, other)
				}
				colours[c] = a.Symbol
			}
			r.Fits(page.Name, r.p.Molecule(r.Head(), page, says[i%len(says)]))
			r.TurnMolecule()
			r.Fits(page.Name+" from its side", r.p.Molecule(r.Head(), r.TheMolecule(), says[(i+1)%len(says)]))
			r.MoleculeFigures()
			r.sheet(r.TheMoleculeSheet())
		}
	})
}

// FR-190: the families and every page of the list of each.
func TestTheMoleculeListsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Molecules)
		title, all := r.TheMoleculeFamilies()
		r.Fits(title, r.p.MoleculesBy(r.Head(), title, all))
		for f := range molecules.Families {
			r.OpenMolecules(f)
			page := r.TheMolecules()
			r.Letters(page.Title, page.Title)
			r.EachPage(page.Title, func(n int) atlas.Drawn { return r.p.Molecules(r.Head(), page, r.MoleculesLeaf, n) })
		}
	})
}
