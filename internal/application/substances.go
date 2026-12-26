package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/fluids"
)

// SubstanceLine is a substance in the list of them all: Span is where it can be a
// liquid along the axis, in parts of it.
type SubstanceLine struct {
	At                   int
	Name, Formula, Words string
	Span                 [2]float64
}

// SubstancesPage is the list of the substances by where each can be a liquid
// (FR-208). Room is where a room's temperature stands along the axis.
type SubstancesPage struct {
	Title  string
	Across Axis
	Room   Mark
	Of     []SubstanceLine
	ByName bool
	Chosen int // the place of the one last looked at
}

// The list's axis: how far over the hottest critical point it goes and how far
// apart its marks are, in kelvin.
const (
	overHottest = 1.02
	markEvery   = 200
	roomWarm    = 293.15
)

// inOrder are the places of the substances as they are listed: water and its like
// first or by name.
func (d *Desk) inOrder() []int {
	all := make([]int, len(d.Fluids))
	for i := range all {
		all[i] = i
	}
	slices.SortFunc(all, func(a, b int) int {
		one, other := &d.Fluids[a], &d.Fluids[b]
		if d.page.Phases.ByName {
			return strings.Compare(one.Name, other.Name)
		}
		return cmp.Compare(one.Listed, other.Listed)
	})
	return all
}

// TheSubstances is the list of the substances (FR-208).
func (d *Desk) TheSubstances() SubstancesPage {
	const digits = 4
	page := SubstancesPage{Title: "Where each can be a liquid", ByName: d.page.Phases.ByName, Chosen: slices.Index(d.inOrder(), d.page.Phases.Of)}
	for i := range d.Fluids {
		page.Across.To = max(page.Across.To, overHottest*d.Fluids[i].Critical.T)
	}
	for t := 0.; t < page.Across.To; t += markEvery {
		page.Across.Marks = append(page.Across.Marks, Mark{page.Across.Part(t), plain(t) + " K"})
	}
	page.Room = Mark{page.Across.Part(roomWarm), "20 °C"}
	for _, i := range d.inOrder() {
		s := &d.Fluids[i]
		from, to := s.Triple.T, s.Critical.T
		page.Of = append(page.Of, SubstanceLine{
			At: i, Name: s.Name, Formula: s.Formula, Span: [2]float64{page.Across.Part(from), page.Across.Part(to)},
			Words: figures.Plain(from, digits).String() + " to " + figures.Plain(to, digits).String() + " K",
		})
	}
	return page
}

// List shows the substances as a list, else as their diagrams.
func (d *Desk) List(diagrams bool) {
	d.page.Phases.View = AllSubstances
	if diagrams {
		d.page.Phases.View = AllDiagrams
	}
}

// Sort changes the order of the substances between by name and as first shown.
func (d *Desk) Sort() { d.page.Phases.ByName = !d.page.Phases.ByName }

// SubstanceTile is a substance on a page of small diagrams.
type SubstanceTile struct {
	At            int
	Name, Formula string
	Diagram       Diagram
	Notes         [2]string
}

// Diagrams are the substances' small diagrams (FR-060).
func (d *Desk) Diagrams() (out []SubstanceTile) {
	for _, i := range d.inOrder() {
		s := &d.Fluids[i]
		notes := [2]string{"Triple point " + plain(s.Triple.T) + " K", "Critical point " + plain(s.Critical.T) + " K"}
		switch {
		case s.Superfluid:
			notes[0] = "Superfluid below " + plain(s.Triple.T) + " K: not held"
		case len(s.Frosts) == 0:
			notes = [2]string{"Triple " + plain(s.Triple.T) + " K, critical " + plain(s.Critical.T) + " K", "Grey: the solid's border is not held"}
		}
		out = append(out, SubstanceTile{i, s.Name, s.Formula, d.diagram(i), notes})
	}
	return out
}

// unheld says which border of the solid is not held; empty where all are.
func unheld(s *fluids.Substance) string {
	switch {
	case s.Superfluid || len(s.Frosts) > 0:
		return ""
	case len(s.Melts) == 0:
		return "Its melting line is not held here: a cold or a squeezed state may be solid."
	}
	return "Where the solid turns to vapour is not held here."
}

// The units small figures are told in: a liquid's viscosity in mPa·s and a gas's
// in µPa·s, how much a liquid shrinks for each GPa and a gas for each MPa.
const (
	milli, micro = 1e3, 1e6
	mega, giga   = 1e6, 1e9
	thin         = 0.1  // mPa·s
	soft         = 1000 // /GPa
	flowDigits   = 4
)

func inUnit(v float64, unit string) string {
	return strings.TrimSpace(figures.Near(v, flowDigits).String() + " " + unit)
}

// flow is a figure of flow in a row; without one it says why.
func flow(label string, held bool, v, least float64, say func(float64) string) atlas.Row {
	switch {
	case !held:
		return atlas.Plain(label, "no equation held")
	case !(v > least) || math.IsInf(v, 0):
		return atlas.Plain(label, atlas.NotKnown)
	}
	return atlas.Plain(label, say(v))
}

func noted(r atlas.Row, note string) atlas.Row {
	r.Note = note
	return r
}

// energies, flowing and squeezed are the figures of one phase under three headings.
func energies(of fluids.Properties) []atlas.Row {
	inner := of
	inner.H = of.U // told to as many places as the enthalpy
	return []atlas.Row{
		atlas.Plain("Enthalpy", figured(fluids.Enthalpy, of)+" kJ/kg"), atlas.Plain("Entropy", figured(fluids.Entropy, of)+" kJ/(kg·K)"),
		atlas.Plain("Internal energy", figured(fluids.Enthalpy, inner)+" kJ/kg"),
		noted(atlas.Plain("Heat capacity", figured(fluids.Cp, of)+" kJ/(kg·K)"), "set pressure"), noted(atlas.Plain("Heat capacity", figured(fluids.Cv, of)+" kJ/(kg·K)"), "set volume"),
	}
}

func flowing(s *fluids.Substance, t float64, of fluids.Properties) []atlas.Row {
	f, err := s.Flows(t, of)
	runs, warms := err == nil && len(s.Viscosity.Parts) > 0, err == nil && len(s.Conductivity.Parts) > 0
	out := []atlas.Row{
		flow("Viscosity", runs, f.Viscosity, 0, func(v float64) string {
			if v*milli < thin {
				return inUnit(v*micro, "µPa·s")
			}
			return inUnit(v*milli, "mPa·s")
		}),
		flow("Conducts heat", warms, f.Conductivity, 0, func(v float64) string { return inUnit(v, "W/(m·K)") }),
	}
	if runs && warms {
		out = append(out, flow("Prandtl number", true, f.Prandtl(of), 0, func(v float64) string { return inUnit(v, "") }))
	}
	return out
}

func squeezed(of fluids.Properties) []atlas.Row {
	shrinks := inUnit(of.Shrinks*giga, "/GPa")
	if of.Shrinks*giga > soft {
		shrinks = inUnit(of.Shrinks*mega, "/MPa")
	}
	return []atlas.Row{
		atlas.Plain("Speed of sound", figures.Near(of.Sound, digits).String()+" m/s"), atlas.Plain("Shrinks when squeezed", shrinks),
		atlas.Plain("Grows with heat", inUnit(of.Grows, "/K")), atlas.Plain("Beside an ideal gas", inUnit(of.Z, "")),
	}
}

// pressed is a pressure in the unit that keeps it short.
func pressed(p float64) string {
	const kilo, digits = 1e3, 5
	switch {
	case p >= mega:
		return figures.Near(p/mega, digits).String() + " MPa"
	case p >= kilo:
		return figures.Near(p/kilo, digits).String() + " kPa"
	}
	return figures.Near(p, digits).String() + " Pa"
}

// TheSubstanceSheet is every figure of the substance chosen as it is set (FR-209).
func (d *Desk) TheSubstanceSheet() atlas.Figures {
	s, st := d.substance(), d.state()
	page := atlas.Figures{Name: s.Name, Symbol: s.Formula, Under: d.setTo(st), Back: "Its diagram", At: d.page.Phases.Of}
	add := func(title string, rows ...atlas.Row) {
		page.Groups = append(page.Groups, atlas.Group{Title: title, Rows: rows})
	}
	var names []string
	for _, p := range st.Phases {
		names = append(names, strings.ToLower(PhaseNames[p]))
	}
	stands := []atlas.Row{atlas.Plain("Phase", cmp.Or(strings.Join(names, " with "), "not known"))}
	boils, latent := st.P > 0 && st.P < s.Critical.P, s.Latent(st.P)
	if len(st.Of) == 1 {
		stands = append(stands, atlas.Plain("Density", figured(fluids.Density, st.Of[0])+" kg/m³"), atlas.Plain("Volume", reckoned(st.V*litres)+" l/kg"))
	}
	if t, ok := s.BoilsAt(st.P); ok && boils {
		stands = append(stands, noted(atlas.Plain("Boils", reckoned(t)+" K"), "at this pressure"))
	}
	if st.T >= s.Triple.T && st.T < s.Critical.T {
		stands = append(stands, noted(atlas.Plain("Vapour pressure", pressed(s.Boils(st.T))), "at this temperature"))
	}
	add("Where it stands", stands...)
	var heat []atlas.Row
	if latent > 0 {
		heat = []atlas.Row{noted(atlas.Plain("Heat to boil it", figures.Near(latent/joules, digits).String()+" kJ/kg"), "at this pressure")}
	}
	var surface []atlas.Row
	if v := s.Surface(st.T); v > 0 {
		surface = []atlas.Row{noted(atlas.Plain("Surface tension", inUnit(v*milli, "mN/m")), "beside its vapour")}
	}
	switch len(st.Of) {
	case 0:
		add("No figures here", atlas.Row{Label: "Why", Note: d.why(st)})
	case 1:
		of, flows := st.Of[0], flowing(s, st.T, st.Of[0])
		if len(st.Phases) > 0 && st.Phases[0] == fluids.Liquid {
			flows = append(flows, surface...)
		}
		add("Energy", append(energies(of), heat...)...)
		add("Flow", flows...)
		add("Sound and squeezing", squeezed(of)...)
	default:
		add("Between the two", append(heat, surface...)...)
		for i, of := range st.Of {
			first := atlas.Plain("Density", figured(fluids.Density, of)+" kg/m³")
			add(PhaseNames[st.Phases[i]], slices.Concat([]atlas.Row{first}, energies(of), flowing(s, st.T, of), squeezed(of))...)
		}
	}
	triple := "Triple point"
	if s.Superfluid {
		triple = "Superfluid below"
	}
	const grams, massDigits = 1000, 6
	add("Always the same", atlas.Plain(triple, pinned(triple, s.Triple).Figures), atlas.Plain("Critical point", pinned("", s.Critical).Figures),
		atlas.Plain("Molar mass", figures.Near(s.Molar*grams, massDigits).String()+" g/mol"))
	return page
}

// setTo says what the substance is set to.
func (d *Desk) setTo(st fluids.State) string {
	b := d.boxes(st)
	at := &d.page.Phases
	var set []string
	for q := range Quantities {
		if q != at.Worked {
			set = append(set, b[q].Value)
		}
	}
	return fmt.Sprintf("At %s and %s", set[0], set[1])
}
