package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

// RankChoice is a figure the materials can be ranked by.
type RankChoice struct {
	By    int // its kind
	Label string
	On    bool
}

// Bar is a material in a ranking. Size is its figure as a part of Most.
type Bar struct {
	At          int
	Name, Value string
	Size        float64
}

// RankedPage is a family's materials, else all of them, as bars in order of a figure
// (FR-204). Most is the largest figure in the unit they are ranked in; Seen the part of the
// scale that is light we can see, nothing unless they are ranked by band gap.
type RankedPage struct {
	Title  string
	By     []RankChoice
	Bars   []Bar
	Seen   [2]float64
	Notes  []string
	Whole  bool
	Family string
}

// rankedIn is the unit each kind of figure is ranked in; one in another is left
// out except for a temperature in degrees Celsius (FR-082).
var rankedIn = map[facts.Kind]string{
	facts.Density: "kg/m³", facts.Hardness: "on Mohs' scale", facts.Melting: "K", facts.Conductivity: "W/(m·K)", facts.Gap: "eV", facts.Refraction: "",
	facts.Mobility: "cm²/(V·s)", facts.Stiffness: "GPa",
}

const (
	// photon is a wavelength in nm times its energy in eV: Planck's constant times
	// the speed of light, exact since 2019.
	photon = 1239.841984
	// What we see is from violet to red, in nm.
	violet, red = 380, 750
	mostChoices = 6
)

// rank is a material's first figure of a kind to rank it by, as the source has it
// and in the kind's unit; false where there is none.
func rank(m *materials.Material, by facts.Kind) (f facts.Fact, size float64, ok bool) {
	if m.Structure.Shape == solid.Sheet {
		return f, 0, false
	}
	for _, f = range m.Figures {
		if f.Of != by {
			continue
		}
		size, ok = f.Size()
		if ok && by == facts.Melting && f.Unit == "°C" {
			return f, size + freezing.Float(), true
		}
		if ok && f.Unit == rankedIn[by] {
			return f, size, true
		}
	}
	return f, 0, false
}

// ranked are the places of the materials a ranking is of.
func (d *Desk) ranked() (out []int) {
	if at := d.page.Materials; !at.Whole {
		return d.families[at.Family]
	}
	for _, of := range d.families {
		out = append(out, of...)
	}
	return out
}

// choices are the kinds that most of some materials have a figure of, in the order
// of the kinds. Among all of them stiffness gives its place to the band gap (FR-172).
func (d *Desk) choices(of []int) (out []facts.Kind) {
	many := map[facts.Kind]int{}
	for by := range rankedIn {
		if by == facts.Stiffness && d.page.Materials.Whole {
			continue
		}
		for _, i := range of {
			if _, _, ok := rank(&d.Materials[i], by); ok {
				many[by]++
			}
		}
		if many[by] > 0 {
			out = append(out, by)
		}
	}
	slices.SortFunc(out, func(a, b facts.Kind) int { return cmp.Or(many[b]-many[a], int(a-b)) })
	out = out[:min(mostChoices, len(out))]
	slices.Sort(out)
	return out
}

// Rank shows a family's materials, else all of them, ranked by the figure its list
// says of each.
func (d *Desk) Rank(whole bool) {
	at := &d.page.Materials
	at.View, at.Whole, at.By = RankedMaterials, whole, facts.Melting
	if !whole {
		at.By = families[at.Family].says
	}
}

// RankBy changes the figure.
func (d *Desk) RankBy(by int) { d.page.Materials.By = facts.Kind(by) }

// TheRanking is the page of the materials ranked (FR-204).
func (d *Desk) TheRanking() RankedPage {
	at, of := d.page.Materials, d.ranked()
	page := RankedPage{Title: "All materials", Whole: at.Whole, Family: families[at.Family].name}
	if !at.Whole {
		page.Title = page.Family
	}
	by := d.choices(of)
	if !slices.Contains(by, at.By) {
		at.By = by[0]
	}
	page.Title += " by " + rankedAs[at.By]
	for _, k := range by {
		page.By = append(page.By, RankChoice{int(k), kinds[k].brief, k == at.By})
	}
	without, sheets := 0, 0
	for _, i := range of {
		m := &d.Materials[i]
		f, size, ok := rank(m, at.By)
		switch _, has := facts.Find(m.Figures, at.By); {
		case ok:
			page.Bars = append(page.Bars, Bar{i, m.Name, f.String(), size})
		case has && m.Structure.Shape == solid.Sheet:
			sheets++
		default:
			without++
		}
	}
	slices.SortStableFunc(page.Bars, func(a, b Bar) int { return cmp.Compare(a.Size, b.Size) })
	most := page.Bars[len(page.Bars)-1].Size
	for i := range page.Bars {
		page.Bars[i].Size /= most
		page.Bars[i].Value = strings.TrimSuffix(page.Bars[i].Value, " "+rankedIn[facts.Hardness])
	}
	if at.By == facts.Gap {
		page.Seen = [2]float64{min(1, photon/red/most), min(1, photon/violet/most)}
		page.Notes = append(page.Notes, "Light can lift an electron over a gap smaller than its own energy.")
	}
	if without > 0 {
		page.Notes = append(page.Notes, fmt.Sprintf("Without this figure: %d.", without))
	}
	if sheets > 0 {
		page.Notes = append(page.Notes, "Graphene is a sheet, so it is not set beside solids.")
	}
	return page
}

// rankedAs is each kind inside a title.
var rankedAs = map[facts.Kind]string{
	facts.Density: "density", facts.Hardness: "hardness", facts.Melting: "melting point", facts.Conductivity: "heat conducted", facts.Gap: "band gap",
	facts.Refraction: "how they bend light", facts.Mobility: "electrons' mobility", facts.Stiffness: "stiffness",
}
