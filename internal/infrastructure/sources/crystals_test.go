package sources

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/passage"
)

// saltFile is a cell of salt as the open database writes one, its symmetry in a
// column of its own number and its atoms' columns in another order.
const saltFile = `#------
# All data on this site have been placed in the public domain by the
# contributors.
#
_cell_angle_alpha 90
_cell_angle_beta 90
_cell_angle_gamma 90
_cell_length_a 5.6402(2)
_cell_length_b 5.6402(2)
_cell_length_c 5.6402(2)
loop_
_symmetry_equiv_pos_site_id
_symmetry_equiv_pos_as_xyz
1 x,y,z
2 'x, y+1/2, z+1/2'
3 x+1/2,y,z+1/2
4 x+1/2,y+1/2,z
loop_
_atom_site_label
_atom_site_fract_x
_atom_site_fract_y
_atom_site_fract_z
_atom_site_occupancy
Na1 0 0 0 1
Cl1 0.5 0.5 0.5 1
`

func salts() *elements.Table {
	table := salt()
	for i, radius := range []string{"166 pm", "102 pm"} {
		table.All[i].Figures[elements.Weight].Text = []string{"22.98977", "35.446 to 35.457"}[i]
		table.All[i].Figures[elements.Radius].Text = radius
	}
	return table
}

// readSalt reads a composition of one form.
func readSalt(change func(w *WrittenComposition, f *WrittenForm, file, box *string)) (crystals.Form, error) {
	w := WrittenComposition{Key: "salt", Name: "Salt", Formula: "NaCl", Of: "Na", Weighs: "NaCl", Words: passage.Passage{Article: "Salt"}}
	f := WrittenForm{Key: "halite", Name: "Halite", System: "cubic", Article: "Salt", Box: "Salt", File: "1.cif", Times: [3]int{1, 1, 1}}
	file, box := saltFile, saltBox
	change(&w, &f, &file, &box)
	w.Forms = []WrittenForm{f}
	held := []materials.Material{{Key: "held", Structure: materials.Structure{Shape: materials.Cubic, A: figures.Decimal{Digits: 56402, Places: 2}, Times: [3]int{1, 1, 1},
		Atoms: []materials.Atom{{Element: "Na"}, {Element: "Cl", At: [3]float64{.5, .5, .5}}}}}}
	all, _, err := Crystals(WrittenCrystals{Compositions: []WrittenComposition{w}}, held, map[string]string{"Salt": box}, map[string]string{"1.cif": file}, salts())
	if said := CrystalWords(all); said["Salt"].Article != "Salt" {
		return crystals.Form{}, errors.New("its words are lost")
	}
	return all.Compositions[0].Forms[0], err
}

// FR-161, FR-203: a file's cell is read with every place its symmetry gives and held
// to its formula, its system and its density.
func TestAFormIsHeldToItsSources(t *testing.T) {
	t.Parallel()
	f, err := readSalt(func(*WrittenComposition, *WrittenForm, *string, *string) {})
	if err != nil || f.Entry != "1" || len(f.Cell.Atoms) != 8 || f.Cell.Edges[2].String() != "564.02" {
		t.Fatalf("salt is %+v, %v", f, err)
	}
	if want := []crystals.Pair{{A: "Cl", B: "Na", Within: 322}}; !slices.Equal(f.Pairs, want) {
		t.Errorf("it is joined by %v, not %v", f.Pairs, want)
	}
	if d, ok := facts.Find(f.Figures, facts.Density); !ok || inALine(d) != "2,170 kg/m³" {
		t.Errorf("its density is %v", d)
	}
	for name, change := range map[string]func(w *WrittenComposition, f *WrittenForm, file, box *string){
		"no file": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.File = "2.cif" },
		"one for scientists": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = strings.Replace(*file, "#\n", "# may be used within the scientific\n# community\n", 1)
		},
		"no notice": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = strings.Replace(*file, "public domain", "journal", 1)
		},
		"places filled in part": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = strings.Replace(*file, "Na1 0 0 0 1", "Na1 0 0 0 0.5", 1)
		},
		"no atoms": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = (*file)[:strings.Index(*file, "Na1")]
		},
		"no edge": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = strings.Replace(*file, "length_c 5.6402(2)", "length_c ?", 1)
		},
		"no angle": func(_ *WrittenComposition, _ *WrittenForm, file, _ *string) {
			*file = strings.Replace(*file, "beta 90", "beta ?", 1)
		},
		"another formula":      func(w *WrittenComposition, _ *WrittenForm, _, _ *string) { w.Weighs = "NaCl2" },
		"an element more":      func(w *WrittenComposition, _ *WrittenForm, _, _ *string) { w.Weighs = "Na" },
		"an element not in it": func(w *WrittenComposition, _ *WrittenForm, _, _ *string) { w.Weighs = "KCl" },
		"another system":       func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.System = "tetragonal" },
		"twice as dense": func(_ *WrittenComposition, _ *WrittenForm, _, box *string) {
			*box = strings.Replace(*box, "2.17", "4.34", 1)
		},
		"no density":          func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.Box = "" },
		"a material not held": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.Held = "pepper" },
		"a measure not known": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.Figures = []WrittenFigure{{Of: "taste"}} },
		"a figure its page has not": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) {
			f.Figures = []WrittenFigure{{Of: "density", Value: "3", Said: Said{"Salt", []string{"2.17"}}}}
		},
		"laid by an unknown kind": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) {
			f.File, f.Laid = "", &WrittenStructure{Kind: "loose"}
		},
		"not drawn and no reason why": func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.File = "" },
	} {
		if f, err := readSalt(change); err == nil {
			t.Errorf("%s is taken: %+v", name, f)
		}
	}
}

// FR-162: a form with no structure keeps its figures and says why; one whose atoms a
// material has is drawn from them.
func TestAFormWithNoFile(t *testing.T) {
	t.Parallel()
	f, err := readSalt(func(_ *WrittenComposition, f *WrittenForm, _, _ *string) { f.File, f.Why = "", "No free file." })
	if err != nil || f.Drawn() || f.Note != "No free file." || len(f.Figures) == 0 {
		t.Errorf("one not drawn is %+v, %v", f, err)
	}
	f, err = readSalt(func(_ *WrittenComposition, f *WrittenForm, _, _ *string) {
		f.File, f.Box, f.Held = "", "", "held"
	})
	if err == nil || f.Cell == nil || f.Cell.Edges[2] != f.Cell.Edges[0] {
		t.Errorf("one with a material's atoms and no density is %+v, %v", f, err)
	}
}

// Each shape of cell is told from its edges and its angles.
func TestTheSystemOfACell(t *testing.T) {
	t.Parallel()
	for want, of := range map[string][6]int64{
		"cubic": {5, 5, 5, 90, 90, 90}, "hexagonal": {5, 5, 9, 90, 90, 120}, "tetragonal": {5, 5, 9, 90, 90, 90}, "orthorhombic": {5, 6, 9, 90, 90, 90}, "triclinic": {5, 6, 9, 91, 95, 100},
	} {
		c := &crystals.Cell{}
		for i := range 3 {
			c.Edges[i].Digits, c.Angles[i].Digits = of[i], of[i+3]
		}
		if got := systemOf(c); got != want {
			t.Errorf("%v is %s, not %s", of, got, want)
		}
	}
}
