package sources

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	mol "inkmatter/internal/domain/molecules"
)

// ErrMolecule is a molecule whose sources do not agree or do not hold it.
var ErrMolecule = errors.New("not the molecule meant")

// WrittenMolecule is one of the list kept by hand: Compound is its number at
// PubChem and Formula how it is written where that is not carbon, hydrogen and the
// rest by name. Article is the one its figures and its words are read in; those of
// one made of a single element are the Element's.
type WrittenMolecule struct {
	Key, Name, Formula string
	Also               []string
	Family             string
	Article            string
	Revision           int64
	Compound           int
	Element            string
	// Leave are the fields of its article's box that are passed over, with why.
	Leave map[string]string
}

var moleculeFamilies = []string{"", "gases", "acids", "hydrocarbons", "solvents", "sugars", "amino acids", "life", "vitamins", "medicines", "alkaloids", "scents", "pigments", "polymers"}

// Molecules are those written down with their shapes and the figures of their
// articles' boxes, texts being the wikitexts by title (FR-190, FR-191). unread has
// the lines of the boxes that say no figure the atlas knows.
func Molecules(in []WrittenMolecule, shapes []Shape, texts map[string]string, table *elements.Table) (out mol.Atlas, unread, faults error) {
	for _, w := range in {
		m, passed, err := w.read(shapes, texts, table)
		if passed != nil {
			unread = errors.Join(unread, fmt.Errorf("%s: %w", w.Name, passed))
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Name, err))
			continue
		}
		out.All = append(out.All, m)
	}
	return out, unread, faults
}

func (w WrittenMolecule) read(shapes []Shape, texts map[string]string, table *elements.Table) (m mol.Molecule, unread, err error) {
	at, family := slices.IndexFunc(shapes, func(s Shape) bool { return s.CID == w.Compound }), slices.Index(moleculeFamilies, w.Family)
	if at < 0 || family <= 0 {
		return m, nil, fmt.Errorf("%w: compound %d in family %q", ErrMolecule, w.Compound, w.Family)
	}
	s := shapes[at]
	m = mol.Molecule{Key: w.Key, Name: w.Name, Formula: w.Formula, Also: w.Also, Family: mol.Family(family), Article: w.Article, Compound: s.CID, Conformer: s.Conformer, Lacks: s.lacks()}
	for i, e := range s.Elements {
		a := mol.Atom{Element: e, Flat: [2]float64{hundredths(s.Flat[2*i]), hundredths(s.Flat[2*i+1])}}
		if len(s.Charges) > 0 {
			a.Charge = s.Charges[i]
		}
		if m.Lacks == mol.Shaped {
			for j := range a.At {
				a.At[j] = hundredths(s.At[len(a.At)*i+j])
			}
		}
		m.Atoms = append(m.Atoms, a)
	}
	for j := range slices.Chunk(s.Joins, joinParts) {
		m.Joins = append(m.Joins, mol.Join{A: j[0], B: j[1], Order: j[2]})
	}
	if m.Formula == "" {
		m.Formula = wikibox.LowerDigits.Replace(s.Formula)
	}
	if got, want := parsed(m.Formula), parsed(s.Formula); !maps.Equal(got, want) {
		return m, nil, fmt.Errorf("%w: %s is not %s", ErrMolecule, m.Formula, s.Formula)
	}
	if m.Mass, err = s.mass(table); err != nil {
		return m, nil, err
	}
	if w.Element != "" {
		for _, e := range table.All {
			if e.Symbol == w.Element {
				m.Figures = ofElement(e)
			}
		}
		return m, nil, nil
	}
	text, has := texts[w.Article]
	if !has {
		return m, nil, fmt.Errorf("%w: no article %q", ErrMolecule, w.Article)
	}
	m.Figures, unread = boxed(w.box(text))
	if f, ok := facts.Find(m.Figures, facts.MolarMass); ok {
		if given, _ := f.Size(); math.Abs(given-m.Mass.Float()) > alike*m.Mass.Float() {
			return m, unread, fmt.Errorf("%w: its article gives %s, not %s", ErrMolecule, f, m.Mass)
		}
	}
	m.Figures = slices.DeleteFunc(m.Figures, func(f facts.Fact) bool { return slices.Contains(notOfMolecules, f.Of) })
	for i := range m.Figures {
		f := &m.Figures[i]
		f.Note, f.Value = clearer(f.Note), clearer(f.Value)
	}
	return m, unread, nil
}

// notOfMolecules are the kinds of figure told another way: the mass is worked out,
// the names are kept by hand and the shape is drawn.
var notOfMolecules = []facts.Kind{facts.MolarMass, facts.AlsoCalled, facts.Neighbours, facts.SpaceGroup}

// fahrenheit is a temperature told again in other units.
var fahrenheit = regexp.MustCompile(`,? ?[\d.,]+(?: to [\d.,]+)? °F(?:; [\d.,]+(?: to [\d.,]+)? K)?`)

// below is a figure less than nought written with a hyphen.
var below = regexp.MustCompile(` -(\d)`)

// clearer is a remark without what a box says twice.
func clearer(s string) string {
	s = strings.NewReplacer("degC", "°C", "°c", " °C", " (see article for details)", "", "298 Kelvin", "298 K", "20°C", "20 °C", "25°C", "25 °C").Replace(fahrenheit.ReplaceAllString(s, ""))
	return strings.Trim(below.ReplaceAllString(strings.ReplaceAll(s, "\u2212-isomer", "(\u2212)-isomer"), " \u2212$1"), " ,;")
}

// alike is how far off, in parts of it, an article may round a molar mass.
const alike = 1e-3

// hundredths is a length in ångströms in picometres, to the places a record gives.
func hundredths(ångströms float64) float64 {
	const places, picometres = 1e4, 1e2
	return math.Round(ångströms*places) / picometres
}

var formulaPart = regexp.MustCompile(`([A-Z][a-z]?)(\d*)`)

// parsed is how many atoms of each element a formula has.
func parsed(formula string) map[string]int {
	out := map[string]int{}
	for _, m := range formulaPart.FindAllStringSubmatch(figures.OnLine(formula), -1) {
		n := 1
		if m[2] != "" {
			n, _ = strconv.Atoi(m[2])
		}
		out[m[1]] += n
	}
	return out
}

// mass is worked out from the standard atomic weights to as many places as PubChem
// gives and must agree with its own.
func (s Shape) mass(table *elements.Table) (figures.Decimal, error) {
	const near = 1.5 // of the last place
	total := 0.0
	for symbol, n := range parsed(s.Formula) {
		for _, e := range table.All {
			if e.Symbol == symbol {
				total += float64(n) * middle(e.Figures[elements.Weight])
			}
		}
	}
	given, err := figures.Parse(s.Weight)
	if err != nil {
		return given, err
	}
	last := math.Pow10(-given.Places)
	d := figures.Decimal{Digits: int64(math.Round(total / last)), Places: given.Places}
	if math.Abs(total-given.Float()) > near*last {
		return d, fmt.Errorf("%w: it weighs %s, not %s", ErrMolecule, d, s.Weight)
	}
	return d, nil
}

// middle is a weight or the middle of its range.
func middle(v elements.Value) float64 {
	least, most := ends(facts.Fact{Value: v.Text})
	return (least + most) / 2
}

// drugFields are what the box of a medicine calls the fields that hold the same as
// a substance's, whose units it leaves out.
var drugFields = []struct{ from, into, unit string }{
	{"density", "Density", " g/cm³"}, {"melting_point", "MeltingPtC", ""}, {"melting_notes", "MeltingPt_notes", ""}, {"boiling_point", "BoilingPtC", ""},
	{"boiling_notes", "BoilingPt_notes", ""}, {"solubility", "Solubility", ""}, {"CAS_number", "CASNo", ""},
}

// unsure is how far off a figure in a remark may be, in its last places.
var unsure = regexp.MustCompile(`(\{\{val\|[\d.]+)\|\(\d+\)`)

// box is the box of a molecule's article: a substance's, else a medicine's by the
// names of a substance's.
func (w WrittenMolecule) box(text string) map[string]string {
	text = unsure.ReplaceAllString(text, "$1")
	box := wikibox.Material(text)
	drug := wikibox.Named(text, func(name string) bool { return name == "drugbox" || name == "infobox drug" })
	for _, f := range drugFields {
		v := drug[f.from]
		if f.from == "melting_point" && v != "" && drug["melting_high"] != "" {
			v += "\u2013" + drug["melting_high"]
		}
		if f.from == "solubility" && v != "" { // in the unit named, else in the one the box adds
			v += " " + cmp.Or(drug["sol_units"], "mg/mL (20 °C)")
		}
		if v != "" && box[f.into] == "" {
			box[f.into] = strings.TrimSpace(v) + f.unit
		}
	}
	box["Density"] = nextDensity.ReplaceAllString(box["Density"], "³\n$1")
	for field := range w.Leave {
		delete(box, field)
	}
	return box
}

// nextDensity is a density after another and a comma.
var nextDensity = regexp.MustCompile(`³, (\d)`)
