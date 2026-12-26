package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/testkit"
)

var errFull = errors.New("the disk is full")

type desk struct {
	*Desk
	kept  *commonkit.Kept[atlas.State[Page]]
	books *commonkit.Notebooks[string]
	log   *commonkit.Log
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, books: &commonkit.Notebooks[string]{}, log: &commonkit.Log{}}
	d.Desk = Open(testkit.Sources(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-009: every start shows the front page; a tile leads to its subject's first
// page, the element chosen as it was left until the atlas is closed.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "an article about it", d.Article(), "")
	d.OpenElement(92)
	d.Show(Nuclides)
	same(t, "the first view", d.Page().Nuclides.View, Towers)
	same(t, "nothing leads to it", d.Inner(), false)
	d.OpenElement(92)
	same(t, "a page led to", d.Inner(), true)
	d.Show(Front)
	same(t, "nor to the front page", d.Inner(), false)
	d.Show(Elements)
	same(t, "the table", d.Page().Elements.View, TheTable)
	same(t, "the element ringed", d.TheTable().Chosen, 92)
	d.Show(Nuclides)
	d.Whole()
	same(t, "the chart is led to", d.Inner(), true)
	d.First()
	same(t, "the towers", d.Page().Nuclides.View, Towers)
	d.Near(6, 8)
	d.OpenNuclide()
	d.Show(Nuclides)
	same(t, "the towers from the tile", d.Page().Nuclides.View, Towers)
	again := opened(d.kept.State.Bookmarks...)
	same(t, "the page after a restart", again.Page().Subject, Front)
	same(t, "the element after it", again.TheTable().Name, "Iron")
}

// FR-001.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	same(t, "subjects", len(Subjects), 10)
	names := ""
	for _, s := range Subjects {
		names += s.String() + " "
	}
	same(t, "their names", names, "Elements Nuclides Phases Materials Superconductors Spectra Crystals Electromagnetism Extreme phases Molecules ")
}

// FR-006: bookmarks are listed the latest first, are there after a restart,
// each show their page and can be removed; the front page is not one to keep.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	if rows, keeps := d.Bookmarks(); len(rows) != 0 || keeps {
		t.Error("the front page can be kept")
	}
	d.Show(Elements)
	d.Colour(elements.Melting)
	d.Keep()
	d.OpenElement(6)
	same(t, "keeping", d.Keep(), atlas.NoteKept)
	d.Beside(1, 14)
	d.Keep()
	d.Show(Nuclides)
	d.Keep()
	d.Whole()
	d.Keep()
	d.Near(6, 8)
	d.Keep()
	d.OpenNuclide()
	d.Keep()
	d.Keep()
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	same(t, "their names", strings.Join(names, "; "), "Carbon-14; The chart round carbon-14; The whole chart; Towers on the periodic table; Carbon beside silicon; Carbon; The table by melting point")
	after.Return(5)
	same(t, "the element kept", after.TheElement().Name, "Carbon")
	same(t, "where the nuclides were left", after.Page().Nuclides.View, Towers)
	after.Return(0)
	same(t, "the nuclide kept", after.TheNuclide().Name, "Carbon-14")
	same(t, "removing", after.Drop(0), "")
	rows, keeps := after.Bookmarks()
	same(t, "those left", len(rows), 6)
	same(t, "a page can be kept", keeps, true)
}

// The pages of the substances and the materials are kept as they are.
func TestBookmarksOfSubstancesAndMaterials(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Phases)
	d.Keep()
	d.OpenSubstance(argon)
	d.Keep()
	d.Path(true)
	d.Keep()
	d.Path(false)
	d.Keep()
	d.Show(Materials)
	d.Keep()
	d.OpenMaterial(2)
	d.Keep()
	d.BesideMaterial(1, 3)
	d.Keep()
	after := opened(d.kept.State.Bookmarks...)
	all, _ := after.Bookmarks()
	same(t, "their names", labels(all, func(l atlas.Listed) string { return l.Name }),
		"Graphene beside C₆₀ fullerene; Graphene; The materials; Argon at one pressure; Argon at one temperature; Argon at a state; Where each can be a liquid")
	after.Return(4)
	same(t, "the path kept", after.ThePath().Warm, true)
}

// FR-007: a bookmark that cannot be saved is said and logged; nothing changes.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Elements, Elements: ElementsAt{Element: 6, View: OneElement}})
	d.kept.Err = errFull
	d.Show(Elements)
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "removing", d.Drop(0), atlas.NoteNotKept)
	if rows, _ := d.Bookmarks(); len(rows) != 1 || !d.log.Says("keeping the bookmarks: "+errFull.Error()) {
		t.Errorf("%d are left", len(rows))
	}
}

// A state that cannot be read or holds what cannot be shown starts afresh.
func TestAStateThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	log := &commonkit.Log{}
	d := Open(testkit.Sources(), &commonkit.Kept[atlas.State[Page]]{Err: errFull}, &commonkit.Notebooks[string]{}, log)
	if d.Page().Subject != Front || !log.Says("the bookmarks: "+errFull.Error()) {
		t.Error("an unreadable state is not told")
	}
	bad := opened(
		Page{Subject: 99}, Page{Subject: Front},
		Page{Subject: Elements, Elements: ElementsAt{Element: 200}},
		Page{Subject: Elements, Elements: ElementsAt{Element: 6, View: TwoElements, Also: 300, Property: 77}},
		Page{Subject: Nuclides, Nuclides: NuclidesAt{Z: 6, N: 90, View: OneNuclide}},
		Page{Subject: Nuclides, Nuclides: NuclidesAt{Z: 92, N: 146, View: 9, LeastZ: -4, LeastN: 900, PassedTenths: 700}},
	)
	if rows, _ := bad.Bookmarks(); len(rows) != 4 {
		t.Fatalf("%d are kept", len(rows))
	}
	bad.Return(0)
	same(t, "an element there is none of", bad.TheTable().Name, "Iron")
	bad.Return(1)
	same(t, "two elements without the second", bad.Page().Elements, ElementsAt{Element: 6})
	bad.Return(2)
	same(t, "a nuclide there is none of", bad.TheNuclide().Name, "Carbon-14")
	bad.Return(3)
	at := bad.Page().Nuclides
	if at.View != Towers || at.PassedTenths != 60 || at.LeastZ > 92 || at.LeastZ+RegionTall <= 92 || at.LeastN+RegionWide <= 146 {
		t.Errorf("a region that is nowhere is at %+v", at)
	}
}

// FR-014 and FR-015.
func TestFind(t *testing.T) {
	t.Parallel()
	d := opened()
	for typed, want := range map[string]string{
		"14c": "Carbon-14", "C-14": "Carbon-14", "carbon 14": "Carbon-14", "sulph": "Sulfur", "sulf": "Sulfur", "fe": "Iron",
		"aluminum": "Aluminium", "cesi": "Caesium", "26": "Iron", "u 23": "Uranium-230", "neutron": "Neutron", "294": "Livermorium-294",
		"ice": "Ice", "h2o": "Water", "nacl": "Sodium chloride", "c60": "C₆₀ fullerene", "argo": "Argon", "graphi": "Graphite", "co2": "Carbon dioxide",
	} {
		s := d.Find(typed)
		if len(s.Rows) == 0 || s.Rows[0].Name != want || s.None != "" {
			t.Errorf("%q finds %v", typed, s.Rows)
			continue
		}
		d.Look(s.Rows[0].At)
		got := d.TheElement().Name
		switch d.Page().Subject {
		case Nuclides:
			got = d.TheNuclide().Name
		case Phases:
			got = d.TheSubstance().Name
		case Materials:
			got = d.TheMaterial().Name
		}
		same(t, "opening "+typed, got, want)
	}
	same(t, "what each is", labels(d.Find("silicon").Rows, func(l atlas.Listed) string { return l.Under }), "Si, element 14; Material, Si; Material, SiC; Superconductor, SiC:Al; Superconductor, SiC:B; Material, SiO₂; Material, Si₃N₄; Spectrum, 15 lines; Superconductor, Si:B; Superconductor, Ba₈Si₄₆; Superconductor, V₃Si")
	same(t, "a substance", labels(d.Find("he").Rows[:1], func(l atlas.Listed) string { return l.Name }), "Helium")
	same(t, "a formula with figures", d.Find("h2o").Rows[0].Under, "Phases of H₂O")
	if s := d.Find(""); len(s.Rows) != 0 || s.None != "" {
		t.Errorf("nothing typed finds %v", s)
	}
	if s := d.Find("zzz"); s.None != "Nothing here is called zzz." || s.Typed != "zzz" {
		t.Errorf("zzz: %+v", s)
	}
	same(t, "typing", atlas.Entered("1", "4", false)+atlas.Entered("14", "", true), "141")
}

// FR-004: the page names every source and says what it is not for.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	read := func() string {
		v := d.Figures()
		same(t, "its title", v.Title, atlas.FiguresName)
		var all []string
		for _, b := range v.Body {
			all = append(all, b.Text)
		}
		return strings.Join(all, "\n")
	}
	front := read()
	d.Show(Elements)
	of := read()
	d.Show(Nuclides)
	nuclides := read()
	d.Show(Phases)
	phases := read()
	d.Show(Materials)
	materials := read()
	var rest []string
	for _, further := range Subjects[Materials:] {
		d.Show(further)
		rest = append(rest, read())
	}
	same(t, "the front page has them all", front, strings.Join(append([]string{of, nuclides, phases, materials}, rest...), "\n"))
	for _, want := range []string{"Wikipedia's data box", "CC BY-SA 4.0", "LiveChart of Nuclides", "11 melting points, 16 boiling points, 19 electronegativities, 9 electron affinities and 23 heats conducted", "not fit for"} {
		if !strings.Contains(of, want) {
			t.Errorf("the elements' page lacks %q", want)
		}
	}
	for _, want := range []string{"International Atomic Energy Agency", testkit.Sources().Dated, "3,386 nuclides", "244 stable and 179 with no half-life", "the 3 with no proton", "not fit for"} {
		if !strings.Contains(nuclides, want) {
			t.Errorf("the nuclides' page lacks %q", want)
		}
	}
	has(t, phases, "CoolProp", "MIT licence", "International Association for the Properties of Water and Steam", "Helium-4 from 2.1768 K", "No figures"[3:])
	has(t, materials, "CC BY-SA 4.0", "Crystallography Open Database", "public domain", "142 pm")
}

// FR-002 and FR-003: each page's heading, kind of figure and credit.
func TestTheFrame(t *testing.T) {
	t.Parallel()
	d := opened()
	check := func(title, kind string, credits ...string) {
		t.Helper()
		same(t, "the title", d.Head().Title, title)
		same(t, "the head", d.Head(), atlas.Head{Subject: int(d.Page().Subject), Title: title, Kind: kind, Credit: d.Head().Credit, Inner: d.Inner(), Notes: d.NotesLabel()})
		same(t, "the kind", d.Head().Kind, kind)
		for _, c := range credits {
			if !strings.Contains(d.Head().Credit, c) {
				t.Errorf("%q does not name %q", d.Head().Credit, c)
			}
		}
	}
	d.Show(Elements)
	check("Elements", "Measured", "Wikipedia, CC BY-SA 4.0")
	d.OpenElement(118)
	check("Elements", "Estimated", "Wikipedia", "IAEA")
	d.Beside(1, 6)
	check("Two elements", "Measured", "Wikipedia")
	d.Show(Nuclides)
	check("Nuclides", "Evaluated", "IAEA LiveChart of Nuclides")
	d.OpenNuclide()
	check("Nuclides", "Evaluated", "IAEA", "Wikipedia")
	d.Show(Phases)
	check("Phases", "Worked out", "CoolProp, MIT licence", "papers named on each page")
	d.OpenSubstance(water)
	check("Phases", "Worked out", "Wagner", "CoolProp")
	same(t, "the article", d.Article(), "Water")
	d.Show(Materials)
	check("Materials", "Measured", "authors are named")
	d.OpenMaterial(0)
	check("Materials", "Measured", "Arblaster, 2018", "Wikipedia, CC BY-SA 4.0")
	d.BesideMaterial(1, 1)
	check("Two materials", "Measured", "Wikipedia")
}
