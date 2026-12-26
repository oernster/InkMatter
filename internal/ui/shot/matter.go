package shot

import (
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/scrawl"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// The substances and the materials the pictures show, by their places.
const (
	water    = 0
	helium   = 5
	carbonic = 4
	ammonia  = 7
	methane  = 17

	diamond  = 0
	graphene = 2
	coppery  = 8
	quartz   = 14
	zincite  = 27  // zinc oxide
	beryl    = 153 // whose atoms are not drawn

	semiconductors = 1 // of the families
)

type adds = func(name string, of paint.Drawn)

// types enters a quantity a key at a time.
func types(e application.Entry, words string) application.Entry {
	for _, l := range words {
		e = e.Type(string(l), false)
	}
	return e
}

// set types a quantity of the substance showing with the one worked out.
func set(d *application.Desk, q application.Quantity, words string, worked application.Quantity) {
	e := types(d.Setting(q), words)
	e.Worked = worked
	d.Put(e)
}

// matter draws the substances and the materials.
func matter(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Phases)
	add("phases-many", p.Substances(d.Head(), d.TheSubstances(), 0))
	d.List(true)
	add("phases", p.Diagrams(d.Head(), d.Diagrams(), false, 0))
	add("phases-later", p.Diagrams(d.Head(), d.Diagrams(), true, 2))
	substance := func(name string) { add(name, p.Substance(d.Head(), d.TheSubstance(), "")) }
	d.OpenSubstance(water)
	substance("substance")
	sheet := func(name string) { d.Everything(); add(name, p.Sheet(d.Head(), d.TheSubstanceSheet(), 0, "")) }
	sheet("substance-figures")
	d.OpenSubstance(water)
	d.Keep()
	add("set", p.Setting(d.Head(), d.SettingOf(d.Setting(application.Temperature))))
	set(d, application.Pressure, "101325", application.Volume)
	set(d, application.Temperature, "373.124", application.Volume)
	substance("boiling")
	sheet("boiling-figures")
	path := func(name string, warm bool) {
		d.Path(warm)
		add(name, p.Path(d.Head(), d.ThePath(), ""))
	}
	path("path", false)
	set(d, application.Temperature, "550", application.Volume)
	path("isotherm", true)
	d.OpenSubstance(carbonic)
	substance("substance-ice")
	d.OpenSubstance(helium)
	substance("substance-helium")
	d.OpenSubstance(ammonia)
	d.Point(.05, .5)
	substance("substance-borderless")
	sheet("substance-untold")
	d.OpenSubstance(methane)
	substance("substance-half-held")

	d.Show(application.Materials)
	add("materials", p.Families(d.Head(), d.TheFamilies()))
	d.OpenFamily(semiconductors)
	add("materials-family", p.Family(d.Head(), d.TheFamily(), 0))
	d.Rank(false)
	add("materials-ranked", p.Ranked(d.Head(), d.TheRanking(), 0))
	material := func(name string, i int) {
		d.OpenMaterial(i)
		add(name, p.Material(d.Head(), d.TheMaterial(), ""))
	}
	material("material-quartz", quartz)
	material("material-undrawn", beryl)
	d.OpenMaterial(zincite)
	d.Everything()
	add("material-figures", p.Sheet(d.Head(), d.TheMaterialSheet(), 0, ""))
	material("material", diamond)
	d.Keep()
	d.BesideMaterial(0, coppery)
	d.BesideMaterial(1, graphene)
	add("materials-compared", p.Solids(d.Head(), d.MaterialsCompared()))
	add("materials-asks", p.Families(d.Head(), d.FamiliesAsking(1)))
	add("materials-family-asks", p.Family(d.Head(), d.FamilyAsking(semiconductors, 1), 0))
}

// notebooks keeps what is written for the pictures.
type notebooks struct {
	kept  map[string]ink.Book
	names []string
}

func (n *notebooks) Read(key string) (ink.Book, error) { return n.kept[key], nil }

func (n *notebooks) Write(key string, b ink.Book) error {
	if n.kept == nil {
		n.kept = map[string]ink.Book{}
	}
	if _, known := n.kept[key]; !known {
		n.names = append(n.names, key)
	}
	n.kept[key] = b
	return nil
}

func (n *notebooks) Names() []string { return append([]string(nil), n.names...) }

// written draws a notebook with the list of them all.
func written(add adds, p *paint.Painter, d *application.Desk) {
	const left, line, apart = 70.0, 270.0, 92.0
	type drawnWith struct {
		pen ink.Pen
		hue ink.Hue
	}
	pens := []drawnWith{{ink.Ballpoint, ink.Black}, {ink.Fineliner, ink.Black}, {ink.Ballpoint, ink.Red}}
	jot := func(open func(), words ...string) *notebook.Notebook {
		open()
		n := d.Write()
		first := n.Tools()
		for i, w := range words {
			n.Take(first.WithPen(pens[i].pen).WithHue(pens[i].hue))
			scrawl.Says(n, w, left, line+float64(i)*apart)
		}
		n.Take(first)
		n.Saved(n.Saving()())
		d.Wrote()
		return n
	}
	jot(func() { d.OpenSubstance(water) }, "ice floats, most solids do not")
	jot(func() { d.OpenMaterial(diamond) }, "cuts all but itself")
	carbonNotes := jot(func() { d.OpenElement(carbon) }, "Same atoms, two solids", "graphite slides on its sheets,", "diamond has none to slide on")
	add("notes", paint.Drawn{Frame: p.Pad().Page(carbonNotes, writing.Look{}).Frame})
	add("element-notes", p.Element(d.Head(), d.TheElement(), ""))
	add("all-notes", p.Notes(d.Notes(), 0))
}
