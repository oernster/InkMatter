package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/letters"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/nuclides"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the fundamental properties of matter"

// What the pages say.
const (
	NoteKept    = "This page is kept."
	NoteNotKept = "The bookmarks could not be saved."

	KeepLabel      = "Keep this page"
	BookmarksTitle = "Bookmarks"
	NoBookmarks    = "No pages are kept yet."
	FiguresName    = "About these figures"
	FindTitle      = "Find anything in the atlas"
	ShowTitle      = "Colour the table by"
	Schematic      = "Schematic: how many electrons each shell holds. They do not travel on such rings."
	InNature       = "Found in nature"
	NoneInNature   = "No share in nature is listed."
	TowersNote     = "Each slab is one nuclide, the lightest at the bottom. Tap a tower to see it on its own."
	TowerNote      = "The lightest nuclide is at the bottom. Tap one to read about it."
	PiecesNote     = "The lightest is at the bottom left. Tap one to read about it."
	PiecesShort    = "Lightest at the bottom left."
	ChartHint      = "Tap the chart for a closer look, with names and half-lives."
	ChartNote      = "Each square is one sort of nucleus. The heaviest need many more neutrons than protons to hold together."
	CurveTitle     = "Share left of a great many nuclei"
	Chance         = "Nobody can say when any one nucleus will decay."
	PickRegion     = "Whose nuclides?"

	notKnown    = "not known"
	notListed   = "not listed"
	neutronName = "Neutron"
)

// Kinds of figure (FR-002).
const (
	measured  = "Measured"
	evaluated = "Evaluated"
	estimated = "Estimated"
	workedOut = "Worked out"
)

var subjectNames = [subjects]string{Elements: "Elements", Nuclides: "Nuclides", Phases: "Phases", Materials: "Materials",
	Superconductors: "Superconductors", Spectra: "Spectra", Crystals: "Crystals", Electromagnetism: "Electromagnetism", Extremes: "Extreme phases", Molecules: "Molecules"}

func (s Subject) String() string { return subjectNames[s] }

// Title is the heading of the page showing.
func (d *Desk) Title() string {
	if t := d.topic(d.page.Subject); t != nil {
		return t.title()
	}
	switch at := d.page; {
	case at.Subject == Elements && at.Elements.View == TwoElements:
		return "Two elements"
	case at.Subject == Materials && at.Materials.View == TwoMaterials:
		return "Two materials"
	}
	return d.page.Subject.String()
}

// Kind is what stands behind the figures showing. An element most of whose
// figures nobody has measured says so.
func (d *Desk) Kind() string {
	if t := d.topic(d.page.Subject); t != nil {
		return t.kind()
	}
	switch d.page.Subject {
	case Nuclides:
		return evaluated
	case Phases:
		return workedOut
	case Materials:
		return measured
	}
	sure, unsure := 0, 0
	for _, v := range d.chosen().Figures {
		switch {
		case !v.Known():
		case v.Said == "":
			sure++
		default:
			unsure++
		}
	}
	if v := d.page.Elements.View; (v == OneElement || v == AllOfElement) && unsure > sure {
		return estimated
	}
	return measured
}

// Credit names the sources of the page showing (FR-003).
func (d *Desk) Credit() string {
	const (
		wikipedia = "Wikipedia, CC BY-SA 4.0."
		iaea      = "IAEA LiveChart of Nuclides, "
		coolprop  = "Coefficients: CoolProp, MIT licence."
	)
	if t := d.topic(d.page.Subject); t != nil {
		return t.credit()
	}
	switch {
	case d.page.Subject == Phases && (d.page.Phases.View == AllSubstances || d.page.Phases.View == AllDiagrams):
		return "Equations of state from the papers named on each page. " + coolprop
	case d.page.Subject == Phases && d.page.Phases.View == AllOfSubstance:
		return "By " + d.papers() + ". " + coolprop
	case d.page.Subject == Phases:
		return "Equation of state: " + d.substance().Paper + ". " + coolprop
	case d.page.Subject == Materials && d.page.Materials.View == AllMaterials:
		return "Structures: their authors are named on each material's page."
	case d.page.Subject == Materials && d.page.Materials.View == RankedMaterials:
		return "Figures: " + wikipedia + " Each figure's conditions are on its material's page."
	case d.page.Subject == Materials && d.page.Materials.View != OneMaterial:
		return "Figures: " + wikipedia
	case d.page.Subject == Materials:
		if by := d.material().Structure.By; by != "" {
			return "Structure: " + by + ". Figures and words: " + wikipedia
		}
		return "Figures and words: " + wikipedia
	case d.page.Subject == Elements && (d.page.Elements.View == OneElement || d.page.Elements.View == AllOfElement):
		return "Figures and words: " + wikipedia + " Shares in nature: IAEA."
	case d.page.Subject == Elements:
		return "Figures: " + wikipedia
	case d.page.Nuclides.View == AllOfNuclide || d.page.Nuclides.View == ItsChain:
		return "Figures: " + iaea + d.Dated + "."
	case d.page.Nuclides.View == OneNuclide:
		return "Figures: " + iaea + d.Dated + ". Words: " + wikipedia
	}
	return "Nuclides: " + iaea + d.Dated + "."
}

// papers are those the figures of the substance chosen are by, each once.
func (d *Desk) papers() string {
	s := d.substance()
	all := []string{s.Paper}
	for _, by := range []string{s.Viscosity.Paper, s.Conductivity.Paper} {
		if by != "" && !slices.Contains(all, by) {
			all = append(all, by)
		}
	}
	return strings.Join(all, "; ")
}

// FrontPage is what the front page's tiles show: the towers, water's phases and a
// crystal of salt.
type FrontPage struct {
	Towers  TowersPage
	Diagram Diagram
	Solid   Solid

	Superconductors  SuperconductorsTile
	Spectra          SpectraTile
	Crystals         CrystalsTile
	Electromagnetism ElectromagnetismTile
	Extremes         ExtremesTile
	Molecules        MoleculesTile
}

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	const water, salt = 0, 12 // among the substances and the materials
	return FrontPage{
		Towers: d.TheTowers(), Diagram: d.diagram(water), Solid: d.solid(salt),
		Superconductors:  d.superconductorsTile(),
		Spectra:          d.spectraTile(),
		Crystals:         d.crystalsTile(),
		Electromagnetism: d.electromagnetismTile(),
		Extremes:         d.extremesTile(),
		Molecules:        d.moleculesTile(),
	}
}

// Head is what stands round the page showing. Inner is whether another page of its
// subject leads to it; Notes is what the control that opens them says, if any.
type Head struct {
	Subject             Subject
	Title, Kind, Credit string
	Inner               bool
	Notes               string
}

// Head is that of the page showing.
func (d *Desk) Head() Head {
	return Head{Subject: d.page.Subject, Title: d.Title(), Kind: d.Kind(), Credit: d.Credit(), Inner: d.Inner(), Notes: d.NotesLabel()}
}

// Row is a figure with its name; Note is a smaller line beside the name, such as
// the form it is of. Short is the value with less said, for where the whole does
// not fit.
type Row struct{ Label, Note, Value, Short string }

func row(label, value string) Row { return Row{Label: label, Value: value, Short: value} }

// Listed is a line of a list: At is what to open.
type Listed struct {
	At          int
	Name, Under string
	Removable   bool
}

// Bookmarks are the pages kept, the latest first (FR-006). Keeps is false on
// the front page, which is not one to keep.
func (d *Desk) Bookmarks() (rows []Listed, keeps bool) {
	for i, m := range d.marks {
		rows = append(rows, Listed{At: i, Name: d.nameOf(m), Under: m.Subject.String(), Removable: true})
	}
	return rows, d.page.Subject != Front
}

func (d *Desk) nameOf(m Page) string {
	if t := d.on(m).topic(m.Subject); t != nil {
		return t.name()
	}
	switch m.Subject {
	case Phases:
		return d.nameOfPhases(m.Phases)
	case Materials:
		return d.nameOfMaterials(m.Materials)
	case Elements:
		at := m.Elements
		one := d.Table.Of(at.Element).Name
		switch at.View {
		case OneElement:
			return one
		case AllOfElement:
			return allOf(one)
		case TwoElements:
			return one + " beside " + d.Table.Of(at.Also).Lower()
		}
		return "The table by " + properties[at.Property].inside
	}
	at := m.Nuclides
	switch at.View {
	case Towers:
		return "Towers on the periodic table"
	case WholeChart:
		return "The whole chart"
	case Closer:
		return "The chart round " + d.lower(at.Z, at.N)
	case AllOfNuclide:
		return allOf(d.name(at.Z, at.N))
	case ItsChain:
		return "What " + d.lower(at.Z, at.N) + " becomes"
	case OneTower:
		return d.Table.Of(at.Z).Name + "'s tower"
	}
	return d.name(at.Z, at.N)
}

// allOf is what a bookmark of every figure of a thing is called.
func allOf(name string) string { return name + ", every figure" }

func (d *Desk) nameOfPhases(at PhasesAt) string {
	s := &d.Fluids[at.Of]
	switch {
	case at.View == AllSubstances:
		return "Where each can be a liquid"
	case at.View == AllDiagrams:
		return "The phase diagrams"
	case at.View == AllOfSubstance:
		return allOf(s.Name)
	case at.View == OneSubstance:
		return s.Name + " at a state"
	case at.Warm:
		return s.Name + " at one temperature"
	}
	return s.Name + " at one pressure"
}

func (d *Desk) nameOfMaterials(at MaterialsAt) string {
	one := d.Materials[at.Of].Name
	switch at.View {
	case AllMaterials:
		return "The materials"
	case TwoMaterials:
		return one + " beside " + within(&d.Materials[at.Also])
	case OneFamily:
		return families[at.Family].name
	case AllOfMaterial:
		return allOf(one)
	case RankedMaterials:
		at := Desk{Sources: d.Sources, families: d.families, page: Page{Materials: at}}
		return at.TheRanking().Title
	}
	return one
}

// mostLetters is the longest a search may be.
const mostLetters = 24

// Entered is what has been typed once a key is tapped.
func Entered(typed, types string, deletes bool) string {
	return letters.Entered(typed, types, deletes, mostLetters)
}

// Count is a number with commas between its thousands.
func Count(n int) string { return figures.Decimal{Digits: int64(n)}.String() }

// name is what a nuclide is called: its element's name and its mass number.
func (d *Desk) name(z, n int) string {
	switch {
	case z == 0 && n == 1:
		return neutronName
	case z == 0:
		return strconv.Itoa(n) + " neutrons"
	}
	return d.Table.Of(z).Name + "-" + strconv.Itoa(z+n)
}

// lower is a nuclide's name inside a sentence.
func (d *Desk) lower(z, n int) string {
	if z == 0 {
		return strings.ToLower(d.name(z, n))
	}
	return d.Table.Of(z).Lower() + "-" + strconv.Itoa(z+n)
}

// symbol is a nuclide's short name.
func (d *Desk) symbol(z, n int) string {
	switch {
	case z == 0 && n == 1:
		return "n"
	case z == 0:
		return strconv.Itoa(n) + "n"
	}
	return d.Table.Of(z).Symbol + "-" + strconv.Itoa(z+n)
}

// BandWords are what each colour of half-life means: on a key and in short.
var BandWords = [nuclides.BandCount]struct{ Long, Short string }{
	{"Stable", "stable"}, {"Over 1 million years", "over 1 My"}, {"1 year to 1 million", "over 1 y"}, {"1 day to 1 year", "over 1 d"},
	{"1 hour to 1 day", "over 1 h"}, {"1 minute to 1 hour", "over 1 min"}, {"1 second to 1 minute", "over 1 s"},
	{"Under 1 second", "under 1 s"}, {"Not known", notKnown},
}

// wording is how a property is written: Label beside its figure, Inside in a
// sentence, Title over its key with its scale and conditions (FR-023), Unit after
// a figure.
type wording struct{ label, inside, title, unit string }

const kelvin, molar = " K", " kJ/mol"

var properties = [elements.Properties]wording{
	elements.Families:     {"Family", "family", "Family", ""},
	elements.Blocks:       {"Block", "block", "Block: the last electrons' sort of shell", ""},
	elements.Weight:       {"Atomic weight", "atomic weight", "Standard atomic weight", ""},
	elements.Negativity:   {"Electronegativity", "electronegativity", "Electronegativity, Pauling's scale", ""},
	elements.Ionisation:   {"First ionisation", "first ionisation", "First ionisation energy in kJ/mol", molar},
	elements.Affinity:     {"Electron affinity", "electron affinity", "Electron affinity in kJ/mol", molar},
	elements.Radius:       {"Covalent radius", "covalent radius", "Covalent radius in picometres", " pm"},
	elements.State:        {"State", "state", "State at 0 °C and 101,325 Pa", ""},
	elements.Melting:      {"Melting point", "melting point", "Melting point in kelvin", kelvin},
	elements.Boiling:      {"Boiling point", "boiling point", "Boiling point in kelvin", kelvin},
	elements.Density:      {"Density", "density", "Density in kg/m³", " kg/m³"},
	elements.Conductivity: {"Heat conducted", "heat conducted", "Heat conducted in W/(m·K)", " W/(m·K)"},
	elements.Year:         {"Known since", "year of discovery", "Year of discovery", ""},
}
