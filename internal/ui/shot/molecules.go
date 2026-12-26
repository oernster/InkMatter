package shot

import (
	"slices"

	"inkmatter/internal/application"
	domain "inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/paint"
)

// molecules draws molecules.
func molecules(add adds, p *paint.Painter, d *application.Desk) {
	const later = 5 // a page of the list with none of the first
	d.Show(application.Molecules)
	list := func(name string, page int) {
		add(name, p.Molecules(d.Head(), d.TheMolecules(), d.MoleculesLeaf, page))
	}
	list("molecules", 0)
	list("molecules-later", later)
	d.MoleculesByFamily()
	title, all := d.TheMoleculeFamilies()
	add("molecules-families", p.MoleculesBy(d.Head(), title, all))
	d.OpenMolecules(domain.Pigments)
	list("molecules-pigments", 0)
	d.OpenMolecules(domain.Every)
	one := func(name, key string) {
		d.OpenMolecule(slices.IndexFunc(d.Molecules.All, func(m domain.Molecule) bool { return m.Key == key }))
		add(name, p.Molecule(d.Head(), d.TheMolecule(), ""))
	}
	one("molecule-undrawn", "lycopene")
	one("molecule-water", "water")
	one("molecule-penicillin", "penicillin-g")
	one("molecule", "caffeine")
	d.TurnMolecule()
	add("molecule-side", p.Molecule(d.Head(), d.TheMolecule(), ""))
	d.MoleculeFigures()
	add("molecule-figures", p.Figures(d.Head(), d.TheMoleculeSheet(), 0, ""))
}
