package application

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/fluids"
)

// PhasesView is a page about the phases of substances.
type PhasesView int

const (
	AllSubstances PhasesView = iota
	OneSubstance
	OnePath
	AllDiagrams
	AllOfSubstance
	phasesViews
)

// Quantity is one of the three that tell a state: two are set, the third is
// worked out (FR-063).
type Quantity int

const (
	Temperature Quantity = iota
	Pressure
	Volume
	Quantities
)

// PhasesAt is where the reader is among the substances. Set are the temperature
// in kelvin, the pressure in pascals and the volume in litres for each kilogram;
// the one Worked out is not used. Warm is a path at one temperature, else it is at
// one pressure and shows Figure. ByName lists the substances by their names.
type PhasesAt struct {
	View   PhasesView
	Of     int
	Set    [Quantities]figures.Decimal
	Worked Quantity
	Warm   bool
	Figure fluids.Figure
	ByName bool
}

const (
	litres = 1000 // in a cubic metre
	joules = 1000 // in a kilojoule
	// closely is how many digits a worked-out figure keeps when it becomes one
	// that is set, since a liquid's pressure hangs on its volume's last digits;
	// shown is how many of them are written.
	closely, shown = 12, 7
	workedTo       = 6 // digits of a quantity worked out
	longest        = 9 // the power of ten from which it is written with one
	digits         = 5 // digits of a figure
	places         = 4 // the most after its point
)

// ordinary is a room's temperature and pressure, where every substance starts.
var ordinary = [Quantities]figures.Decimal{Temperature: {Digits: 29815, Places: 2}, Pressure: {Digits: 1, Places: -5}}

func startPhases() PhasesAt { return PhasesAt{Set: ordinary, Worked: Volume} }

// usable is p with whatever does not hold put back to the start.
func (d *Desk) usablePhases(p PhasesAt) PhasesAt {
	if p.Of < 0 || p.Of >= len(d.Fluids) || p.Worked < 0 || p.Worked >= Quantities || p.Figure < 0 || p.Figure >= fluids.FigureCount {
		return startPhases()
	}
	if p.View < 0 || p.View >= phasesViews {
		p.View = AllSubstances
	}
	for q, v := range p.Set {
		if Quantity(q) != p.Worked && v.Digits <= 0 {
			p.Set, p.Worked = ordinary, Volume
		}
	}
	return p
}

func (d *Desk) substance() *fluids.Substance { return &d.Fluids[d.page.Phases.Of] }

// state is what is known of the substance as it is set.
func (d *Desk) state() fluids.State {
	at, s := &d.page.Phases, d.substance()
	set := func(q Quantity) float64 { return at.Set[q].Float() }
	switch at.Worked {
	case Temperature:
		return s.ByBoth(set(Pressure), set(Volume)/litres)
	case Pressure:
		return s.ByVolume(set(Temperature), set(Volume)/litres)
	}
	return s.ByPressure(set(Temperature), set(Pressure))
}

// told are the three as a state has them, 0 for one it cannot tell.
func told(s fluids.State) [Quantities]float64 {
	return [Quantities]float64{s.T, s.P, s.V * litres}
}

// OpenSubstance shows a substance as it was last set.
func (d *Desk) OpenSubstance(i int) {
	if d.page.Phases.Of != i {
		by := d.page.Phases.ByName
		d.page.Phases = startPhases()
		d.page.Phases.ByName = by
	}
	d.page.Subject, d.page.Phases.Of, d.page.Phases.View = Phases, i, OneSubstance
}

// Point sets the temperature and the pressure that stand at a place on the
// diagram: parts of it across and up.
func (d *Desk) Point(across, up float64) {
	const temperature, pressure = 4, 3 // digits a finger can tell
	at := &d.page.Phases
	t, p := scaleOf(d.substance()).at(across, up)
	at.Set = [Quantities]figures.Decimal{Temperature: figures.Near(t, temperature), Pressure: figures.Near(p, pressure)}
	at.Worked, at.View = Volume, OneSubstance
}

// plain is a figure as its source writes it.
func plain(v float64) string {
	const most = 9 // more digits than a temperature has here
	return figures.Plain(v, most).String()
}

// Box is one of the three quantities: How says how it was come by, if it was not
// set; Sets says whether a tap sets it.
type Box struct {
	Of                Quantity
	Label, Value, How string
	Sets              bool
}

// Pair is a figure of two phases that stand together.
type Pair struct {
	Label, Unit string
	Values      [2]string
}

// SubstancePage is one substance with the state set.
type SubstancePage struct {
	Name, Formula  string
	Diagram        Diagram
	Points         [2]Pinned // the triple point and the critical one, named
	Pin            *fluids.Point
	Phases         []Region
	Boxes          []Box
	Rows           []atlas.Row // of one phase
	Pairs          []Pair      // of two
	Nothing        string      // what the band says where no phase is named
	Note           string
	Place          string
	Earlier, Later bool
}

// Outside stands where no phase can be named.
const (
	Outside    = "Outside the equation"
	Borderless = "Its border is not held"
)

// Pinned is a point of the diagram with its name and figures.
type Pinned struct{ Name, Figures string }

// TheSubstance is the page of the substance chosen (FR-061 to FR-065).
func (d *Desk) TheSubstance() SubstancePage {
	i, s, st := d.page.Phases.Of, d.substance(), d.state()
	name := "Triple point"
	if s.Superfluid {
		name = "Superfluid below"
	}
	of := d.inOrder()
	place := slices.Index(of, i)
	page := SubstancePage{
		Name: s.Name, Formula: s.Formula, Diagram: d.diagram(i), Boxes: d.boxes(st),
		Points: [2]Pinned{pinned(name, s.Triple), pinned("Critical point", s.Critical)},
		Place:  fmt.Sprintf("%d of %d", place+1, len(of)), Earlier: place > 0, Later: place < len(of)-1, Nothing: Outside,
	}
	if at := (fluids.Point{T: st.T, P: st.P}); st.T > 0 && st.P > 0 && page.Diagram.Scale.holds(at) {
		page.Pin = &at
	}
	for _, p := range st.Phases {
		page.Phases = append(page.Phases, Region{Phase: p, Words: PhaseNames[p]})
	}
	switch {
	case len(st.Of) == 1:
		page.Rows = ofOne(st.Of[0])
		says := "Cp and Cv: heat capacity at set pressure and at set volume. " + zero(s)
		if words := unheld(s); words != "" { // the page of every figure says what they are
			says = zero(s) + " " + words
		}
		page.Note = "Tap the diagram to go there. " + says
	case len(st.Of) > 1:
		page.Pairs = ofTwo(st.Of)
		page.Note = "Both phases stand together here. Temperature and pressure cannot tell how much there is of each. Set the volume to find out."
		if st.Shared {
			page.Note = "Both phases stand together here. By weight " + weighed(st.Vapour) + " is vapour."
		}
	default:
		page.Note = d.why(st)
		if st.Why == fluids.Untold || st.Why == fluids.Cold && unheld(s) != "" {
			page.Nothing = Borderless
		}
	}
	return page
}

// zero says where enthalpy and entropy count from.
func zero(s *fluids.Substance) string {
	if s.Key == "Water" {
		return "Enthalpy and entropy count from the liquid at the triple point."
	}
	return "Only differences in enthalpy and in entropy mean anything."
}

func weighed(of float64) string {
	const hundred, digits = 100, 3
	return figures.Near(of*hundred, digits).String() + "%"
}

func pinned(name string, p fluids.Point) Pinned {
	return Pinned{name, plain(p.T) + " K, " + pressed(p.P)}
}

// reckoned is a quantity worked out, with a power of ten where it would be long.
func reckoned(v float64) string {
	d := figures.Near(v, workedTo)
	if p := d.Power(); p >= longest {
		return d.Shift(-p).String() + tenTo(p)
	}
	return d.String()
}

var quantities = [Quantities]struct{ label, unit string }{{"Temperature", " K"}, {"Pressure", " Pa"}, {"Volume", " l/kg"}}

// boxes are the three quantities; the one worked out is not to be set unless it
// cannot be told, when setting it is what tells the rest.
func (d *Desk) boxes(st fluids.State) (out []Box) {
	at := &d.page.Phases
	for q := range Quantities {
		b := Box{Of: q, Label: quantities[q].label, Sets: true}
		b.Value = at.Set[q].Round(shown).String() + quantities[q].unit
		if q == at.Worked {
			b.How, b.Sets = "worked out", false
			b.Value = reckoned(told(st)[q]) + quantities[q].unit
			if told(st)[q] == 0 {
				b.Value, b.How = "Not known", "not from these two"
				b.Sets = len(st.Phases) > 1
			}
		}
		out = append(out, b)
	}
	return out
}

// measured figures of a phase, with what each is divided by to be in its unit.
var phaseFigures = []struct {
	of          fluids.Figure
	label, unit string
	over        float64
}{
	fluids.Density:  {fluids.Density, "Density", "kg/m³", 1},
	fluids.Volume:   {fluids.Volume, "Volume", "m³/kg", 1},
	fluids.Enthalpy: {fluids.Enthalpy, "Enthalpy", "kJ/kg", joules},
	fluids.Entropy:  {fluids.Entropy, "Entropy", "kJ/(kg·K)", joules},
	fluids.Cp:       {fluids.Cp, "Cp", "kJ/(kg·K)", joules},
	fluids.Cv:       {fluids.Cv, "Cv", "kJ/(kg·K)", joules},
}

// figured is a figure to as many digits as it is shown to. One close to nothing
// keeps no more places than the others.
func figured(f fluids.Figure, of fluids.Properties) string {
	v := f.Of(of) / phaseFigures[f].over
	n := figures.Near(v, digits)
	if (f == fluids.Enthalpy || f == fluids.Entropy) && n.Places > places {
		n, _ = figures.Parse(strconv.FormatFloat(v, 'f', places, 64))
	}
	return n.String()
}

func ofOne(of fluids.Properties) (rows []atlas.Row) {
	for _, f := range phaseFigures {
		if f.of != fluids.Volume { // which has its box
			rows = append(rows, atlas.Plain(f.label, figured(f.of, of)+" "+f.unit))
		}
	}
	return rows
}

func ofTwo(of []fluids.Properties) (out []Pair) {
	for _, f := range []fluids.Figure{fluids.Density, fluids.Enthalpy, fluids.Entropy} {
		out = append(out, Pair{phaseFigures[f].label, phaseFigures[f].unit, [2]string{figured(f, of[0]), figured(f, of[1])}})
	}
	return out
}

// why says why a state has no figures (FR-065).
func (d *Desk) why(st fluids.State) string {
	s := d.substance()
	held := "The equation holds " + d.rangeWords() + "."
	switch st.Why {
	case fluids.Frozen:
		return strings.Join([]string{"The equation covers the liquid and the gas, so there are no figures for the solid.", held}, " ")
	case fluids.Cold:
		if s.Superfluid {
			return "Under " + plain(s.Triple.T) + " K helium-4 turns superfluid, which the equation does not cover. " + held
		}
		if words := unheld(s); words != "" {
			held = words + " " + held
		}
		return "That is colder than the equation goes. " + held
	case fluids.Hot:
		return "That is hotter than the equation goes. " + held
	case fluids.High:
		return "That is a higher pressure than the equation goes to. " + held
	case fluids.Untold:
		return "It is too cold here for the liquid alone. " + unheld(s) + " " + held
	case fluids.Impossible:
		return "There is no such state: temperature, pressure and volume are more than 0."
	}
	return "So near the critical point liquid and vapour are too alike to tell their figures apart."
}

func (d *Desk) rangeWords() string { return rangeOf(d.substance()) }

func rangeOf(s *fluids.Substance) string {
	const million = 1e6
	r := s.Range
	return "from " + plain(r.Least) + " K to " + plain(r.Most) + " K and up to " + plain(r.Pressure/million) + " MPa"
}
