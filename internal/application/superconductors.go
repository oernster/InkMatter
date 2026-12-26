package application

import (
	"fmt"
	"slices"
	"strings"

	"inkmatter/internal/domain/superconductors"
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/passage"
)

// SuperconductorsView is a page about superconductors.
type SuperconductorsView int

const (
	AllSuperconductors SuperconductorsView = iota // by temperature
	SuperconductorFamily
	SuperconductorYears
	OneSuperconductor
	SuperconductorReports
	superconductorsViews
)

// SuperconductorsAt is where the reader is among them: the one chosen and the
// family whose list is showing.
type SuperconductorsAt struct {
	View   SuperconductorsView
	Of     int
	Family superconductors.Family
}

// SuperconductorsTile is what stands on the subject's tile, whose drawing shows
// nothing of any one of them.
type SuperconductorsTile struct{}

// superconductorsTopic is the desk as this subject uses it.
type superconductorsTopic struct{ *Desk }

// superconductorKey starts the key of notes about one.
const superconductorKey = "superconductor-"

// superconductorFamilies are the families as the keys have them; within is one's
// name inside a sentence.
var superconductorFamilies = [superconductors.Families]struct {
	ScaleKey
	within string
}{
	superconductors.Cuprate: {ScaleKey{"C", "Cuprates"}, "cuprate"}, superconductors.Iron: {ScaleKey{"I", "Iron-based"}, "iron-based"},
	superconductors.Hydride: {ScaleKey{"H", "Hydrides"}, "hydride"}, superconductors.Other: {ScaleKey{"O", "Others"}, "other"},
}

// SuperconductorKeys are what the colours of the families mean.
func SuperconductorKeys() (out []ScaleKey) {
	for _, f := range superconductorFamilies {
		out = append(out, f.ScaleKey)
	}
	return out
}

func (d *Desk) superconductor() *superconductors.One {
	return &d.Superconductors.All[d.page.Superconductors.Of]
}

func (t superconductorsTopic) Heading() string { return Superconductors.String() }
func (t superconductorsTopic) Basis() string   { return measured }

func (t superconductorsTopic) Credits() string {
	const (
		list    = "Wikipedia, CC BY-SA 4.0."
		reports = "Figures: NIMS SuperCon Datasheet, 2024, CC BY 4.0."
	)
	switch t.page.Superconductors.View {
	case SuperconductorYears:
		return reports + " Retractions: " + list
	case OneSuperconductor:
		return reports + " List and words: " + list
	case SuperconductorReports:
		return reports
	}
	return "Figures: " + list
}

// one reports whether the page is about one of them.
func (at SuperconductorsAt) one() bool {
	return at.View == OneSuperconductor || at.View == SuperconductorReports
}

func (t superconductorsTopic) Reading() string {
	if t.page.Superconductors.one() {
		return t.superconductorWords().Article
	}
	return "Superconductivity"
}

func (t superconductorsTopic) Mend(p *Page) {
	at := &p.Superconductors
	if at.View < 0 || at.View >= superconductorsViews || at.Of < 0 || at.Of >= len(t.Superconductors.All) || at.Family < 0 || at.Family >= superconductors.Families {
		*at = SuperconductorsAt{}
	}
}

func (t superconductorsTopic) Enter() { t.page.Superconductors.View = AllSuperconductors }
func (t superconductorsTopic) Lead()  { t.Enter() }

func (t superconductorsTopic) Step(n int) {
	at := &t.page.Superconductors
	of := t.Superconductors.Order(anySuperconductor)
	if i := slices.Index(of, at.Of) + n; at.View == OneSuperconductor && i >= 0 && i < len(of) {
		at.Of = of[i]
	}
}

func anySuperconductor(*superconductors.One) bool { return true }

func (t superconductorsTopic) Called() string {
	switch at := t.page.Superconductors; at.View {
	case SuperconductorFamily:
		return "Superconductors: " + strings.ToLower(superconductorFamilies[at.Family].Name)
	case SuperconductorYears:
		return "Superconductors by year"
	case OneSuperconductor:
		return t.superconductor().Name
	case SuperconductorReports:
		return t.superconductor().Name + ", every report"
	}
	return "Superconductors by temperature"
}

func (t superconductorsTopic) Matter() (atlas.Thing, bool) {
	o := t.superconductor()
	return atlas.Thing{Key: superconductorKey + o.Key, Name: o.Name, Sort: "Superconductor"}, t.page.Superconductors.one()
}

func (t superconductorsTopic) Entries() (out []atlas.Findable[Page]) {
	for i, o := range t.Superconductors.All {
		out = append(out, atlas.Findable[Page]{Name: o.Name, Under: "Superconductor, " + o.Formula, Also: []string{o.Formula},
			Page: Page{Subject: Superconductors, Superconductors: SuperconductorsAt{View: OneSuperconductor, Of: i, Family: o.Family}}})
	}
	return out
}

// superconductorWords are what is said of the one chosen: its own words, else
// those of the element or the material it is.
func (d *Desk) superconductorWords() passage.Passage {
	o := d.superconductor()
	if o.Element != "" {
		return d.Book.Elements[o.Element]
	}
	for i := range d.Materials {
		if d.Materials[i].Key == o.Material {
			return d.wordsOf(&d.Materials[i])
		}
	}
	return o.Words
}

func (t superconductorsTopic) Behind() (heading string, words []string) {
	all := t.Superconductors
	dots, over, before := all.Dots(yearsFrom)
	claims := len(all.Order(func(o *superconductors.One) bool { return o.Retracted != 0 }))
	return "Superconductors: measured", []string{
		"The list: Wikipedia's List of superconductors, High-temperature superconductivity, Cuprate superconductor, Iron-based superconductor and Room-temperature superconductor, under CC BY-SA 4.0, each at a recorded revision. Its temperatures and pressures are as those pages give them; where they name no pressure none is stated.",
		"The reports: the SuperCon Datasheet of the National Institute for Materials Science, Japan, version 240322 of 22 March 2024, doi 10.48505/nims.4487, under CC BY 4.0. Its file OAndM is the one used.",
		fmt.Sprintf("Among the years stand %s reports from %d on. %d higher than the highest demonstrated for their family are left out; so are %d from before %d, %d of 0 kelvin and %d without a year. A report's family is told by the elements in its formula.",
			atlas.Count(len(dots)), yearsFrom, over, before, yearsFrom, all.Zero, all.Undated),
		fmt.Sprintf("Retracted means that the paper was withdrawn. %d such claims are shown, each with that word; neither counts as the highest of its family.", claims),
		"A superconductor's reports are those of its own formula. Where the amount of an element varies, as oxygen does in the cuprates, every amount is counted and the page says so. The table does not tell forms such as α and β apart. The middle one of an even number is the lower of the two.",
		"The field at 0 kelvin is the table's upper critical field where it gives one in tesla, the middle of them where there are several. The curve is worked out from it: it falls with the square of the temperature. Real ones differ a little.",
		fromWords,
	}
}

func (d *Desk) superconductorsTile() SuperconductorsTile { return SuperconductorsTile{} }

// ListSuperconductors shows them by temperature, of one family where family is one.
func (d *Desk) ListSuperconductors(family int) {
	at := &d.page.Superconductors
	at.View = AllSuperconductors
	if family >= 0 {
		at.View, at.Family = SuperconductorFamily, superconductors.Family(family)
	}
}

// SuperconductorsByYear shows the reports by year.
func (d *Desk) SuperconductorsByYear() { d.page.Superconductors.View = SuperconductorYears }

// OpenSuperconductor shows one's own page; its family's list is the next opened.
func (d *Desk) OpenSuperconductor(i int) {
	d.page.Subject = Superconductors
	d.page.Superconductors = SuperconductorsAt{View: OneSuperconductor, Of: i, Family: d.Superconductors.All[i].Family}
}

// EveryReport shows every report of the one chosen.
func (d *Desk) EveryReport() { d.page.Superconductors.View = SuperconductorReports }

// The scale of the list, in kelvin.
const (
	superconductorsTo   = 300
	superconductorsEach = 100
)

// TheSuperconductors is the list by temperature (FR-120, FR-121). Family is the one
// it is of, NoRow for all.
func (d *Desk) TheSuperconductors() (page ScaledPage, family int) {
	at := d.page.Superconductors
	keep, family := anySuperconductor, NoRow
	page = ScaledPage{Title: "Resistance gone below", Keys: SuperconductorKeys(), Last: NoRow}
	if at.View == SuperconductorFamily {
		family = int(at.Family)
		keep = func(o *superconductors.One) bool { return o.Family == at.Family }
	}
	for k := 0; k <= superconductorsTo; k += superconductorsEach {
		page.Ticks = append(page.Ticks, Tick{float64(k) / superconductorsTo, atlas.Count(k) + kelvin})
	}
	for _, i := range d.Superconductors.Order(keep) {
		o := &d.Superconductors.All[i]
		r := ScaledRow{At: i, Name: o.Name, Formula: o.Formula, Aside: o.Pressure, Of: int(o.Family), Value: spanned(o.Low, o.High, kelvin, inDecimal),
			Low: o.Low.Float() / superconductorsTo, High: o.High.Float() / superconductorsTo, Standing: "demonstrated"}
		if r.Withdrawn = o.Retracted != 0; r.Withdrawn {
			r.Standing = "retracted"
		}
		if i == at.Of {
			page.Last = len(page.Rows)
		}
		page.Rows = append(page.Rows, r)
	}
	return page, family
}
