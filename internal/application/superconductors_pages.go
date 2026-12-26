package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/superconductors"
)

// The years drawn and the kelvin up. Reports so near one another that their dots
// would lie on each other show once.
const (
	yearsFrom = 1950
	yearsTo   = 2026
	yearsEach = 10
	yearsUp   = 50
	oneDot    = 2 // kelvin

	warmRoom = 293.15 // kelvin at 20 °C

	nearIt = .05 // of the temperature listed: a report no further off is of it
)

// YearDot is a report among the years: its place in parts across and up.
type YearDot struct {
	Across, Up float64
	Of         int // its family
}

// Milestone is a superconductor named among the years: the first report near the
// temperature it is listed at. A claim since withdrawn is a cross.
type Milestone struct {
	YearDot
	At        int
	Name      string
	Withdrawn bool
}

// YearsPage is the reports by year (FR-122, FR-123).
type YearsPage struct {
	Title      string
	Keys       []ScaleKey
	Across, Up []Tick
	Marks      []Tick // across the drawing
	Dots       []YearDot
	Named      []Milestone
	Note       string
}

// milestones are those named, by their keys.
var milestones = []string{"niobium-tin", "niobium-germanium", "ybco", "hbcco", "magnesium-diboride", "sulfur-hydride", "lanthanum-decahydride"}

// theYears is where a year and a temperature go among the years.
func theYears(year int, kelvin float64, of superconductors.Family) YearDot {
	return YearDot{Across: float64(year-yearsFrom) / (yearsTo - yearsFrom), Up: kelvin / superconductorsTo, Of: int(of)}
}

// TheYears is the page of the reports by year.
func (d *Desk) TheYears() YearsPage {
	all := d.Superconductors
	dots, over, _ := all.Dots(yearsFrom)
	page := YearsPage{Title: "Reports, by year", Keys: SuperconductorKeys(),
		Note: fmt.Sprintf("%s reports; %d above the highest upheld for their family are not drawn. Dots that fall together show once.", atlas.Count(len(dots)), over)}
	for y := yearsFrom; y <= yearsTo; y += yearsEach {
		page.Across = append(page.Across, Tick{theYears(y, 0, 0).Across, strconv.Itoa(y)})
	}
	for k := 0; k <= superconductorsTo; k += yearsUp {
		page.Up = append(page.Up, Tick{theYears(0, float64(k), 0).Up, atlas.Count(k) + kelvin})
	}
	nitrogen := d.elementCalled("N").Figures[elements.Boiling].Low
	page.Marks = []Tick{
		{theYears(0, nitrogen, 0).Up, "liquid nitrogen, " + figures.Plain(nitrogen, 2).String() + kelvin},
		{theYears(0, warmRoom, 0).Up, "a warm room, 20 °C"},
	}
	drawn := map[superconductors.Dot]bool{}
	for _, r := range dots {
		near := r
		near.Kelvin = math.Floor(r.Kelvin / oneDot)
		if !drawn[near] {
			drawn[near] = true
			page.Dots = append(page.Dots, theYears(r.Year, r.Kelvin, r.Family))
		}
	}
	for i := range all.All {
		o := &all.All[i]
		if o.Retracted == 0 && !slices.Contains(milestones, o.Key) {
			continue
		}
		first, ok := firstNear(o)
		if !ok {
			continue
		}
		m := Milestone{YearDot: theYears(first.Year, first.Kelvin.Float(), o.Family), At: i, Name: o.Formula}
		if o.Family == superconductors.Cuprate {
			m.Name = o.Name
		}
		if m.Withdrawn = o.Retracted != 0; m.Withdrawn {
			m.Name += ", retracted"
		}
		page.Named = append(page.Named, m)
	}
	slices.SortStableFunc(page.Named, func(a, b Milestone) int { return cmp.Compare(a.Across, b.Across) })
	return page
}

// firstNear is the earliest report of about the temperature one is listed at.
func firstNear(o *superconductors.One) (first superconductors.Report, ok bool) {
	listed := o.High.Float()
	for _, r := range o.Reports {
		if r.Year > 0 && math.Abs(r.Kelvin.Float()-listed) <= nearIt*listed && (!ok || r.Year < first.Year) {
			first, ok = r, true
		}
	}
	return first, ok
}

// FieldCurve is the field a superconductor bears by temperature (FR-124), worked out
// from the one at 0 kelvin: Line is in parts across and up. Helium is where that
// boils, if it does so inside the curve.
type FieldCurve struct {
	Across, Up []Tick
	Line       [][2]float64
	Helium     *Tick
	HeliumUp   float64
	Note       string
}

// SuperconductorPage is one superconductor (FR-120, FR-124, FR-125). Field is nil
// where no source gives one; Reported whether the table has it.
type SuperconductorPage struct {
	At             int
	Name, Formula  string
	Words          string
	Groups         []atlas.Group
	Field          *FieldCurve
	Reported       bool
	Place          string
	Earlier, Later bool
}

// NoField is said where a curve would stand (FR-125).
const NoField = "The field it bears at 0 kelvin is not known, so no curve is drawn."

// TheSuperconductor is the page of the one chosen.
func (d *Desk) TheSuperconductor() SuperconductorPage {
	o, of := d.superconductor(), d.Superconductors.Order(anySuperconductor)
	in := slices.Index(of, d.page.Superconductors.Of)
	return SuperconductorPage{
		At: d.page.Superconductors.Of, Name: o.Name, Formula: o.Formula, Words: d.superconductorWords().Text(), Field: d.fieldOf(o), Reported: len(o.Reports) > 0,
		Groups: []atlas.Group{{Title: "Superconductor", Rows: figuresOf(o)}, {Title: "In a field", Rows: d.fieldRows(o)}, {Title: "Built as", Rows: []atlas.Row{atlas.Plain("Kind", cmp.Or(o.Built, atlas.NotKnown)), atlas.Plain("Family", superconductorFamilies[o.Family].within)}},
			{Title: "First in the table", Rows: []atlas.Row{atlas.Plain("Year", firstYear(o))}}},
		Place: fmt.Sprintf("%d of %d", in+1, len(of)), Earlier: in > 0, Later: in < len(of)-1,
	}
}

// figuresOf are the figures the list has of one, then those of the table's reports.
func figuresOf(o *superconductors.One) []atlas.Row {
	standing := "demonstrated"
	if o.Retracted != 0 {
		standing = fmt.Sprintf("retracted claim of %d", o.Retracted)
	}
	listed := atlas.Plain("Listed at", spanned(o.Low, o.High, kelvin, inDecimal))
	rows := []atlas.Row{atlas.Plain("Standing", standing), listed, atlas.Plain("Pressure", cmp.Or(strings.TrimPrefix(o.Pressure, "at "), "none given"))}
	middle, ok := o.Middle()
	if !ok {
		return append(rows, atlas.Plain("Reports", "none in the table"))
	}
	ends := atlas.Plain("Resistance ends", middle.Kelvin.String()+kelvin)
	ends.Note = "middle report"
	many := atlas.Plain("Reports", atlas.Count(len(o.Reports)))
	many.Note = o.Loose
	return append(rows, ends, atlas.Plain("Lowest report", o.Reports[0].Kelvin.String()+kelvin), atlas.Plain("Highest report", o.Reports[len(o.Reports)-1].Kelvin.String()+kelvin), many)
}

// firstYear is the year of the earliest report in the table.
func firstYear(o *superconductors.One) string {
	if year := o.First(); year != 0 {
		return strconv.Itoa(year)
	}
	return atlas.NotKnown
}

const tesla = " T"

// heliumBoils is where liquid helium does, in kelvin.
func (d *Desk) heliumBoils() float64 { return d.elementCalled("He").Figures[elements.Boiling].Low }

// fieldRows are the field one bears at 0 kelvin, as its reports have it; then in
// liquid helium.
func (d *Desk) fieldRows(o *superconductors.One) []atlas.Row {
	field, ok := o.AtZero()
	if !ok {
		return []atlas.Row{atlas.Plain("Field at 0 K", atlas.NotKnown)}
	}
	rows := []atlas.Row{atlas.Plain("Field at 0 K", spanned(o.Fields[0], o.Fields[len(o.Fields)-1], tesla, inDecimal))}
	rows[0].Note = plural(len(o.Fields), "report")
	if at := d.heliumBoils(); o.Bears(at) > 0 {
		r := atlas.Plain("Field at "+figures.Plain(at, 2).String()+kelvin, figures.Plain(o.Bears(at), max(2, field.Count())).String()+tesla)
		r.Note = "worked out"
		rows = append(rows, r)
	}
	return rows
}

// curvePoints is how many a curve is drawn with.
const curvePoints = 60

// fieldOf is the curve of the field one bears; nil where its field is not known.
func (d *Desk) fieldOf(o *superconductors.One) *FieldCurve {
	field, ok := o.AtZero()
	ends, reported := o.Middle()
	if !ok || !reported {
		return nil
	}
	most, top := ends.Kelvin.Float(), field.Float()
	c := FieldCurve{Note: fmt.Sprintf("The curve is worked out: %s%s at 0 K, falling with the square of the temperature.", field, tesla)}
	across, up := scaleTo(most), scaleTo(top)
	for t := 0.0; t <= across.to*(1+halfStep); t += across.each {
		c.Across = append(c.Across, Tick{t / across.to, figures.Plain(t, 2).String() + kelvin})
	}
	for b := 0.0; b <= up.to*(1+halfStep); b += up.each {
		c.Up = append(c.Up, Tick{b / up.to, figures.Plain(b, 2).String() + tesla})
	}
	for i := range curvePoints + 1 {
		t := most * float64(i) / curvePoints
		c.Line = append(c.Line, [2]float64{t / across.to, o.Bears(t) / up.to})
	}
	if at := d.heliumBoils(); at < across.to {
		c.Helium = &Tick{at / across.to, "liquid helium boils, " + figures.Plain(at, 2).String() + kelvin}
		c.HeliumUp = o.Bears(at) / up.to
	}
	return &c
}

// roundScale is a scale from nothing to, with a mark at each.
type roundScale struct{ to, each float64 }

const halfStep = 1e-9 // of a scale, so that its last mark is not lost to rounding

// scaleTo is the smallest round scale that holds v with room over it.
func scaleTo(v float64) roundScale {
	const over, base = 1.1, 10
	power := math.Pow(base, math.Floor(math.Log10(v*over)))
	for _, s := range []roundScale{{1.5, 0.5}, {2, 0.5}, {3, 1}, {4, 1}, {5, 1}, {6, 2}, {8, 2}} {
		if s.to*power >= v*over {
			return roundScale{s.to * power, s.each * power}
		}
	}
	return roundScale{base * power, 2 * power}
}

// inARow is how many reports go on one row of the page of them all.
const inARow = 24

// TheReports is every report of the one chosen (FR-124), by year.
func (d *Desk) TheReports() atlas.Figures {
	o := d.superconductor()
	under := "Every report of it in the table, in kelvin"
	if o.Loose != "" {
		under += ", " + o.Loose
	}
	page := atlas.Figures{Name: o.Name, Symbol: o.Formula, Under: under, Back: "Its first page", At: d.page.Superconductors.Of}
	of := slices.Clone(o.Reports)
	slices.SortStableFunc(of, func(a, b superconductors.Report) int { return cmp.Compare(a.Year, b.Year) })
	var rows []atlas.Row
	for len(of) > 0 {
		n := 1
		for n < len(of) && of[n].Year == of[0].Year {
			n++
		}
		label, many := strconv.Itoa(of[0].Year), plural(n, "report")
		if of[0].Year == 0 {
			label = "No year"
		}
		for each := range slices.Chunk(of[:n], inARow) {
			var said []string
			for _, r := range each {
				said = append(said, r.Kelvin.String())
			}
			value := strings.Join(said, ", ")
			rows = append(rows, atlas.Row{Label: label, Note: many, Value: value, Short: value})
			many = "continued"
		}
		of = of[n:]
	}
	page.Groups = []atlas.Group{{Title: "By year", Rows: rows}}
	if len(rows) == 0 {
		page.Groups[0].Rows = []atlas.Row{atlas.Plain("Reports", "none in the table")}
	}
	return page
}
