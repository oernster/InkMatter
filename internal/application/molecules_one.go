package application

import (
	"fmt"
	"slices"
	"strconv"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/molecules"
)

// MoleculePage is one molecule (FR-191 to FR-193).
type MoleculePage struct {
	MoleculeDrawn
	Caption string // of its shape
	Why     string // no shape is drawn
	Key     []AtomKind
	Groups  []atlas.Group
	Note    string // of the structural formula
	Place   string

	Earlier, Later bool
}

const (
	shapeWorked = "Its shape, worked out"
	sideWorked  = "Its shape turned, worked out"
	cornersNote = "The corners of the formula with no letter are carbon; the hydrogen on them is left out."
)

// lacking is why no shape is held, from what PubChem says of the shapes it works
// out.
var lacking = [molecules.Reasons]string{
	molecules.Element:  "PubChem works out no shape for it: its force field has no place for one of its elements.",
	molecules.Flexible: "PubChem works out no shape for it: it turns about too many of its joins.",
	molecules.Unknown:  "PubChem gives no shape for it, so only its formula is drawn.",
}

// TheMolecule is the page of the molecule chosen.
func (d *Desk) TheMolecule() MoleculePage {
	at, m := d.page.Molecules, d.molecule()
	of := d.Molecules.Of(at.Family)
	in := slices.Index(of, at.Of)
	page := MoleculePage{
		MoleculeDrawn: d.moleculeDrawn(at.Of, at.Side), Caption: shapeWorked, Why: lacking[m.Lacks], Key: d.keyOf(m.Elements()),
		Place: fmt.Sprintf("%d of %d", in+1, len(of)), Earlier: in > 0, Later: in < len(of)-1,
	}
	if at.Side {
		page.Caption = sideWorked
	}
	if !page.Skeleton.Whole {
		page.Note = cornersNote
	}
	page.Groups = []atlas.Group{{Title: "Molecule", Rows: append(counted(m), atlas.Plain("Family", familySaid(m.Family)))}}
	if lengths := d.lengths(m, mostLengths); len(lengths) > 0 {
		page.Groups = append(page.Groups, atlas.Group{Title: lengthsTitle, Rows: lengths})
	}
	page.Groups = append(page.Groups, atlas.Group{Title: "Figures", Rows: usualFigures(m)})
	return page
}

// counted is what a molecule is made of.
func counted(m *molecules.Molecule) []atlas.Row {
	mass := m.Mass.String() + " g/mol"
	return []atlas.Row{{Label: "Molar mass", Note: "worked out", Value: mass, Short: mass}, atlas.Plain("Atoms", atlas.Count(len(m.Atoms))), atlas.Plain("Joins", atlas.Count(len(m.Joins)))}
}

const (
	lengthsTitle = "Lengths of its joins, worked out"
	mostLengths  = 6 // on a molecule's own page
)

var orders = map[int]string{1: "single", 2: "double", 3: "triple"}

// lengths are those of every sort of join, at most most rows of them: the last says
// where the others are.
func (d *Desk) lengths(m *molecules.Molecule, most int) (rows []atlas.Row) {
	all := m.Lengths()
	shown := all
	if len(all) > most {
		shown = all[:most-1]
	}
	for _, l := range shown {
		long := inWhole(l.Least, l.Most) + picometres
		rows = append(rows, atlas.Row{Label: d.elementCalled(l.A).Name + " to " + d.elementCalled(l.B).Lower(), Note: orders[l.Order], Value: long, Short: long})
	}
	if more := len(all) - len(shown); more > 0 {
		rows = append(rows, atlas.Plain(fmt.Sprintf("%d sorts more", more), "with every figure"))
	}
	return rows
}

// usualFigures are how heavy it is, where it melts and where it boils; where it does
// not boil, what it does instead.
func usualFigures(m *molecules.Molecule) (rows []atlas.Row) {
	for _, of := range [][]facts.Kind{{facts.Density}, {facts.Melting}, {facts.Boiling, facts.Sublimes, facts.BreaksUp}} {
		found := atlas.Plain(kinds[of[0]].label, atlas.NotKnown)
		for _, k := range slices.Backward(of) {
			if f, ok := facts.Find(m.Figures, k); ok {
				found = stated(f)
			}
		}
		rows = append(rows, found)
	}
	return rows
}

// TheMoleculeSheet is every figure of the molecule chosen.
func (d *Desk) TheMoleculeSheet() atlas.Figures {
	at, m := d.page.Molecules.Of, d.molecule()
	var own [headings][]atlas.Row
	own[ofName] = []atlas.Row{atlas.Plain("Family", familySaid(m.Family)), atlas.Plain("PubChem's number", strconv.Itoa(m.Compound))}
	if m.Conformer != "" {
		own[ofName] = append(own[ofName], atlas.Plain("Its shape's number", m.Conformer))
	}
	groups := []atlas.Group{{Title: "Molecule", Rows: counted(m)}}
	if lengths := d.lengths(m, len(m.Joins)); len(lengths) > 0 {
		groups = append(groups, atlas.Group{Title: lengthsTitle, Rows: lengths})
	}
	return atlas.Figures{Name: m.Name, Symbol: m.Formula, Under: everyFigure, Groups: append(groups, grouped(own, m.Figures)...), Back: "Its shape", At: at}
}
