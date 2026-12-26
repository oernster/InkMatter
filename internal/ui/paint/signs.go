package paint

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

type stroke = [][2]float64

// first is the control that goes to the page a subject opens on.
func first(label string, sign atlas.Sign) atlas.Control {
	return atlas.Control{Label: label, Sign: sign, Nav: atlas.NavFirst}
}

// firsts go from a page of a subject to the one it opens on and from every figure
// of a thing back to its first page. A subject without a control has atlas.ToList.
var firsts = atlas.Firsts{
	Control: map[int]atlas.Control{
		int(application.Elements): first("Table", stacks), int(application.Nuclides): first("Towers", stacks), int(application.Phases): first("Phases", graph),
		int(application.Materials): atlas.ToList, int(application.Superconductors): atlas.ToList, int(application.Spectra): atlas.ToList,
		int(application.Crystals): atlas.ToList, int(application.Electromagnetism): atlas.ToList, int(application.Extremes): atlas.ToList,
		int(application.Molecules): atlas.ToList,
	},
	Act: map[int]atlas.Act{
		int(application.Elements): About, int(application.Phases): Diagram, int(application.Materials): AboutMaterial, int(application.Extremes): DrawExtreme,
		int(application.Superconductors): OpenSuperconductor, int(application.Crystals): OpenForm, int(application.Molecules): OpenMolecule,
	},
}

func strokes(c canvas.Canvas, lines ...stroke) {
	screens.Strokes(c, theme.Black, atlas.SignStroke, lines...)
}

func stacks(c canvas.Canvas) {
	strokes(c, stroke{{-28, 26}, {-28, -26}, {-10, -26}, {-10, 26}}, stroke{{-10, -8}, {10, -8}, {10, 26}}, stroke{{10, -20}, {28, -20}, {28, 26}, {-28, 26}})
}

func graph(c canvas.Canvas) {
	strokes(c, stroke{{-26, -28}, {-26, 28}, {28, 28}}, stroke{{-22, 21}, {-10, 17}, {-3, 11}, {1, 2}, {5, -26}}, stroke{{1, 2}, {14, -3}, {25, -14}})
}
