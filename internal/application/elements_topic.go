package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/elements"
)

// elementsTopic is the desk as this subject uses it.
type elementsTopic struct{ *Desk }

// elementKey is the key of notes about an element, by its number.
const elementKey = "element-%d"

// one reports whether the page is about one element.
func (at ElementsAt) one() bool { return at.View == OneElement || at.View == AllOfElement }

func (t elementsTopic) Heading() string {
	if t.page.Elements.View == TwoElements {
		return "Two elements"
	}
	return Elements.String()
}

// Basis says so where nobody has measured most of an element's figures.
func (t elementsTopic) Basis() string {
	sure, unsure := 0, 0
	for _, v := range t.chosen().Figures {
		switch {
		case !v.Known():
		case v.Said == "":
			sure++
		default:
			unsure++
		}
	}
	if t.page.Elements.one() && unsure > sure {
		return estimated
	}
	return measured
}

func (t elementsTopic) Credits() string {
	if t.page.Elements.one() {
		return "Figures and words: " + fromWikipedia + " Shares in nature: IAEA."
	}
	return "Figures: " + fromWikipedia
}

func (t elementsTopic) Reading() string { return t.Book.Elements[t.chosen().Symbol].Article }

func (t elementsTopic) Mend(p *Page) {
	e := &p.Elements
	if !t.Table.Has(e.Element) {
		*e = ElementsAt{Element: iron}
	}
	if !t.Table.Has(e.Also) {
		e.Also = 0
	}
	if e.Property < 0 || e.Property >= elements.Properties {
		e.Property = elements.Families
	}
	if e.View < 0 || e.View >= elementsViews || e.View == TwoElements && e.Also == 0 {
		e.View = TheTable
	}
}

func (t elementsTopic) Enter() { t.page.Elements.View = TheTable }
func (t elementsTopic) Lead()  { t.Enter() }

func (t elementsTopic) Step(n int) {
	if z := t.page.Elements.Element + n; t.Table.Has(z) {
		t.page.Elements.Element = z
	}
}

func (t elementsTopic) Called() string {
	at := t.page.Elements
	one := t.Table.Of(at.Element).Name
	switch at.View {
	case OneElement:
		return one
	case AllOfElement:
		return allOf(one)
	case TwoElements:
		return one + " beside " + t.Table.Of(at.Also).Lower()
	}
	return "The table by " + properties[at.Property].inside
}

func (t elementsTopic) Matter() (atlas.Thing, bool) {
	at := t.page.Elements
	return atlas.Thing{Key: fmt.Sprintf(elementKey, at.Element), Name: t.chosen().Name, Sort: "Element"}, at.one()
}

// Entries are none: Find looks through the elements itself.
func (t elementsTopic) Entries() []atlas.Findable[Page] { return nil }

func (t elementsTopic) Keyed(key string) (p Page, ok bool) {
	var z int
	if _, err := fmt.Sscanf(key, elementKey, &z); err != nil || !t.Table.Has(z) {
		return p, false
	}
	at := t.on(t.page)
	at.OpenElement(z)
	return at.page, true
}

func (t elementsTopic) Behind() (heading string, words []string) {
	none := func(p elements.Property) int { return t.Table.Shade(p).None }
	return "Elements: measured, unless a word beside the figure says otherwise", []string{
		"Source: Wikipedia's data box for each element and its tables of electron affinities, under CC BY-SA 4.0. Each figure is as written there, in SI units.",
		"A standard atomic weight is that of an element's ordinary materials beside a twelfth of carbon-12's. Where materials differ it is a range. An element with none shows the mass number of its longest-lived nuclide in brackets, which is not a weight.",
		"Electronegativity is on Pauling's scale. The radius is the covalent one; radii of other sorts are left out since they cannot be compared with it.",
		"The state is at 0 °C and 101,325 Pa. Melting and boiling points are at ordinary pressure; carbon, arsenic and red phosphorus turn from solid to gas there, so their pages give where they sublime.",
		"Where the source gives several forms of an element, the first one is used and named. Density says at what temperature it holds. Boron has none here, since the source gives only its liquid's.",
		"Predicted, calculated, estimated and extrapolated are the source's own words for a figure nobody has measured. No gap is filled from an element's neighbours.",
		fmt.Sprintf("Not known to the source: %d melting points, %d boiling points, %d electronegativities, %d electron affinities and %d heats conducted.",
			none(elements.Melting), none(elements.Boiling), none(elements.Negativity), none(elements.Affinity), none(elements.Conductivity)),
		"Authors sort the elements into families in different ways. Here the post-transition metals and the metalloids follow a common choice; the heaviest elements, whose chemistry is not known, have a family of their own.",
		"The rings of the drawing show how many electrons each shell holds. Electrons do not travel on rings.",
		"The shares in nature are those of the table of nuclides. " + fmt.Sprintf(fromIAEA, t.Dated),
		fromWords,
	}
}
