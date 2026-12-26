package application

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/extremes"
)

// ExtremesView is a page about extreme phases.
type ExtremesView int

const (
	// ExtremeDiagram is a substance's drawing; ExtremePhases the list of its phases.
	ExtremeDiagram ExtremesView = iota
	ExtremePhases
	extremesViews
)

// ExtremesAt is where the reader is among them: Of is the substance chosen.
type ExtremesAt struct {
	View ExtremesView
	Of   int
}

// extremesTopic is the desk as this subject uses it.
type extremesTopic struct{ *Desk }

func (t extremesTopic) Heading() string { return Extremes.String() }

func (t extremesTopic) Basis() string {
	if t.extreme().Derived {
		return workedOut
	}
	return measured
}

func (t extremesTopic) Credits() string {
	if t.page.Extremes.View == ExtremePhases {
		return "By the papers named in About these figures and Wikipedia, CC BY-SA 4.0."
	}
	return t.extreme().Credit
}

func (t extremesTopic) Reading() string { return t.extreme().Article }

func (t extremesTopic) Mend(p *Page) {
	if at := &p.Extremes; at.View < 0 || at.View >= extremesViews || at.Of < 0 || at.Of >= len(t.Extremes.Of) {
		*at = ExtremesAt{}
	}
}

func (t extremesTopic) Enter() { t.page.Extremes = ExtremesAt{} }
func (t extremesTopic) Lead()  { t.page.Extremes.View = ExtremePhases }

func (t extremesTopic) Step(n int) {
	if of := t.page.Extremes.Of + n; of >= 0 && of < len(t.Extremes.Of) {
		t.page.Extremes.Of = of
	}
}

func (t extremesTopic) Called() string {
	if t.page.Extremes.View == ExtremePhases {
		return t.extreme().Name + ", all its phases"
	}
	return t.extreme().Name + " under pressure"
}

// extremeKey is what a substance's notebook is kept under.
const extremeKey = "extreme-"

func (t extremesTopic) Matter() (atlas.Thing, bool) {
	return atlas.Thing{Key: extremeKey + t.extreme().Key, Name: t.extreme().Name + " under pressure", Sort: "Extreme phases"}, true
}

func (t extremesTopic) Entries() (all []atlas.Findable[Page]) {
	for i, s := range t.Extremes.Of {
		of := atlas.Findable[Page]{Name: s.Name + " under pressure", Under: Extremes.String(), Page: Page{Subject: Extremes, Extremes: ExtremesAt{Of: i}}}
		for _, p := range s.Phases {
			if p.Name != "Liquid" && p.Name != "Solid" && p.Name != "Gas" {
				of.Also = append(of.Also, p.Name)
			}
		}
		all = append(all, of)
	}
	return all
}

func (t extremesTopic) Behind() (heading string, words []string) {
	words = []string{
		"A solid edge is drawn from a published equation or table over the temperatures it was given for. An edge that no source here gives is dashed: it joins or leads away from points that are known, so its path is a sketch.",
		"Where sources put a point further apart than they say they may be off, the page shows the range with the words sources differ.",
		"Pressures are in gigapascals or megapascals; an ordinary atmosphere is 0.101325 MPa. Each point in the list of the phases has its source's own digits and unit.",
		"Ice melts by equations of " + iapwsRights,
		"Carbon's edge was worked out in 1955 from measured heats. Its authors hold it to about 5% above 1,200 K. Where its three phases meet is worked out too, from lines carried on past what was measured or by simulation.",
		"Helium's lines of 1972 start its superfluid at 2.172 K, as the scale of temperature of 1958 has it.",
		"Densities, crystals and changes at ordinary pressure: Wikipedia's articles, under CC BY-SA 4.0, each at a recorded revision.",
	}
	var papers []string
	for _, key := range slices.Sorted(maps.Keys(t.Extremes.Sources)) {
		if cite := t.Extremes.Sources[key].Cite; cite != "" {
			papers = append(papers, cite)
		}
	}
	return "Extreme phases: measured, except carbon's, which are worked out", append(words, "Papers: "+strings.Join(papers, "; ")+".")
}

func (d *Desk) extreme() *extremes.Substance { return &d.Extremes.Of[d.page.Extremes.Of] }

// OpenExtreme shows a substance's drawing: ice, helium, carbon or silica. Any other key leaves the page as it is.
func (d *Desk) OpenExtreme(key string) {
	if i, ok := d.Extremes.Find(key); ok {
		d.page.Subject, d.page.Extremes = Extremes, ExtremesAt{Of: i}
	}
}

// ExtremeShown shows the list of the phases of the substance chosen or its drawing again.
func (d *Desk) ExtremeShown(list bool) {
	d.page.Extremes.View = ExtremeDiagram
	if list {
		d.page.Extremes.View = ExtremePhases
	}
}

// ExtremePage is one substance by temperature and pressure (FR-180).
type ExtremePage struct {
	Name, Formula  string
	Drawing        ExtremeDrawing
	Groups         []atlas.Group
	Note, Place    string
	Earlier, Later bool
}

// TheExtreme is the page of the substance chosen.
func (d *Desk) TheExtreme() ExtremePage {
	s, i, of := d.extreme(), d.page.Extremes.Of, len(d.Extremes.Of)
	page := ExtremePage{
		Name: s.Name, Formula: s.Formula, Drawing: extremeDrawing(s), Note: s.Note,
		Place: fmt.Sprintf("%d of %d", i+1, of), Earlier: i > 0, Later: i < of-1,
	}
	for _, g := range s.Groups {
		out := atlas.Group{Title: g.Title}
		for _, r := range g.Rows {
			if !g.Apart {
				out.Rows = append(out.Rows, extremeRow(s, r))
				continue
			}
			m := s.Meets[r.Meet]
			if m.Differ() {
				out.Title += ": " + sourcesDiffer
			}
			t, p := extremeSpan(s, m)
			out.Rows = append(out.Rows, atlas.Plain("Pressure", p), atlas.Plain("Temperature", t))
		}
		page.Groups = append(page.Groups, out)
	}
	return page
}

// sourcesDiffer is said wherever they do (FR-182).
const sourcesDiffer = "sources differ"

// extremeRow is a row in words.
func extremeRow(s *extremes.Substance, r extremes.Row) atlas.Row {
	if r.Value != "" {
		return atlas.Plain(r.Label, r.Value)
	}
	if len(r.Edges) == 0 {
		m := s.Meets[r.Meet]
		var names []string
		for _, key := range m.Phases {
			names = append(names, s.Phase(key).Short)
		}
		t, p := extremeSpan(s, m)
		out := atlas.Plain(cmp.Or(r.Label, strings.Join(names, ", ")), t+", "+p)
		if m.Differ() {
			out.Note = sourcesDiffer
		}
		return out
	}
	var found []figures.Decimal
	for _, key := range r.Edges {
		p, _ := s.Edge(key).At(r.T.Kelvin().Float())
		found = append(found, shortly(p/extremes.Units(s.Unit), workedDigits, extremePlaces))
	}
	label, value := "At "+r.T.String(), ranged(found)+" "+s.Unit
	if r.Turned {
		label, value = "At "+value, r.T.String()
	}
	if r.Label != "" {
		label = r.Label
	}
	out := atlas.Plain(label, value)
	if len(found) > 1 {
		out.Note = sourcesDiffer
	}
	return out
}

// The most places behind the point a first page gives; the list of the phases has them all.
const (
	extremePlaces = 2 // of a pressure
	extremeDegree = 1 // of a temperature
)

// workedDigits is how many digits of a figure worked out may stand; its places are fewer.
const workedDigits = 9

// shortly is v to so many digits and at most so many places behind the point.
func shortly(v float64, digits, places int) figures.Decimal {
	before := figures.Near(v, digits).Power() + 1
	return figures.Near(v, min(digits, max(1, before+places)))
}

// extremeSpan is where phases meet by all its sources: one figure or a range.
func extremeSpan(s *extremes.Substance, m extremes.Meet) (t, p string) {
	var warm, press []figures.Decimal
	for _, c := range m.Found {
		if c.T.Unit != "" {
			places := extremeDegree
			if c.T.Unit == extremes.Celsius {
				places = c.T.Of.Places
			}
			warm = append(warm, shortly(c.T.Kelvin().Float(), c.T.Kelvin().Count(), places))
		}
		press = append(press, shortly(c.P.Pressure()/extremes.Units(s.Unit), c.P.Of.Count(), extremePlaces))
	}
	return ranged(warm) + kelvin, ranged(press) + " " + s.Unit
}

// ranged is the least and the most of some figures; one alone where they are the same.
func ranged(of []figures.Decimal) string {
	by := func(a, b figures.Decimal) int {
		if a.Float() < b.Float() {
			return -1
		}
		return 1
	}
	least, most := slices.MinFunc(of, by).String(), slices.MaxFunc(of, by).String()
	if least == most {
		return least
	}
	return least + " to " + most
}

// TheExtremePhases is the list of a substance's phases, each with its figures as their sources give them.
func (d *Desk) TheExtremePhases() atlas.Figures {
	s := d.extreme()
	page := atlas.Figures{Name: s.Name, Symbol: s.Formula, Under: "All the phases with figures as each source gives them", Back: "Its drawing", At: d.page.Extremes.Of}
	for _, p := range s.Phases {
		g := atlas.Group{Title: p.Name}
		for _, f := range p.Facts {
			r := atlas.Plain(f.Label, f.Value)
			r.Note = f.Note
			g.Rows = append(g.Rows, r)
		}
		for _, m := range s.Meets {
			g.Rows = append(g.Rows, extremeMeeting(s, m, p.Key)...)
		}
		page.Groups = append(page.Groups, g)
	}
	return page
}

// extremeMeeting is where a phase meets two others, a row for each source; none where it does not.
func extremeMeeting(s *extremes.Substance, m extremes.Meet, key string) (out []atlas.Row) {
	if !slices.Contains(m.Phases, key) {
		return nil
	}
	var others []string
	for _, other := range m.Phases {
		if other != key {
			others = append(others, s.Phase(other).Within)
		}
	}
	for _, c := range m.Found {
		where := c.P.String()
		if c.T.Unit != "" {
			where = c.T.String() + ", " + where
		}
		r := atlas.Plain("Meets "+strings.Join(others, " and "), where)
		if m.Differ() {
			r.Note = sourcesDiffer
		}
		out = append(out, r)
	}
	return out
}
