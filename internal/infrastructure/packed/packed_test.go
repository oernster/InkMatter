package packed

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

func loaded(t *testing.T) Data {
	t.Helper()
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// FR-040 and FR-045: how many nuclides there are of each half-life.
func TestTheChartBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	if want := [nuclides.BandCount]int{244, 60, 91, 228, 248, 593, 697, 947, 278}; d.Chart.Count != want {
		t.Errorf("the bands hold %v, not %v", d.Chart.Count, want)
	}
	if d.Dated == "" {
		t.Error("the table has no date")
	}
	for _, n := range d.Chart.All {
		for _, way := range n.Decays {
			if z, of, ok := n.Leaves(way); ok && (z < 0 || of < 0 || z > elements.Count) {
				t.Errorf("%d, %d by %s leaves %d, %d", n.Z, n.N, way.Code, z, of)
			}
		}
	}
}

// FR-201 and FR-208: how many materials and substances there are at least.
func TestHowManyAreBuiltIn(t *testing.T) {
	t.Parallel()
	const materials, substances = 200, 24
	d := loaded(t)
	if n := len(d.Materials); n < materials {
		t.Errorf("%d materials", n)
	}
	if n := len(d.Fluids); n < substances {
		t.Errorf("%d substances", n)
	}
}

// FR-029: every element's shells hold as many electrons as it has protons.
func TestTheShellsAddUp(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	for _, e := range d.Elements.All {
		sum := 0
		for _, many := range d.Elements.Shells(e.Z) {
			sum += many
		}
		if sum != e.Z {
			t.Errorf("%s has %d electrons in %v", e.Name, sum, d.Elements.Shells(e.Z))
		}
	}
}

// FR-011: something is said of every element, from a recorded revision; each
// nuclide spoken of is in the table. packmatter compares the sentences with their
// articles.
func TestTheWordsBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	names := map[string]bool{}
	for _, e := range d.Elements.All {
		if p := d.Book.Elements[e.Symbol]; p.Article == "" || p.Revision == 0 || len(p.Sentences) == 0 {
			t.Errorf("nothing is said of %s", e.Name)
		}
		for _, n := range d.Chart.Of(e.Z) {
			names[e.Name+"-"+(figures.Decimal{Digits: int64(n.A())}).String()] = true
		}
	}
	if len(d.Book.Elements) != elements.Count {
		t.Errorf("%d elements are spoken of", len(d.Book.Elements))
	}
	for name, p := range d.Book.Nuclides {
		if !names[name] || p.Article == "" || p.Revision == 0 || len(p.Sentences) == 0 {
			t.Errorf("%s: %+v", name, p)
		}
	}
}

func decimal(digits int64, places int) figures.Decimal {
	return figures.Decimal{Digits: digits, Places: places}
}

// some are nuclides with every part a measure may have.
var some = []nuclides.Nuclide{
	{Z: 1, N: 0, Life: nuclides.Life{Kind: nuclides.Stable}, Spin: "1/2+", Share: nuclides.Measure{Of: decimal(999855, 4), Known: true}},
	{Z: 1, N: 4, Life: nuclides.Life{Kind: nuclides.ByWidth, Mark: nuclides.About, Unit: nuclides.MeV, Lasts: 8.6e-23,
		Of: nuclides.Measure{Of: decimal(53, 1), Up: decimal(4, 1), Down: decimal(3, 1), Known: true}},
		Mass:   nuclides.Measure{Of: decimal(-5, -3), Up: decimal(1, 0), Down: decimal(1, 0), Known: true, Guessed: true},
		Decays: []nuclides.Decay{{Code: "2N", Share: nuclides.Measure{Of: decimal(100, 0), Known: true}}, {Code: "B-"}}},
}

// What is written is read back whole; a part of it never is.
func TestPackingAndDamage(t *testing.T) {
	t.Parallel()
	raw, err := EncodeNuclides("a day", some)
	if err != nil {
		t.Fatal(err)
	}
	c, dated, err := DecodeNuclides(raw)
	if err != nil || dated != "a day" || !reflect.DeepEqual(c.All, some) {
		t.Errorf("read back as %+v, %q: %v", c, dated, err)
	}
	for cut := range raw {
		if _, _, err := DecodeNuclides(raw[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(raw))
		}
	}
	for what, bad := range map[string][]nuclides.Nuclide{
		"none":          nil,
		"a strange way": {{Decays: []nuclides.Decay{{Code: "XYZ"}}}},
		"far places":    {{Mass: nuclides.Measure{Of: decimal(1, 900), Known: true}}},
	} {
		raw, err := EncodeNuclides("", bad)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := DecodeNuclides(raw); err == nil {
			t.Errorf("%s is taken", what)
		}
	}
}

// A file that is not there or is not what it should be is named.
func TestAFileThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	whole := fstest.MapFS{}
	for _, name := range []string{ElementsFile, NuclidesFile, FluidsFile, MaterialsFile, WordsFile, SuperconductorsFile, SpectraFile, CrystalsFile, ElectromagnetismFile, ExtremesFile, MoleculesFile} {
		raw, err := files.ReadFile(folder + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		whole[name] = &fstest.MapFile{Data: raw}
	}
	if _, err := Read(whole); err != nil {
		t.Fatal(err)
	}
	for name, file := range whole {
		delete(whole, name)
		if _, err := Read(whole); !errors.Is(err, ErrMissing) || !strings.HasPrefix(err.Error(), name) {
			t.Errorf("without %s: %v", name, err)
		}
		for _, bad := range []string{"", "[]", "{"} {
			whole[name] = &fstest.MapFile{Data: []byte(bad)}
			if _, err := Read(whole); err == nil {
				t.Errorf("%s holding %q is taken", name, bad)
			}
		}
		whole[name] = file
	}
}
