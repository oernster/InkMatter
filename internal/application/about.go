package application

import (
	"fmt"

	"remarkablepro-common/application/story"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

// Figures is the page About these figures for the subject showing (FR-004): its
// sources, what they leave out and the conditions the figures hold for. The
// front page has every subject's.
func (d *Desk) Figures() story.View {
	v := story.View{Title: FiguresName}
	of := []Subject{d.page.Subject}
	if d.page.Subject == Front {
		of = Subjects
	}
	for _, s := range of {
		var heading string
		var words []string
		switch s {
		case Elements:
			heading, words = "Elements: measured, unless a word beside the figure says otherwise", d.aboutElements()
		case Nuclides:
			heading, words = "Nuclides: evaluated, the choice of experts among measurements", d.aboutNuclides()
		case Phases:
			heading, words = "Phases: worked out by each substance's published equation of state", d.aboutPhases()
		case Materials:
			heading, words = "Materials: measured", d.aboutMaterials()
		default:
			heading, words = d.topic(s).figures()
		}
		v.Body = append(v.Body, story.Block{Text: heading, Heading: true})
		for _, w := range append(words, notFor) {
			v.Body = append(v.Body, story.Block{Text: w})
		}
	}
	return v
}

const (
	notFor    = "This is an atlas to explore. It is not fit for engineering, laboratory safety or medical use."
	fromWords = "The words are whole sentences of Wikipedia's articles, unchanged, under CC BY-SA 4.0. Each article opens with Read about it."
	fromIAEA  = "Source: the International Atomic Energy Agency's LiveChart of Nuclides, whose figures may be copied with this acknowledgement. The table is the one of %s."
)

func (d *Desk) aboutElements() []string {
	none := func(p elements.Property) int { return d.Table.Shade(p).None }
	return []string{
		"Source: Wikipedia's data box for each element and its tables of electron affinities, under CC BY-SA 4.0. Each figure is as written there, in SI units.",
		"A standard atomic weight is that of an element's ordinary materials beside a twelfth of carbon-12's. Where materials differ it is a range. An element with none shows the mass number of its longest-lived nuclide in brackets, which is not a weight.",
		"Electronegativity is on Pauling's scale. The radius is the covalent one; radii of other sorts are left out since they cannot be compared with it.",
		"The state is at 0 °C and 101,325 Pa. Melting and boiling points are at ordinary pressure; carbon, arsenic and red phosphorus turn from solid to gas there, so their pages give where they sublime.",
		"Where the source gives several forms of an element, the first one is used and named. Density says at what temperature it holds. Boron has none here, since the source gives only its liquid's.",
		"Predicted, calculated, estimated and extrapolated are the source's own words for a figure nobody has measured. No gap is filled from an element's neighbours.",
		fmt.Sprintf("Not known to the source: %d melting points, %d boiling points, %d electronegativities, %d electron affinities and %d heats conducted.",
			none(elements.Melting), none(elements.Boiling), none(elements.Negativity), none(elements.Affinity), none(elements.Conductivity)),
		"Authors sort the elements into families in different ways. Here the post-transition metals and the metalloids follow a common choice; the heaviest elements, whose chemistry is not known, have a family of their own.",
		"The rings of the drawing show how many electrons each shell holds. Electrons do not travel on rings.",
		"The shares in nature are those of the table of nuclides. " + fmt.Sprintf(fromIAEA, d.Dated),
		fromWords,
	}
}

func (d *Desk) aboutNuclides() []string {
	unknown := 0
	for _, n := range d.Chart.All {
		if n.Life.Kind == nuclides.Unknown {
			unknown++
		}
	}
	return []string{
		fmt.Sprintf(fromIAEA, d.Dated),
		fmt.Sprintf("It holds %s nuclides in their ground state: %s stable and %s with no half-life known. States of higher energy are left out. The towers leave out the %d with no proton, which belong to no element.",
			Count(len(d.Chart.All)), Count(d.Chart.Count[nuclides.StableBand]), Count(unknown), len(d.Chart.Of(0))),
		fmt.Sprintf("Of %d nuclides all that is known is that the half-life is longer than some time under a second. They have the colour of one not known, with the limit written beside it.", d.Chart.Count[nuclides.UnknownBand]-unknown),
		"Stable is written only where the source says so. More than, less than and about are the source's own marks. The figure after ± is how far off the last digits may be.",
		"The shortest-lived are known by the width of their state in energy. Their half-life is worked out from it; the page gives the width too.",
		"A year is one of 365.2422 days.",
		"Brackets round a spin and parity mean that they are not certain. A mass marked estimated comes from the trend among its neighbours. Masses are of the whole atom, with its electrons.",
		"The shares of the ways of decay need not add up to 100: a rare one or one not yet measured may be missing.",
		"The curve follows from the half-life alone: half is left after each. It holds for a great many nuclei. Nobody can say when any one of them will decay. Times beside it are worked out to as many digits as the half-life has, two at least.",
		fromWords,
	}
}
