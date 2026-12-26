package sources

import (
	"errors"
	"inkmatter/internal/domain/elements"
	"strings"
	"testing"
)

const said = "| density = 2.170 g/cm<sup>3</sup> and {{val|1.0e11}} at {{convert|20|C}}"

// one is a list of one material with a figure said on a page.
func one(change func(*WrittenMaterial)) Written {
	m := WrittenMaterial{
		Key: "salt", Name: "Salt", Family: "salts",
		Structure: WrittenStructure{Kind: "halite", Atoms: []string{"Na", "Cl"}, Edge: "2.17", Said: Said{"Salt", []string{"density = 2.170 g"}}},
		Figures:   []WrittenFigure{{Of: "density", Value: "2,170", Unit: "kg/m³", Said: Said{"Salt", []string{"density = 2.170 g"}}}},
	}
	change(&m)
	return Written{Materials: []WrittenMaterial{m}}
}

// FR-083: a figure is shown only with the digits its source has; only a power of
// ten may differ.
func TestAMaterialIsHeldToItsSource(t *testing.T) {
	t.Parallel()
	pages := map[string]string{"Salt": said}
	for name, change := range map[string]func(*WrittenMaterial){
		"as it is":       func(*WrittenMaterial) {},
		"a power of ten": func(m *WrittenMaterial) { m.Figures[0].Value, m.Figures[0].Says = "10¹¹", []string{"1.0e11"} },
		"a condition": func(m *WrittenMaterial) {
			m.Figures[0].Note, m.Figures[0].Says = "at 20 °C", []string{"density = 2.170 g", "convert|20|C"}
		},
	} {
		if _, _, err := Materials(one(change), pages, nil, &elements.Table{}); err != nil {
			t.Errorf("%s is refused: %v", name, err)
		}
	}
	for name, change := range map[string]func(*WrittenMaterial){
		"another figure":        func(m *WrittenMaterial) { m.Figures[0].Value = "2,180" },
		"another power":         func(m *WrittenMaterial) { m.Figures[0].Value, m.Figures[0].Says = "10¹²", []string{"1.0e11"} },
		"a condition not said":  func(m *WrittenMaterial) { m.Figures[0].Note = "at 300 K" },
		"words not there":       func(m *WrittenMaterial) { m.Figures[0].Says = []string{"density = 2.17 kg"} },
		"a page not read":       func(m *WrittenMaterial) { m.Figures[0].Page = "Pepper" },
		"a measure not known":   func(m *WrittenMaterial) { m.Figures[0].Of = "taste" },
		"a family not known":    func(m *WrittenMaterial) { m.Family = "spices" },
		"a structure not known": func(m *WrittenMaterial) { m.Structure.Kind = "loose" },
		"an element too few":    func(m *WrittenMaterial) { m.Structure.Atoms = []string{"Na"} },
		"another edge":          func(m *WrittenMaterial) { m.Structure.Edge = "3" },
		"an edge of no number":  func(m *WrittenMaterial) { m.Structure.Edge = "long" },
		"apart by no number":    func(m *WrittenMaterial) { m.Structure.Apart = "far" },
		"no crystal":            func(m *WrittenMaterial) { m.Structure.Crystal = "1.cif" },
	} {
		if _, _, err := Materials(one(change), pages, nil, &elements.Table{}); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

// file is a cell whose atoms turn by thirds, as those of quartz do.
const file = `#------
# All data on this site have been placed in the public domain by the
# contributors.
#
_cell_angle_alpha                90
_cell_angle_beta                 90
_cell_angle_gamma                120
_cell_length_a                   4.913(2)
_cell_length_b                   4.913(2)
_cell_length_c                   5.404
loop_
_symmetry_equiv_pos_as_xyz
x,y,z
-y,x-y,1/3+z
y-x,-x,2/3+z
loop_
_atom_site_label
_atom_site_type_symbol
_atom_site_symmetry_multiplicity
_atom_site_Wyckoff_symbol
_atom_site_fract_x
_atom_site_fract_y
_atom_site_fract_z
_atom_site_occupancy
_atom_site_attached_hydrogens
_atom_site_calc_flag
Si1 Si4+ 3 a 0.465(4) 0. 0.3333 1. 0 d
O1 O2- 6 c 0.417(13) 0.278 0.222 1. 0 d
H1 H1+ 6 c 0.1 0.1 0.1 0.5 0 d
`

// FR-080: a crystal's file gives every place its atoms have.
func TestACrystalIsRead(t *testing.T) {
	t.Parallel()
	in := one(func(m *WrittenMaterial) { m.Structure = WrittenStructure{Crystal: "1.cif"} })
	read := func(body string) (atoms string, edge string, err error) {
		all, _, err := Materials(in, map[string]string{"Salt": said}, map[string]string{"1.cif": body}, &elements.Table{})
		for _, a := range all[0].Structure.Atoms {
			atoms += a.Element
		}
		return atoms, all[0].Structure.A.String() + " " + all[0].Structure.C.String(), err
	}
	atoms, edges, err := read(strings.ReplaceAll(file, "\n", "\r\n"))
	if err != nil || atoms != "OOOSiSiSi" || edges != "491.3 540.4" {
		t.Errorf("read %s with edges %s: %v", atoms, edges, err)
	}
	for name, body := range map[string]string{
		"no file":               "",
		"one for scientists":    strings.Replace(file, "#\n", "# may be used within the scientific\n# community\n", 1),
		"another shape of cell": strings.Replace(file, "120", "90", 1),
		"no edge":               strings.Replace(file, "5.404", "?", 1),
		"no atoms":              file[:strings.Index(file, "Si1")],
	} {
		if _, _, err := read(body); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

// What a fluid's file may say that the atlas does not know is refused, never
// passed over.
func TestAFluidWithSomethingNew(t *testing.T) {
	t.Parallel()
	const (
		points  = `"STATES":{"critical":{"T":2,"p":3},"triple_liquid":{"T":1,"p":1}}`
		reduced = `"STATES":{"reducing":{"T":2,"rhomolar":5}}`
		whole   = `{` + points + `,"EOS":[{"gas_constant":8.3,"molar_mass":0.02,` + reduced + `,"alphar":[%r],"alpha0":[%i]}],"ANCILLARIES":{"melting_line":{%m}}}`
		power   = `{"type":"ResidualHelmholtzPower","n":[1],"d":[1],"t":[1],"l":[0]}`
		lead    = `{"type":"IdealGasHelmholtzLead","a1":1,"a2":2}`
		moved   = `{"type":"IdealGasHelmholtzEnthalpyEntropyOffset","a1":10,"a2":20}`
		simon   = `"type":"Simon","parts":[{"T_0":1,"T_min":1,"T_max":2,"p_0":5,"a":7,"c":2}]`
	)
	read := func(of Fluid, r, i, m string) (float64, float64, error) {
		s, err := ReadFluid(of, []byte(strings.NewReplacer("%r", r, "%i", i, "%m", m).Replace(whole)), nil)
		base := 0.0
		if len(s.Melts) > 0 {
			base = s.Melts[0].Base
		}
		return s.Ideal.Lead, base, err
	}
	if a, base, err := read(Fluid{}, power, lead+","+moved, simon); err != nil || a != 11 || base != 5 {
		t.Errorf("read with a zero at %v and a melting line from %v: %v", a, base, err)
	}
	if a, base, err := read(Fluid{OwnZero: true, Meets: map[float64]float64{5: 6}}, power, lead+","+moved, simon); err != nil || a != 1 || base != 6 {
		t.Errorf("put right with a zero at %v and a melting line from %v: %v", a, base, err)
	}
	for name, all := range map[string][3]string{
		"a term of the fluid":  {`{"type":"New"}`, lead, simon},
		"one of its ideal gas": {`{"type":"New","n":[1]}`, lead, simon},
		"a term of the ideal":  {power, `{"type":"New"}`, simon},
		"a melting line":       {power, lead, `"type":"New","parts":[{"a":1}]`},
	} {
		if _, _, err := read(Fluid{}, all[0], all[1], all[2]); !errors.Is(err, ErrFluid) {
			t.Errorf("%s is taken: %v", name, err)
		}
	}
	if _, err := ReadFluid(Fluid{}, []byte("{}"), nil); !errors.Is(err, ErrFluid) {
		t.Errorf("a file with no equation: %v", err)
	}
	if _, err := ReadFluid(Fluid{}, []byte("no"), nil); err == nil {
		t.Error("a file that is not one is taken")
	}
}
