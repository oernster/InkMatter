package application

import (
	"strings"

	"inkmatter/internal/domain/fluids"
)

// iapwsRights is how the association asks to be named where what it published is
// passed on.
const iapwsRights = "The International Association for the Properties of Water and Steam, IAPWS R14-08(2011), which may be published in whole or in part with this acknowledgement."

func (d *Desk) aboutPhases() []string {
	names := func(s *fluids.Substance) string { return s.Name + ": " + s.Paper }
	var papers, ranges []string
	for i := range d.Fluids {
		s := &d.Fluids[i]
		papers = append(papers, names(s))
		ranges = append(ranges, s.Name+" "+rangeOf(s))
	}
	return []string{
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

func (d *Desk) aboutMaterials() []string {
	return []string{
		"Figures: Wikipedia's articles and data boxes, under CC BY-SA 4.0, each at a recorded revision. The digits are the source's; only the unit may differ by a power of ten.",
		"A figure of a solid can depend on its temperature, its purity and the direction it is measured in. What the source says of these stands beside the figure; where nothing does, it says nothing.",
		"Structures: the edges of the elements' cells are from Arblaster, 2018, as Wikipedia gives them. Those of gallium nitride, quartz and ice, with the places of their atoms, are from the Crystallography Open Database, whose files for them are in the public domain. Each page names the authors.",
		"For the others the edges are those of the material's own data box and the atoms stand as in every crystal of the kind it names, such as rock salt. Each was checked against its density. Where that could not be done, the atoms are not drawn.",
		"The edge of graphene's pattern is worked out from the 142 pm between its atoms. A molecule of C₆₀ is drawn with all its joins alike at their average; in truth those between two hexagons are a little shorter.",
		"A line between two balls joins neighbours. It is not drawn in the metals, whose outer electrons belong to the whole crystal.",
		"Each structure is that of the pure solid at the temperature named. Iron and titanium change theirs when hot, as do quartz and ice under other conditions.",
		fromWords,
	}
}
