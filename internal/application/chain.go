package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/nuclides"
)

// Held is where a nuclide stands on the curve of how firmly nuclei are held: by
// its mass number and by the energy for each particle.
type Held struct {
	Name   string
	A, MeV float64
}

// NucleusPage is every figure of a nuclide with its place on that curve (FR-205).
// Of is nil for one whose energy the source does not give.
type NucleusPage struct {
	Name           string
	Groups         []atlas.Group
	Line           [][2]float64
	Iron           Held
	Of             *Held
	Earlier, Later bool
}

// CurveOfFirmness titles the curve and names what runs along it.
const (
	CurveOfFirmness = "Energy that holds each particle, MeV"
	AlongFirmness   = "protons and neutrons together"
)

// The nuclide marked on every such curve: the one of iron nearly all of it is.
const inIron56 = 30

// energyPlaces is to how many places of a MeV an energy is shown.
const energyPlaces = 4

// energy is one in MeV, to no more places than are shown.
func energy(m nuclides.Measure) string {
	d := m.Of
	if over := d.Places - energyPlaces; over > 0 {
		if over >= d.Count() {
			return "0 MeV"
		}
		d = d.Round(d.Count() - over)
	}
	return d.String() + " MeV"
}

const estimate = "estimated"

// more is a row of a figure of n; none where the source lacks it.
func more(n nuclides.Nuclide, f nuclides.Figure, label, note, unit string) []atlas.Row {
	m := n.More[f]
	if !m.Known {
		return nil
	}
	if m.Guessed {
		note = strings.TrimPrefix(note+", "+estimate, ", ")
	}
	r := atlas.Plain(label, energy(m))
	if unit != "" {
		r = atlas.Plain(label, m.Of.String()+unit)
		if m.Up.Digits != 0 {
			r.Value = m.Of.String() + " ± " + m.Up.String() + unit
		}
	}
	r.Note = note
	return []atlas.Row{r}
}

// capital is words with a capital at their start.
func capital(words string) string { return strings.ToUpper(words[:1]) + words[1:] }

// TheNucleus is that page.
func (d *Desk) TheNucleus() NucleusPage {
	n := d.nuclide()
	of := d.Chart.Of(n.Z)
	i := d.among(of)
	page := NucleusPage{Name: d.name(n.Z, n.N), Line: d.firmest, Iron: d.held(d.Table.Of(iron).Z, inIron56), Earlier: i > 0, Later: i < len(of)-1}
	if n.More[nuclides.Binding].Known {
		at := d.held(n.Z, n.N)
		page.Of = &at
	}
	inside := []atlas.Row{atlas.Plain("Protons", fmt.Sprint(n.Z)), atlas.Plain("Neutrons", fmt.Sprint(n.N))}
	inside = append(inside, more(n, nuclides.Radius, "Radius", "of its charge", " fm")...)
	inside = append(inside, atlas.Plain("Spin and parity", spinOf(n)), atlas.Plain("Mass", mass(n.Mass)))
	inside = append(inside, more(n, nuclides.Magnetic, "Magnetic moment", "", " µN")...)
	inside = append(inside, more(n, nuclides.Quadrupole, "Quadrupole moment", "", " b")...)
	inside = append(inside, atlas.Plain("Share in nature", inNature(n.Share)))
	if n.Found > 0 {
		inside = append(inside, atlas.Plain("Known since", fmt.Sprint(n.Found)))
	}
	page.Groups = []atlas.Group{{Title: "Nucleus", Rows: inside}}
	firmly := more(n, nuclides.Binding, "Each particle", "on average", "")
	firmly = append(firmly, more(n, nuclides.NeutronOut, "To take a neutron out", "", "")...)
	if firmly = append(firmly, more(n, nuclides.ProtonOut, "To take a proton out", "", "")...); len(firmly) > 0 {
		page.Groups = append(page.Groups, atlas.Group{Title: "How firmly it is held", Rows: firmly})
	}
	whole, short, note := halfLife(n.Life)
	page.Groups = append(page.Groups, atlas.Group{Title: "How it breaks up", Rows: append([]atlas.Row{{Label: "Half-life", Note: note, Value: whole, Short: short}}, d.breaks(n)...)})
	return page
}

// breaks is a row for each way n decays: its share with the energy it lets go,
// else what it leaves.
func (d *Desk) breaks(n nuclides.Nuclide) (out []atlas.Row) {
	for _, way := range n.Decays {
		r := atlas.Row{Label: "By " + way.Name()}
		if way.Share.Known {
			r.Note = way.Share.Of.String() + "%"
		}
		if m, ok := n.LetsGo(way); ok {
			r.Value = energy(m) + " let go"
		} else if z, of, ok := n.Leaves(way); ok {
			r.Value = "leaves " + d.lower(z, of)
		} else {
			r.Value = "splits in many ways"
		}
		r.Short = r.Value
		out = append(out, r)
	}
	return out
}

func (d *Desk) held(z, n int) Held {
	i, _ := d.Chart.At(z, n)
	return heldOf(d.Chart.All[i], d.name(z, n))
}

func heldOf(n nuclides.Nuclide, name string) Held {
	return Held{name, float64(n.A()), n.More[nuclides.Binding].Of.Float()}
}

func firmestOf(from Sources) (line [][2]float64) {
	for _, n := range from.Chart.Firmest() {
		at := heldOf(n, "")
		line = append(line, [2]float64{at.A, at.MeV})
	}
	return line
}

// ChainStep is a nuclide of a chain: its element with its short name, how long it
// lasts, that in two short lines and what it does.
type ChainStep struct {
	Z, A        int
	Name, Short string
	Life        string
	Lines       [2]string
	Does        string
	Sort        nuclides.Sort
}

// ChainPage is what a nuclide becomes (FR-206): the sorts of step in it with what
// each means; what it leaves out.
type ChainPage struct {
	Title string
	Steps []ChainStep
	Sorts []nuclides.Sort
	Note  string
}

// Becomes shows it.
func (d *Desk) Becomes() { d.page.Nuclides.View = ItsChain }

// SortWords are what a sort of decay does: beside one that does it and on the key.
var SortWords = [nuclides.Sorts]struct{ Does, Means string }{
	nuclides.Settled:   {"", "stable"},
	nuclides.Alpha:     {"lets go an alpha", "lets go an alpha: two protons, two neutrons"},
	nuclides.BetaMinus: {"beta minus", "beta minus: a neutron becomes a proton"},
	nuclides.Capture:   {"takes in an electron", "a proton becomes a neutron"},
	nuclides.Another:   {"", "decays some other way"},
	nuclides.Lost:      {"", "the way is not known"},
}

// TheChain is that page.
func (d *Desk) TheChain() ChainPage {
	at := d.page.Nuclides
	steps, end := d.Chart.Chain(at.Z, at.N)
	page := ChainPage{Title: "What " + d.lower(at.Z, at.N) + " becomes"}
	unsure, aside := false, []string(nil)
	for i, s := range steps {
		one := ChainStep{Z: s.Z, A: s.A(), Short: d.symbol(s.Z, s.N), Name: "Neutrons", Sort: s.Way.Sort()}
		if s.Z > 0 {
			one.Name = d.Table.Of(s.Z).Name
		}
		one.Life, one.Lines = inLines(s.Life)
		switch {
		case s.Life.Kind == nuclides.Stable:
			one.Sort = nuclides.Settled
		case end == nuclides.NoWay && i == len(steps)-1:
			one.Sort = nuclides.Lost
		}
		if one.Does = SortWords[one.Sort].Does; one.Sort == nuclides.Another || s.Way.Code == "B+" {
			one.Does = s.Way.Name()
		}
		if !slices.Contains(page.Sorts, one.Sort) {
			page.Sorts = append(page.Sorts, one.Sort)
		}
		page.Steps = append(page.Steps, one)
		unsure = unsure || s.Unsure
		for _, o := range s.Others {
			aside = append(aside, fmt.Sprintf("%s %s%%", one.Short, o.Share.Of))
		}
	}
	last := steps[len(steps)-1]
	if len(steps) == 1 && end == nuclides.AtStable {
		page.Note = d.stays(last.Z, last.N)
		return page
	}
	page.Note = strings.Join(slices.DeleteFunc([]string{d.ends(last, end), leftOut(aside, unsure), "Only ground states are shown."},
		func(s string) bool { return s == "" }), " ")
	return page
}

// leftOut tells of the ways a chain does not follow.
func leftOut(aside []string, unsure bool) string {
	const told = 4
	switch n := len(aside); {
	case unsure:
		return "Where the shares of several ways are not known, the first the source lists is followed."
	case n == 0:
		return "The way nearly every nucleus goes; ways taken by fewer than 1 in 1,000 are left out."
	case n > told:
		return fmt.Sprintf("The likeliest way at each step; other ways are left out at %d places, the first %s.", n, aside[0])
	}
	return "The likeliest way at each step. Other ways are left out: " + strings.Join(aside, ", ") + "."
}

// ends says why a chain stops before a stable nuclide (FR-207).
func (d *Desk) ends(last nuclides.Step, end nuclides.End) string {
	name := d.name(last.Z, last.N)
	switch end {
	case nuclides.Splits:
		return name + " splits in ways nobody can name beforehand."
	case nuclides.NotHeld:
		z, n, _ := last.Leaves(last.Way)
		return "What " + d.lower(last.Z, last.N) + " leaves, " + made(nuclides.Nuclide{Z: z, N: n}) + ", is not in the source."
	case nuclides.NoWay:
		return "The source does not give how " + d.lower(last.Z, last.N) + " decays."
	case nuclides.Backwards:
		return name + " leads back to one before it."
	}
	return ""
}

// stays says that a nuclide is stable.
func (d *Desk) stays(z, n int) string {
	return d.name(z, n) + " is stable: no decay of it has been seen."
}

// inLines is a half-life whole and as two short lines: the figure and its unit.
func inLines(l nuclides.Life) (whole string, lines [2]string) {
	_, whole, _ = halfLife(l)
	switch l.Kind {
	case nuclides.Unknown:
		return whole, [2]string{"not", "known"}
	case nuclides.Stable:
		return capital(whole), [2]string{capital(whole)}
	}
	short := strings.NewReplacer(" billion", " bn", " million", " mn", before[l.Mark].long, before[l.Mark].short).Replace(whole)
	cut := strings.LastIndex(short, " ")
	return whole, [2]string{short[:cut], short[cut+1:]}
}
