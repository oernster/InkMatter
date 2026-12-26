package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/fluids"
)

// phasesTopic is the desk as this subject uses it.
type phasesTopic struct{ *Desk }

// substanceKey starts the key of notes about a substance.
const substanceKey = "substance-"

// one reports whether the page is about one substance.
func (at PhasesAt) one() bool { return at.View != AllSubstances && at.View != AllDiagrams }

func (t phasesTopic) Heading() string { return Phases.String() }
func (t phasesTopic) Basis() string   { return workedOut }

func (t phasesTopic) Credits() string {
	const coolprop = "Coefficients: CoolProp, MIT licence."
	switch {
	case !t.page.Phases.one():
		return "Equations of state from the papers named on each page. " + coolprop
	case t.page.Phases.View == AllOfSubstance:
		return "By " + t.papers() + ". " + coolprop
	}
	return "Equation of state: " + t.substance().Paper + ". " + coolprop
}

// papers are those the figures of the substance chosen are by, each once.
func (t phasesTopic) papers() string {
	s := t.substance()
	all := []string{s.Paper}
	for _, by := range []string{s.Viscosity.Paper, s.Conductivity.Paper} {
		if by != "" && !slices.Contains(all, by) {
			all = append(all, by)
		}
	}
	return strings.Join(all, "; ")
}

func (t phasesTopic) Reading() string { return t.substance().Name }
func (t phasesTopic) Mend(p *Page)    { p.Phases = t.usablePhases(p.Phases) }
func (t phasesTopic) Enter()          { t.page.Phases.View = AllSubstances }
func (t phasesTopic) Lead()           { t.Enter() }

func (t phasesTopic) Step(n int) {
	of := t.inOrder()
	if i := slices.Index(of, t.page.Phases.Of) + n; i >= 0 && i < len(of) {
		view, warm := t.page.Phases.View, t.page.Phases.Warm
		t.OpenSubstance(of[i])
		t.page.Phases.View, t.page.Phases.Warm = view, warm
	}
}

func (t phasesTopic) Called() string {
	at, name := t.page.Phases, t.substance().Name
	switch {
	case at.View == AllSubstances:
		return "Where each can be a liquid"
	case at.View == AllDiagrams:
		return "The phase diagrams"
	case at.View == AllOfSubstance:
		return allOf(name)
	case at.View == OneSubstance:
		return name + " at a state"
	case at.Warm:
		return name + " at one temperature"
	}
	return name + " at one pressure"
}

func (t phasesTopic) Matter() (atlas.Thing, bool) {
	s := t.substance()
	return atlas.Thing{Key: substanceKey + s.Key, Name: s.Name, Sort: "Substance"}, t.page.Phases.one()
}

// Entries are none: Find looks through the substances itself.
func (t phasesTopic) Entries() []atlas.Findable[Page] { return nil }

// Keyed is a substance as it was last set.
func (t phasesTopic) Keyed(key string) (p Page, ok bool) {
	i := slices.IndexFunc(t.Fluids, func(s fluids.Substance) bool { return substanceKey+s.Key == key })
	if i < 0 {
		return p, false
	}
	at := t.on(t.page)
	at.OpenSubstance(i)
	return at.page, true
}

// iapwsRights is how the association asks to be named where what it published is
// passed on.
const iapwsRights = "The International Association for the Properties of Water and Steam, IAPWS R14-08(2011), which may be published in whole or in part with this acknowledgement."

func (t phasesTopic) Behind() (heading string, words []string) {
	names := func(s *fluids.Substance) string { return s.Name + ": " + s.Paper }
	var papers, ranges []string
	for i := range t.Fluids {
		s := &t.Fluids[i]
		papers = append(papers, names(s))
		ranges = append(ranges, s.Name+" "+rangeOf(s))
	}
	return "Phases: worked out by each substance's published equation of state", []string{
		"Every figure is worked out on the tablet from an equation of state: one formula fitted by its authors to a great many measurements. " + strings.Join(papers, "; ") + ".",
		"The coefficients are those CoolProp holds, version 8.1.0, under the MIT licence. Its file for water has two figures of a melting pressure the wrong way round; the atlas uses the one IAPWS printed.",
		"The border of ice comes from equations of their own. " + iapwsRights,
		"Each equation holds within limits: " + strings.Join(ranges, "; ") + ". Outside them no figure is given.",
		"The equations are of the liquid and the gas. A solid has no figures. Where no line is held between it and the liquid or the vapour, the diagram is grey there and says so. Hydrogen's melting line is left out: the one in its file misses the triple point.",
		"Viscosity and conduction of heat are by equations of their own, whose papers each page of figures names. Their files do not say how far those hold; far from everyday conditions take them with care. Where none is held, the page says so.",
		"Vapour is the gas below the critical temperature, which pressing can turn to liquid. Gas is above it. Past both the critical temperature and the critical pressure the substance is supercritical: neither a liquid nor a gas.",
		"The dashed edges of the supercritical part are drawn by custom. Nothing sudden happens on crossing them.",
		"Where two phases stand together, temperature and pressure do not say how much there is of each. The volume does.",
	}
}
