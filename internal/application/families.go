package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

// familyWords are what a family is called, the figure said of each in its list
// and the material on its tile, by its key.
type familyWords struct {
	name string
	says facts.Kind
	tile string
}

var families = [materials.Families]familyWords{
	materials.Metals:         {"Metals", facts.Melting, "copper"},
	materials.Semiconductors: {"Semiconductors", facts.Gap, "gallium-arsenide"},
	materials.Oxides:         {"Oxides", facts.Melting, "magnesium-oxide"},
	materials.Salts:          {"Salts", facts.Melting, "sodium-chloride"},
	materials.Ceramics:       {"Carbides, nitrides, borides", facts.Melting, "titanium-nitride"},
	materials.Minerals:       {"Minerals", facts.Hardness, "quartz"},
	materials.Carbon:         {"Carbon", facts.Density, "c60"},
	materials.Plastics:       {"Plastics and fibres", facts.Density, "polyethylene"},
}

// FamilyTile is a family on the page of them all. Solid is what is drawn on it;
// Chain says that a chain of carbons stands for it.
type FamilyTile struct {
	Name  string
	Many  int
	Solid Solid
	Chain bool
}

// FamiliesPage is the page of the families in their order. Asks is a question the
// material tapped in the end answers.
type FamiliesPage struct {
	Title string
	Tiles []FamilyTile
	Asks  string
}

// Listing is a material in its family's list with one figure of it.
type Listing struct {
	Solid
	Figure string
}

// FamilyPage is what is in a family. Chosen is the place of the material last
// looked at, 0 for one of another family.
type FamilyPage struct {
	Name, Many string
	Of         []Listing
	Chosen     int
	Asks       string
}

// byFamily are the places of each family's materials, by name.
func byFamily(all []materials.Material) (out [materials.Families][]int) {
	for i := range all {
		out[all[i].Family] = append(out[all[i].Family], i)
	}
	for _, of := range out {
		slices.SortStableFunc(of, func(a, b int) int { return strings.Compare(all[a].Name, all[b].Name) })
	}
	return out
}

// TheFamilies is the page of the families (FR-201).
func (d *Desk) TheFamilies() FamiliesPage {
	page := FamiliesPage{Title: fmt.Sprintf("%d materials in %d families", len(d.Materials), materials.Families)}
	for f, w := range families {
		of := d.families[f]
		tile := FamilyTile{Name: w.name, Many: len(of), Chain: materials.Family(f) == materials.Plastics}
		for _, i := range of {
			if d.Materials[i].Key == w.tile {
				tile.Solid = d.solid(i)
			}
		}
		page.Tiles = append(page.Tiles, tile)
	}
	return page
}

// FamiliesAsking are the families with the question whose place the material picked
// takes: 0 for the first of two and 1 for the second.
func (d *Desk) FamiliesAsking(which int) FamiliesPage {
	page := d.TheFamilies()
	page.Asks = d.asks(which)
	return page
}

func (d *Desk) asks(which int) string {
	at := d.page.Materials
	other := at.Of
	if which == 0 {
		other = at.Also
	}
	return "Which material beside " + within(&d.Materials[other]) + "?"
}

// TheFamily is the list of the family chosen (FR-201).
func (d *Desk) TheFamily() FamilyPage { return d.family(d.page.Materials.Family) }

// FamilyAsking is a family's list with the question the next one tapped answers.
func (d *Desk) FamilyAsking(f, which int) FamilyPage {
	page := d.family(materials.Family(f))
	page.Asks = d.asks(which)
	return page
}

func (d *Desk) family(f materials.Family) FamilyPage {
	of, w := d.families[f], families[f]
	page := FamilyPage{Name: w.name, Many: fmt.Sprintf("%d of them", len(of)), Chosen: max(0, slices.Index(of, d.page.Materials.Of))}
	for _, i := range of {
		page.Of = append(page.Of, Listing{d.solid(i), said(d.Materials[i].Figures, w.says)})
	}
	return page
}

// said is one figure in a few words: the one asked for, else the density, else
// nothing.
func said(all []facts.Fact, of facts.Kind) string {
	words := map[facts.Kind]string{facts.Melting: "melts at ", facts.Gap: "gap ", facts.Hardness: "hardness "}
	f, ok := facts.Find(all, of)
	switch {
	case ok && of == facts.Hardness:
		return words[of] + f.Value
	case ok:
		return words[of] + f.String()
	}
	f, _ = facts.Find(all, facts.Density)
	return f.String()
}

// OpenFamily shows a family's list.
func (d *Desk) OpenFamily(f int) {
	at := &d.page.Materials
	at.View, at.Family = OneFamily, materials.Family(f)
}

// first is the page that leads to the one showing: a material's is its family's
// list, every other's the families.
func (at *MaterialsAt) first(all []materials.Material) {
	if at.View == OneMaterial || at.View == AllOfMaterial {
		at.View, at.Family = OneFamily, all[at.Of].Family
		return
	}
	at.View = AllMaterials
}

// moveMaterial goes n places on in the family of the one showing.
func (d *Desk) moveMaterial(n int) {
	at := &d.page.Materials
	of := d.families[d.material().Family]
	if i := slices.Index(of, at.Of) + n; i >= 0 && i < len(of) {
		at.Of = of[i]
	}
}

// fewest is how many figures a material's first page has where its source gives as
// many; atMost is the longest of the fillers, in letters, that has a line to itself;
// fill are those that make up the number where the usual ones do not.
const (
	fewest = 6
	atMost = 40
)

var fill = []facts.Kind{
	facts.MolarMass, facts.Boiling, facts.BreaksUp, facts.Sublimes, facts.HeatCapacity, facts.Formation, facts.Entropy, facts.Magnetism, facts.Tensile,
	facts.Lustre, facts.Streak, facts.Clarity, facts.Dielectric, facts.FreeEnergy, facts.Susceptibility, facts.Looks, facts.Dissolves, facts.SpaceGroup,
}

// foremost are the figures of a material's first page: those of the usual kinds,
// one of each where there are many, else with others.
func foremost(all []facts.Fact) (out []facts.Fact) {
	var usual, one []facts.Fact
	for _, f := range all {
		if f.Of > facts.Across {
			continue
		}
		usual = append(usual, f)
		if _, has := facts.Find(one, f.Of); !has {
			one = append(one, f)
		}
	}
	out = usual
	if len(usual) > fewest {
		out = one[:min(fewest, len(one))]
	}
	for _, k := range fill {
		if f, ok := facts.Find(all, k); ok && utf8.RuneCountInString(f.String()+f.Note) <= atMost && len(out) < fewest {
			out = append(out, f)
		}
	}
	return out
}

// TheMaterialSheet is every figure of the material chosen (FR-202).
func (d *Desk) TheMaterialSheet() SheetPage {
	m := d.material()
	var own [headings][]Row
	if _, has := facts.Find(m.Figures, facts.Edge); !has && m.Structure.Shape != materials.Undrawn {
		own[ofCrystal] = d.structure(m)
	}
	return SheetPage{Name: m.Name, Symbol: m.Formula, Under: everyFigure, Groups: grouped(own, m.Figures), Back: "Its atoms", At: d.page.Materials.Of}
}
