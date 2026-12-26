package elements

import (
	"slices"
	"strings"
	"testing"
)

const symbols = "H He Li Be B C N O F Ne Na Mg Al Si P S Cl Ar K Ca Sc Ti V Cr Mn Fe Co Ni Cu Zn Ga Ge As Se Br Kr Rb Sr Y Zr Nb Mo Tc Ru Rh Pd Ag Cd In Sn Sb Te I Xe Cs Ba La Ce Pr Nd Pm Sm Eu Gd Tb Dy Ho Er Tm Yb Lu Hf Ta W Re Os Ir Pt Au Hg Tl Pb Bi Po At Rn Fr Ra Ac Th Pa U Np Pu Am Cm Bk Cf Es Fm Md No Lr Rf Db Sg Bh Hs Mt Ds Rg Cn Nh Fl Mc Lv Ts Og"

func numbers(list string) (out []int) {
	all := strings.Fields(symbols)
	for _, s := range strings.Fields(list) {
		out = append(out, slices.Index(all, s)+1)
	}
	return out
}

func table() *Table {
	t := &Table{}
	for i, s := range strings.Fields(symbols) {
		t.All = append(t.All, Element{Z: i + 1, Symbol: s, Name: s})
	}
	t.All[17].Config = "[Ne] 3s² 3p⁶"
	t.All[9].Config = "[He] 2s² 2p⁶"
	t.All[1].Config = "1s²"
	t.All[25].Config = "[Ar] 3d⁶ 4s²"
	t.All[27].Config = "[Ar] 3d⁸ 4s² or [Ar] 3d⁹ 4s¹"
	return t
}

// FR-020: each element is in one cell of its own and iron in group 8, period 4.
func TestEveryElementHasItsCell(t *testing.T) {
	t.Parallel()
	seen := map[[2]int]bool{}
	for z := 1; z <= Count; z++ {
		c, r := Place(z)
		if c < 1 || c > Columns || r < 1 || r > Rows || seen[[2]int{c, r}] || At(c, r) != z {
			t.Errorf("%d is in column %d, row %d", z, c, r)
		}
		seen[[2]int{c, r}] = true
	}
	if At(3, 1) != 0 {
		t.Error("an empty cell holds something")
	}
	for z, want := range map[int][2]int{1: {1, 1}, 2: {18, 1}, 5: {13, 2}, 26: {8, 4}, 72: {4, 6}, 118: {18, 7}} {
		if c, r := Place(z); [2]int{c, r} != want {
			t.Errorf("%d is at %d, %d", z, c, r)
		}
	}
}

func TestGroupsAndBlocks(t *testing.T) {
	t.Parallel()
	for list, want := range map[string]int{"H Li Fr": 1, "Sc Y Lu Lr": 3, "La Yb Ac No": 0, "Zn Cn": 12, "He Og": 18, "Fe Hs": 8} {
		for _, z := range numbers(list) {
			if got := Group(z); got != want {
				t.Errorf("%d is in group %d, want %d", z, got, want)
			}
		}
	}
	for list, want := range map[string]string{"H He Ba": "s", "B Ne Og": "p", "Sc Lu Lr Cn": "d", "La Yb Ac No": "f"} {
		for _, z := range numbers(list) {
			if got := Block(z); got != want {
				t.Errorf("%d is in block %s, want %s", z, got, want)
			}
		}
	}
}

// FR-021: the families as they were approved, every member of each.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	want := map[Family]string{
		Alkali: "Li Na K Rb Cs Fr", AlkalineEarth: "Be Mg Ca Sr Ba Ra", PostTransition: "Al Ga In Sn Tl Pb Bi Po", Metalloid: "B Si Ge As Sb Te At",
		Nonmetal: "H C N O F P S Cl Se Br I", NobleGas: "He Ne Ar Kr Xe Rn", Unsorted: "Mt Ds Rg Nh Fl Mc Lv Ts Og",
		Lanthanide: "La Ce Pr Nd Pm Sm Eu Gd Tb Dy Ho Er Tm Yb Lu", Actinide: "Ac Th Pa U Np Pu Am Cm Bk Cf Es Fm Md No Lr",
		Transition: "Sc Ti V Cr Mn Fe Co Ni Cu Zn Y Zr Nb Mo Tc Ru Rh Pd Ag Cd Hf Ta W Re Os Ir Pt Au Hg Rf Db Sg Bh Hs Cn",
	}
	got := map[Family][]int{}
	for z := 1; z <= Count; z++ {
		got[FamilyOf(z)] = append(got[FamilyOf(z)], z)
	}
	for f, list := range want {
		if !slices.Equal(got[f], sorted(numbers(list))) {
			t.Errorf("family %d is %v", f, got[f])
		}
	}
}

func sorted(n []int) []int { slices.Sort(n); return n }

// FR-029: iron's shells hold 2, 8, 14 and 2.
func TestShellsAreCounted(t *testing.T) {
	t.Parallel()
	tab := table()
	for z, want := range map[int][]int{26: {2, 8, 14, 2}, 28: {2, 8, 16, 2}, 2: {2}} {
		if got := tab.Shells(z); !slices.Equal(got, want) {
			t.Errorf("%d has shells of %v", z, got)
		}
	}
	if tab.bySymbol("Xx") != 0 {
		t.Error("a symbol of nothing was found")
	}
}

// FR-022, FR-024: seven bands of equal number; none for what has no figure.
func TestAPropertyIsSpreadOverSevenBands(t *testing.T) {
	t.Parallel()
	tab := table()
	for i := range 21 {
		tab.All[i].Figures[Melting] = Value{Text: "x", Low: float64(i / 2)}
	}
	s := tab.Shade(Melting)
	if s.None != Count-21 || s.Of[50] != -1 || s.Of[0] != 0 || s.Of[20] != Bands-1 {
		t.Errorf("%d have none; the first is in %d and the last in %d", s.None, s.Of[0], s.Of[20])
	}
	for i := 0; i < 20; i += 2 {
		if s.Of[i] != s.Of[i+1] {
			t.Errorf("equal figures are in bands %d and %d", s.Of[i], s.Of[i+1])
		}
	}
	if s.Fewest < 2 || s.Most > 4 || s.Bands[0].Low.Low != 0 || s.Bands[6].High.Low != 10 {
		t.Errorf("the bands hold %d to %d", s.Fewest, s.Most)
	}
}

func TestSetsOfThoseThatSort(t *testing.T) {
	t.Parallel()
	e := Element{Z: 26}
	e.Figures[State] = Value{Text: "solid"}
	if e.Set(Families) != int(Transition) || e.Set(Blocks) != 2 || e.Set(State) != 0 || (Element{Z: 1}).Set(State) != -1 {
		t.Error("iron is not a solid transition metal of the d block")
	}
	if !State.Sorted() || Melting.Sorted() {
		t.Error("what sorts and what measures are confused")
	}
}

// NFR-DIGITS-001: a cell has the source's digits or fewer.
func TestACellsFigureIsShort(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		v    Value
		p    Property
		want string
	}{
		{Value{}, Melting, "?"},
		{Value{Text: "1,811", Low: 1811}, Melting, "1811"},
		{Value{Text: "1,357.77", Low: 1357.77}, Melting, "1358"},
		{Value{Text: "55.845 ± 0.002", Low: 55.845}, Weight, "55.8"},
		{Value{Text: "1.00784 to 1.00811", Low: 1.00784}, Weight, "1.01"},
		{Value{Text: "22,587", Low: 22587}, Density, "23k"},
		{Value{Text: "0.08988", Low: 0.08988}, Density, "<0.1"},
		{Value{Text: "−116 ± 19", Low: -116}, Affinity, "−116"},
		{Value{Text: "−1.934", Low: -1.934}, Affinity, "−1.9"},
		{Value{Text: "−97.31", Low: -97.31}, Affinity, "−97"},
		{Value{Text: "before 5000 BC", Low: -5000}, Year, "BCE"},
		{Value{Text: "30 June 1808", Low: 1808}, Year, "1808"},
	} {
		if got := c.v.Brief(c.p); got != c.want {
			t.Errorf("%q in a cell is %q, want %q", c.v.Text, got, c.want)
		}
	}
	if got := (Value{Text: "1,400", Mark: "about"}).String(); got != "about 1,400" {
		t.Errorf("a figure marked about is %q", got)
	}
	if got := (Value{Text: "1"}).String(); got != "1" {
		t.Errorf("a figure is %q", got)
	}
}

func TestTheTable(t *testing.T) {
	t.Parallel()
	tab := table()
	if tab.Of(26).Lower() != "fe" || !tab.Has(118) || tab.Has(0) || tab.Has(119) {
		t.Error("the table does not hold 1 to 118")
	}
	a, b := Beside(Value{Text: "2", Low: 2}, Value{Text: "1", Low: 1})
	if a != 1 || b != 0.5 {
		t.Errorf("bars of %v and %v", a, b)
	}
	if a, b = Beside(Value{}, Value{Text: "−3", Low: -3}); a != 0 || b != 0 {
		t.Errorf("bars of nothing are %v and %v", a, b)
	}
}
