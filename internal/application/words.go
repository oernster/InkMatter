package application

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the fundamental properties of matter"

// What the pages say.
const (
	ShowTitle    = "Colour the table by"
	Schematic    = "Schematic: how many electrons each shell holds. They do not travel on such rings."
	InNature     = "Found in nature"
	NoneInNature = "No share in nature is listed."
	TowersNote   = "Each slab is one nuclide, the lightest at the bottom. Tap a tower to see it on its own."
	TowerNote    = "The lightest nuclide is at the bottom. Tap one to read about it."
	PiecesNote   = "The lightest is at the bottom left. Tap one to read about it."
	PiecesShort  = "Lightest at the bottom left."
	ChartHint    = "Tap the chart for a closer look, with names and half-lives."
	ChartNote    = "Each square is one sort of nucleus. The heaviest need many more neutrons than protons to hold together."
	CurveTitle   = "Share left of a great many nuclei"
	Chance       = "Nobody can say when any one nucleus will decay."
	PickRegion   = "Whose nuclides?"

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

// allOf is what a bookmark of every figure of a thing is called.
func allOf(name string) string { return name + ", every figure" }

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
	{"Under 1 second", "under 1 s"}, {"Not known", atlas.NotKnown},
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
