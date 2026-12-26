package application

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

// ElectromagnetismView is a page about electromagnetism.
type ElectromagnetismView int

const (
	Conducting ElectromagnetismView = iota // by resistivity
	Magnetism                              // by how warm their order lasts
	electromagnetismViews
)

// ElectromagnetismAt is where the reader is in it. Found is the row a search led
// to, counted from 1; 0 for none.
type ElectromagnetismAt struct {
	View  ElectromagnetismView
	Found int
}

// ElectromagnetismTile is what stands on the subject's tile, whose drawing shows
// nothing of any one material.
type ElectromagnetismTile struct{}

// electromagnetismTopic is the desk as this subject uses it.
type electromagnetismTopic struct{ *Desk }

var (
	conductorKeys = []ScaleKey{electromagnetism.Metal: {"M", "Metal"}, electromagnetism.Between: {"B", "Between"}, electromagnetism.Insulator: {"I", "Insulator"}}
	magnetKeys    = []ScaleKey{electromagnetism.Ferro: {"", "ferro"}, electromagnetism.Ferri: {"", "ferri"}, electromagnetism.Antiferro: {"", "antiferro"}, electromagnetism.Unknown: {"", "kind not known"}}
)

func (t electromagnetismTopic) Heading() string { return Electromagnetism.String() }
func (t electromagnetismTopic) Basis() string   { return measured }

func (t electromagnetismTopic) Credits() string {
	const from = "Figures: Wikipedia, CC BY-SA 4.0."
	if t.page.Electromagnetism.View == Conducting {
		return from + " Near 20 °C unless a word beside the bar says otherwise."
	}
	return from
}

func (t electromagnetismTopic) Reading() string {
	if t.page.Electromagnetism.View == Magnetism {
		return "Curie temperature"
	}
	return "Electrical resistivity and conductivity"
}

func (t electromagnetismTopic) Mend(p *Page) {
	at := &p.Electromagnetism
	many := len(t.Electromagnetism.Conductors)
	if at.View == Magnetism {
		many = len(t.Electromagnetism.Magnets)
	}
	if at.View < 0 || at.View >= electromagnetismViews || at.Found < 0 || at.Found > many {
		*at = ElectromagnetismAt{}
	}
}

func (t electromagnetismTopic) Enter()   { t.page.Electromagnetism = ElectromagnetismAt{} }
func (t electromagnetismTopic) Lead()    { t.Enter() }
func (t electromagnetismTopic) Step(int) {}

func (t electromagnetismTopic) Called() string {
	at := t.page.Electromagnetism
	page, row := "How much materials resist", ""
	if at.View == Magnetism {
		page = "How warm magnetic order lasts"
	}
	if at.Found > 0 {
		row = ": " + within(&materials.Material{Name: t.TheScale().Rows[at.Found-1].Name})
	}
	return page + row
}

func (t electromagnetismTopic) Matter() (atlas.Thing, bool) { return atlas.Thing{}, false }

// Entries are the materials of the lists that are found nowhere else.
func (t electromagnetismTopic) Entries() (out []atlas.Findable[Page]) {
	add := func(view ElectromagnetismView, i int, of electromagnetism.Named, under string) {
		if of.Material != "" || of.Element != "" {
			return
		}
		e := atlas.Findable[Page]{Name: of.Name, Under: under, Page: Page{Subject: Electromagnetism, Electromagnetism: ElectromagnetismAt{view, i + 1}}}
		if of.Formula != "" {
			e.Also = []string{of.Formula}
		}
		out = append(out, e)
	}
	for i, c := range t.Electromagnetism.Conductors {
		add(Conducting, i, c.Named, "How much it resists")
	}
	for i, m := range t.Electromagnetism.Magnets {
		add(Magnetism, i, m.Named, "How warm its magnetic order lasts")
	}
	return out
}

func (t electromagnetismTopic) Behind() (heading string, words []string) {
	return "Electromagnetism: measured", []string{
		"Resistivities: Wikipedia's Electrical resistivity and conductivity with its data boxes of the elements and materials, under CC BY-SA 4.0, each at a recorded revision. Where a material's own page here has a figure, the list has the same one.",
		"A resistivity is for 20 °C or about that. Those of most rare earths are for room temperature; a figure for another temperature says so beside its bar, as does one worked out rather than measured.",
		"No source gives the border between a metal, an insulator and what lies between. The atlas draws its own: a metal resists less than 10⁻⁵ Ω·m, an insulator 10⁸ Ω·m or more. A range goes by its lower end.",
		"Magnetic order: Wikipedia's Ferromagnetism, Ferrimagnetism and Curie temperature with the data boxes, under CC BY-SA 4.0, each at a recorded revision. The temperature is the Curie temperature of a ferromagnet or ferrimagnet and the Néel temperature of an antiferromagnet. Those given in degrees Celsius are turned to whole kelvins.",
		"Where no source says what kind of order a material has, its kind is not known. Sources differ on some: iron(III) oxide is a ferrimagnet in the table its temperature is from, while hematite, of the same formula, is called an antiferromagnet elsewhere.",
	}
}

func (d *Desk) electromagnetismTile() ElectromagnetismTile { return ElectromagnetismTile{} }

// ShowMagnetism goes to the list of magnets, else to that of resistivities.
func (d *Desk) ShowMagnetism(magnets bool) {
	d.page.Electromagnetism = ElectromagnetismAt{}
	if magnets {
		d.page.Electromagnetism.View = Magnetism
	}
}

// Unmark lets the row a search led to go, so that the list turns from its start.
func (d *Desk) Unmark() { d.page.Electromagnetism.Found = 0 }

// BandGaps opens the ranking of every material by its band gap (FR-172).
func (d *Desk) BandGaps() {
	d.page.Subject = Materials
	d.Rank(true)
	d.RankBy(int(facts.Gap))
}

// OpenRow goes to the page of the material or element a row of the list showing is
// of.
func (d *Desk) OpenRow(i int) {
	of := d.rowOf(i)
	if m := d.materialOf(of); m != NoRow {
		d.OpenMaterial(m)
	} else if of.Element != "" {
		d.OpenElement(d.elementCalled(of.Element).Z)
	}
}

func (d *Desk) rowOf(i int) electromagnetism.Named {
	if d.page.Electromagnetism.View == Magnetism {
		return d.Electromagnetism.Magnets[i].Named
	}
	return d.Electromagnetism.Conductors[i].Named
}

// materialOf is the place of the material a row is of, NoRow where it is none held.
func (d *Desk) materialOf(of electromagnetism.Named) int {
	return slices.IndexFunc(d.Materials, func(m materials.Material) bool { return m.Key == of.Material })
}

// leadsTo is what a tap on row i opens: the row, NoRow where nothing is held of it.
func (d *Desk) leadsTo(i int, of electromagnetism.Named) int {
	if of.Material == "" && of.Element == "" {
		return NoRow
	}
	return i
}

// TheScale is the list showing (FR-170, FR-171, FR-173).
func (d *Desk) TheScale() ScaledPage {
	if d.page.Electromagnetism.View == Magnetism {
		return d.magnets()
	}
	return d.conductors()
}

// The scale of resistivities is in powers of ten of an ohm metre.
const (
	leastPower = -9
	mostPower  = 26
	firstTick  = -8
	eachTick   = 4
)

const ohmMetres = " Ω·m"

func ofPowers(v float64) float64 { return (math.Log10(v) - leastPower) / (mostPower - leastPower) }

func (d *Desk) conductors() ScaledPage {
	page := ScaledPage{Title: "How much each resists", Keys: conductorKeys, Last: d.page.Electromagnetism.Found - 1}
	for p := firstTick; p < mostPower; p += eachTick {
		page.Ticks = append(page.Ticks, Tick{float64(p-leastPower) / (mostPower - leastPower), strings.TrimPrefix(tenTo(p), " × ")})
	}
	for _, border := range []float64{electromagnetism.MetalUnder, electromagnetism.InsulatorFrom} {
		page.Marks = append(page.Marks, Tick{At: ofPowers(border)})
	}
	for i, c := range d.Electromagnetism.Conductors {
		r := ScaledRow{At: d.leadsTo(i, c.Named), Name: c.Name, Formula: c.Formula, Aside: unlikeMost(c.Note), Of: int(c.Sort()),
			Low: ofPowers(c.Resists.Low.Float()), High: ofPowers(c.Resists.High.Float()), Value: spanned(c.Resists.Low, c.Resists.High, ohmMetres, inPowers)}
		if c.Resists.Rough != "" {
			r.Value = c.Resists.Rough + " " + r.Value
		}
		page.Rows = append(page.Rows, r)
	}
	return page
}

// unlikeMost are the parts of a condition that most of the list does not share.
func unlikeMost(note string) string {
	for part := range strings.SplitSeq(note, ", ") {
		if strings.HasSuffix(part, "°C") && part != "at 20 °C" || part == "calculated" || part == "amorphous" {
			return part
		}
	}
	return ""
}

// The scale of the magnets, in kelvin.
const (
	magnetsTo   = 1450
	magnetsEach = 500
)

func (d *Desk) magnets() ScaledPage {
	page := ScaledPage{Title: "How warm its magnetic order lasts", Keys: magnetKeys, Marks: []Tick{{warmRoom / magnetsTo, "20 °C"}}, Last: d.page.Electromagnetism.Found - 1}
	for k := 0; k <= magnetsTo; k += magnetsEach {
		page.Ticks = append(page.Ticks, Tick{float64(k) / magnetsTo, atlas.Count(k) + kelvin})
	}
	for i, m := range d.Electromagnetism.Magnets {
		page.Rows = append(page.Rows, ScaledRow{At: d.leadsTo(i, m.Named), Name: m.Name, Formula: m.Formula, Aside: magnetKeys[m.Order].Name, Of: int(m.Order),
			Low: m.Lasts.Low.Float() / magnetsTo, High: m.Lasts.High.Float() / magnetsTo, Value: spanned(m.Lasts.Low, m.Lasts.High, kelvin, inDecimal)})
	}
	return page
}

// Apart is how many times more the last material of the list resists than the first,
// as a power of ten.
func (d *Desk) Apart() string {
	all := d.Electromagnetism.Conductors
	first, last := all[0], all[len(all)-1]
	power := int(math.Round(math.Log10(last.Resists.Low.Float() / first.Resists.High.Float())))
	return fmt.Sprintf("Each mark is ten thousand times the one before. %s resists about %s times as much as %s.", last.Name, strings.TrimPrefix(tenTo(power), " × "), strings.ToLower(first.Name))
}
