package application

import (
	"cmp"
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/crystals"
)

// CrystalsView is a page about crystals.
type CrystalsView int

const (
	AllCrystals CrystalsView = iota // each composition with its forms
	SideBySide                      // the forms of one
	AllForms                        // every form, drawn
	OneForm
	AllOfForm
	crystalsViews
)

// CrystalsAt is where the reader is among them. Form is counted over every
// composition; its own is the one shown.
type CrystalsAt struct {
	View CrystalsView
	Form int
}

// CrystalsTile is what stands on the subject's tile: two forms of one substance.
type CrystalsTile struct{ Halves [2]Solid }

// crystalsTopic is the desk as this subject uses it.
type crystalsTopic struct{ *Desk }

func (t crystalsTopic) Heading() string { return Crystals.String() }
func (t crystalsTopic) Basis() string   { return measured }

func (t crystalsTopic) Credits() string {
	const (
		wikipedia = "Wikipedia, CC BY-SA 4.0."
		database  = "Crystallography Open Database"
	)
	_, f, _ := t.form(t.page.Crystals.Form)
	switch {
	case t.page.Crystals.View == SideBySide:
		return "Figures and words: " + wikipedia + " Tap a form for its structure's entry and authors."
	case t.page.Crystals.View == AllCrystals || t.page.Crystals.View == AllForms:
		return "Figures: " + wikipedia + " Structures: " + database + "."
	case f.Entry != "":
		return "Structure: " + database + ", " + f.Entry + ". The rest: " + wikipedia
	}
	return "Figures and words: " + wikipedia
}

func (t crystalsTopic) Reading() string {
	c, f, _ := t.form(t.page.Crystals.Form)
	switch t.page.Crystals.View {
	case SideBySide:
		return c.Words.Article
	case OneForm, AllOfForm:
		return f.Article
	}
	return ""
}

func (t crystalsTopic) Mend(p *Page) {
	if at := &p.Crystals; at.View < 0 || at.View >= crystalsViews || at.Form < 0 || at.Form >= t.forms() {
		*at = CrystalsAt{}
	}
}

func (t crystalsTopic) Enter() { t.page.Crystals.View = AllCrystals }
func (t crystalsTopic) Lead()  { t.Enter() }

func (t crystalsTopic) Step(n int) {
	at := &t.page.Crystals
	switch at.View {
	case SideBySide:
		_, _, own := t.form(at.Form)
		if i := own.composition + n; i >= 0 && i < len(t.Crystals.Compositions) {
			at.Form = t.firstForm(i)
		}
	case OneForm, AllOfForm:
		if i := at.Form + n; i >= 0 && i < t.forms() {
			at.Form = i
		}
	}
}

const (
	severalCrystals = "One recipe, several crystals"
	allStructures   = "All structures"
)

func (t crystalsTopic) Called() string {
	c, f, _ := t.form(t.page.Crystals.Form)
	switch t.page.Crystals.View {
	case SideBySide:
		return ways(c)
	case AllForms:
		return allStructures
	case OneForm:
		return f.Name
	case AllOfForm:
		return f.Name + ", every figure"
	}
	return severalCrystals
}

func (t crystalsTopic) Matter() (atlas.Thing, bool) {
	c, f, _ := t.form(t.page.Crystals.Form)
	switch t.page.Crystals.View {
	case SideBySide:
		return atlas.Thing{Key: "composition/" + c.Key, Name: c.Name, Sort: "Substance of several crystals"}, true
	case OneForm, AllOfForm:
		return atlas.Thing{Key: "form/" + f.Key, Name: f.Name, Sort: "Crystal"}, true
	}
	return atlas.Thing{}, false
}

func (t crystalsTopic) Entries() (all []atlas.Findable[Page]) {
	at := 0
	page := func(v CrystalsView, i int) Page {
		return Page{Subject: Crystals, Crystals: CrystalsAt{View: v, Form: i}}
	}
	for _, c := range t.Crystals.Compositions {
		all = append(all, atlas.Findable[Page]{Name: c.Name, Under: fmt.Sprintf("Crystals: %d forms of %s", len(c.Forms), c.Formula), Also: []string{c.Formula}, Page: page(SideBySide, at)})
		for _, f := range c.Forms {
			all = append(all, atlas.Findable[Page]{Name: f.Name, Under: "Crystals: a form of " + strings.ToLower(c.Name), Also: []string{c.Formula}, Page: page(OneForm, at)})
			at++
		}
	}
	return all
}

func (t crystalsTopic) Behind() (heading string, words []string) {
	return Crystals.String(), []string{
		"The figures of each crystal are from Wikipedia's articles, under CC BY-SA 4.0.",
		"Where the atoms are is from files of the Crystallography Open Database that are in the public domain by their own notice. The page of a crystal names its entry and its authors.",
		"Diamond, graphite, graphene, C₆₀, both irons and grey tin are laid out from the edges and the lengths their articles give.",
		"How many neighbours an atom has and how far off they are is worked out here from those places.",
	}
}

// formPlace is where a form stands: its composition and its place in it.
type formPlace struct{ composition, form int }

// form is the one counted i over every composition.
func (d *Desk) form(i int) (*crystals.Composition, *crystals.Form, formPlace) {
	at := 0
	for i >= len(d.Crystals.Compositions[at].Forms) {
		i -= len(d.Crystals.Compositions[at].Forms)
		at++
	}
	c := &d.Crystals.Compositions[at]
	return c, &c.Forms[i], formPlace{at, i}
}

// firstForm is the count of a composition's first form.
func (d *Desk) firstForm(composition int) (n int) {
	for _, c := range d.Crystals.Compositions[:composition] {
		n += len(c.Forms)
	}
	return n
}

func (d *Desk) forms() int { return d.firstForm(len(d.Crystals.Compositions)) }

// ways is the title of a composition's page.
func ways(c *crystals.Composition) string {
	counted := map[int]string{2: "two", 3: "three", 4: "four", 5: "five"}
	n := len(c.Forms)
	return fmt.Sprintf("%s, %s ways", c.Name, cmp.Or(counted[n], atlas.Count(n)))
}

// formSolid is a form ready to be drawn.
func (d *Desk) formSolid(i int) Solid {
	c, f, _ := d.form(i)
	of := Solid{At: i, Name: f.Name, Formula: c.Formula, Model: f.Model()}
	switch {
	case f.Structure != nil:
		of.Shape = f.Structure.Shape
	case f.Cell != nil:
		of.Shape = solid.Cubic // which is drawn as any box is
	}
	return of
}

func (d *Desk) crystalsTile() (of CrystalsTile) {
	for i := range of.Halves {
		of.Halves[i] = d.formSolid(i)
	}
	return of
}

// FormName is a form on the list: At is what to open.
type FormName struct {
	At           int
	Name, System string
}

// CompositionRow is a composition on the list with its forms.
type CompositionRow struct {
	Name, Formula string
	Forms         []FormName
}

// TheCrystals are the compositions with their forms (FR-160).
func (d *Desk) TheCrystals() (title string, rows []CompositionRow) {
	at := 0
	for _, c := range d.Crystals.Compositions {
		row := CompositionRow{Name: c.Name, Formula: c.Formula}
		for _, f := range c.Forms {
			row.Forms = append(row.Forms, FormName{at, f.Name, f.System})
			at++
		}
		rows = append(rows, row)
	}
	return severalCrystals, rows
}

// OpenComposition shows the forms of one composition side by side, the form
// counted i among them.
func (d *Desk) OpenComposition(i int) {
	d.page.Subject, d.page.Crystals = Crystals, CrystalsAt{SideBySide, i}
}

// OpenForm shows one form's own page.
func (d *Desk) OpenForm(i int) { d.page.Subject, d.page.Crystals = Crystals, CrystalsAt{OneForm, i} }

// EveryForm shows them all, drawn.
func (d *Desk) EveryForm() { d.page.Crystals.View = AllForms }

// FormFigures shows every figure of the form showing.
func (d *Desk) FormFigures() { d.page.Crystals.View = AllOfForm }

// beside is how many forms stand side by side.
const beside = 3

// window is the first form that shows beside others, in its composition.
func window(c *crystals.Composition, form int) int { return max(0, min(form, len(c.Forms)-beside)) }

// AnotherForm shows the next form of the composition beside the others.
func (d *Desk) AnotherForm() {
	at := &d.page.Crystals
	c, _, own := d.form(at.Form)
	at.Form = d.firstForm(own.composition) + (window(c, own.form)+1)%(len(c.Forms)-beside+1)
}

// WhereStable goes to the page of the extreme phases that shows where each form of
// the composition is stable, for one that has such a page.
func (d *Desk) WhereStable() {
	c, _, _ := d.form(d.page.Crystals.Form)
	d.OpenExtreme(c.Key)
}
