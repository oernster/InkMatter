package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/materials"
)

// materialsTopic is the desk as this subject uses it.
type materialsTopic struct{ *Desk }

// materialKey starts the key of notes about a material.
const materialKey = "material-"

func (t materialsTopic) Heading() string {
	if t.page.Materials.View == TwoMaterials {
		return "Two materials"
	}
	return Materials.String()
}

func (t materialsTopic) Basis() string { return measured }

func (t materialsTopic) Credits() string {
	switch t.page.Materials.View {
	case AllMaterials:
		return "Structures: their authors are named on each material's page."
	case RankedMaterials:
		return "Figures: " + fromWikipedia + " Each figure's conditions are on its material's page."
	case OneMaterial:
		if by := t.material().Structure.By; by != "" {
			return "Structure: " + by + ". Figures and words: " + fromWikipedia
		}
		return "Figures and words: " + fromWikipedia
	}
	return "Figures: " + fromWikipedia
}

func (t materialsTopic) Reading() string { return t.wordsOf(t.material()).Article }
func (t materialsTopic) Mend(p *Page)    { p.Materials = t.usableMaterials(p.Materials) }
func (t materialsTopic) Enter()          { t.page.Materials.View = AllMaterials }

// Lead goes from a material to its family's list.
func (t materialsTopic) Lead() {
	at := &t.page.Materials
	if at.View == OneMaterial || at.View == AllOfMaterial {
		at.View, at.Family = OneFamily, t.material().Family
		return
	}
	at.View = AllMaterials
}

// Step goes n places on in the family of the one showing.
func (t materialsTopic) Step(n int) {
	at := &t.page.Materials
	of := t.families[t.material().Family]
	if i := slices.Index(of, at.Of) + n; i >= 0 && i < len(of) {
		at.Of = of[i]
	}
}

func (t materialsTopic) Called() string {
	at, one := t.page.Materials, t.material().Name
	switch at.View {
	case AllMaterials:
		return "The materials"
	case TwoMaterials:
		return one + " beside " + within(&t.Materials[at.Also])
	case OneFamily:
		return families[at.Family].name
	case AllOfMaterial:
		return allOf(one)
	case RankedMaterials:
		return t.TheRanking().Title
	}
	return one
}

func (t materialsTopic) Matter() (atlas.Thing, bool) {
	m, view := t.material(), t.page.Materials.View
	return atlas.Thing{Key: materialKey + m.Key, Name: m.Name, Sort: "Material"}, view == OneMaterial || view == AllOfMaterial
}

// Entries are none: Find looks through the materials itself.
func (t materialsTopic) Entries() []atlas.Findable[Page] { return nil }

func (t materialsTopic) Keyed(key string) (p Page, ok bool) {
	i := slices.IndexFunc(t.Materials, func(m materials.Material) bool { return materialKey+m.Key == key })
	if i < 0 {
		return p, false
	}
	at := t.on(t.page)
	at.OpenMaterial(i)
	return at.page, true
}

func (t materialsTopic) Behind() (heading string, words []string) {
	return "Materials: measured", []string{
		"Figures: Wikipedia's articles and data boxes, under CC BY-SA 4.0, each at a recorded revision. The digits are the source's; only the unit may differ by a power of ten.",
		"A figure of a solid can depend on its temperature, its purity and the direction it is measured in. What the source says of these stands beside the figure; where nothing does, it says nothing.",
		"Structures: the edges of the elements' cells are from Arblaster, 2018, as Wikipedia gives them. Those of gallium nitride, quartz and ice, with the places of their atoms, are from the Crystallography Open Database, whose files for them are in the public domain. Each page names the authors.",
		"For the others the edges are those of the material's own data box and the atoms stand as in every crystal of the kind it names, such as rock salt. Each was checked against its density. Where that could not be done, the atoms are not drawn.",
		"The edge of graphene's pattern is worked out from the 142 pm between its atoms. A molecule of C₆₀ is drawn with all its joins alike at their average; in truth those between two hexagons are a little shorter.",
		"A line between two balls joins neighbours. It is not drawn in the metals, whose outer electrons belong to the whole crystal.",
		"Each structure is that of the pure solid at the temperature named. Iron and titanium change theirs when hot, as do quartz and ice under other conditions.",
		fromWords,
	}
}
