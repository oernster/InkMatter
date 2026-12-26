package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/nuclides"
)

// nuclidesTopic is the desk as this subject uses it.
type nuclidesTopic struct{ *Desk }

// nuclideKey is the key of notes about a nuclide, by its protons and neutrons.
const nuclideKey = "nuclide-%d-%d"

func (t nuclidesTopic) Heading() string { return Nuclides.String() }
func (t nuclidesTopic) Basis() string   { return evaluated }

func (t nuclidesTopic) Credits() string {
	const iaea = "IAEA LiveChart of Nuclides, "
	switch t.page.Nuclides.View {
	case AllOfNuclide, ItsChain:
		return "Figures: " + iaea + t.Dated + "."
	case OneNuclide:
		return "Figures: " + iaea + t.Dated + ". Words: " + fromWikipedia
	}
	return "Nuclides: " + iaea + t.Dated + "."
}

func (t nuclidesTopic) Reading() string {
	n := t.nuclide()
	if p, ok := t.Book.Nuclides[t.name(n.Z, n.N)]; ok {
		return p.Article
	}
	if n.Z == 0 {
		return neutronName
	}
	return "Isotopes of " + t.Table.Of(n.Z).Lower()
}

func (t nuclidesTopic) Mend(p *Page) {
	n := &p.Nuclides
	if _, ok := t.Chart.At(n.Z, n.N); !ok || (n.Z == 0 && n.N == 0) {
		*n = NuclidesAt{Z: carbon, N: inCarbon14, PassedTenths: firstHalfLives * tenths}
		n.centre(t.Chart)
	}
	if n.View < 0 || n.View >= nuclidesViews || n.View == OneTower && n.Z == 0 {
		n.View = Towers
	}
	n.PassedTenths = min(max(0, n.PassedTenths), mostHalfLives*tenths)
	n.LeastZ, n.LeastN = n.held(t.Chart, n.LeastZ, n.LeastN)
	if !n.showing(n.Z, n.N) {
		n.centre(t.Chart)
	}
}

func (t nuclidesTopic) Enter() { t.page.Nuclides.View = Towers }
func (t nuclidesTopic) Lead()  { t.Enter() }

func (t nuclidesTopic) Step(n int) {
	at := &t.page.Nuclides
	if at.View == OneTower {
		if z := at.Z + n; t.Table.Has(z) {
			t.OpenTower(z)
		}
		return
	}
	of := t.Chart.Of(at.Z)
	if i := t.among(of) + n; i >= 0 && i < len(of) {
		t.choose(of[i])
	}
}

func (t nuclidesTopic) Called() string {
	at := t.page.Nuclides
	switch at.View {
	case Towers:
		return "Towers on the periodic table"
	case WholeChart:
		return "The whole chart"
	case Closer:
		return "The chart round " + t.lower(at.Z, at.N)
	case AllOfNuclide:
		return allOf(t.name(at.Z, at.N))
	case ItsChain:
		return "What " + t.lower(at.Z, at.N) + " becomes"
	case OneTower:
		return t.Table.Of(at.Z).Name + "'s tower"
	}
	return t.name(at.Z, at.N)
}

func (t nuclidesTopic) Matter() (atlas.Thing, bool) {
	at := t.page.Nuclides
	return atlas.Thing{Key: fmt.Sprintf(nuclideKey, at.Z, at.N), Name: t.name(at.Z, at.N), Sort: "Nuclide"},
		at.View == OneNuclide || at.View == AllOfNuclide || at.View == ItsChain
}

// Entries are none: Find looks through the nuclides itself.
func (t nuclidesTopic) Entries() []atlas.Findable[Page] { return nil }

func (t nuclidesTopic) Keyed(key string) (p Page, ok bool) {
	var z, n int
	if _, err := fmt.Sscanf(key, nuclideKey, &z, &n); err != nil {
		return p, false
	}
	i, ok := t.Chart.At(z, n)
	if !ok {
		return p, false
	}
	at := t.on(t.page.At(Nuclides))
	at.choose(t.Chart.All[i])
	at.OpenNuclide()
	return at.page, true
}

func (t nuclidesTopic) Behind() (heading string, words []string) {
	unknown := 0
	for _, n := range t.Chart.All {
		if n.Life.Kind == nuclides.Unknown {
			unknown++
		}
	}
	return "Nuclides: evaluated, the choice of experts among measurements", []string{
		fmt.Sprintf(fromIAEA, t.Dated),
		fmt.Sprintf("It holds %s nuclides in their ground state: %s stable and %s with no half-life known. States of higher energy are left out. The towers leave out the %d with no proton, which belong to no element.",
			atlas.Count(len(t.Chart.All)), atlas.Count(t.Chart.Count[nuclides.StableBand]), atlas.Count(unknown), len(t.Chart.Of(0))),
		fmt.Sprintf("Of %d nuclides all that is known is that the half-life is longer than some time under a second. They have the colour of one not known, with the limit written beside it.", t.Chart.Count[nuclides.UnknownBand]-unknown),
		"Stable is written only where the source says so. More than, less than and about are the source's own marks. The figure after ± is how far off the last digits may be.",
		"The shortest-lived are known by the width of their state in energy. Their half-life is worked out from it; the page gives the width too.",
		"A year is one of 365.2422 days.",
		"Brackets round a spin and parity mean that they are not certain. A mass marked estimated comes from the trend among its neighbours. Masses are of the whole atom, with its electrons.",
		"The shares of the ways of decay need not add up to 100: a rare one or one not yet measured may be missing.",
		"The curve follows from the half-life alone: half is left after each. It holds for a great many nuclei. Nobody can say when any one of them will decay. Times beside it are worked out to as many digits as the half-life has, two at least.",
		fromWords,
	}
}
