// Package paint draws the atlas's own frames in one layout, each with the places
// on it that answer a tap, so that what is drawn and what answers cannot differ.
// The frames every atlas has are the shared painter's, which this one embeds. It
// places what the application worded; it words nothing itself but its own
// buttons and the labels of its drawings.
package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/ui/layout"
)

// Credits are what About says the atlas ships from others (FR-003).
var Credits = []screens.Credit{
	{Project: "Nuclides: the IAEA's LiveChart of Nuclides", Terms: "See About these figures"},
	{Project: "Phases: CoolProp (MIT licence) and IAPWS", Terms: "See About these figures"},
	{Project: "Materials, crystals: Crystallography Open Database", Terms: "Public domain files"},
	{Project: "Superconductors: NIMS SuperCon Datasheet, 2024", Terms: "CC BY 4.0"},
	{Project: "Spectra: US National Bureau of Standards. Molecules: PubChem", Terms: "Public domain"},
	{Project: "Figures of elements and materials, words: Wikipedia", Terms: "CC BY-SA 4.0"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	*atlas.Painter
	g    layout.Geometry
	mark image.Image // the app's icon as drawn on the front page; nil for none
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About) *Painter {
	p := &Painter{Painter: atlas.New(g.Geometry, fonts, about, firsts), g: g}
	p.mark = p.Mark(g.Front.Mark)
	return p
}

// Geometry is where everything sits.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// sheet is a frame being drawn.
type sheet struct {
	*atlas.Sheet
	p *Painter
	g layout.Geometry
}

func (p *Painter) over(s *atlas.Sheet) *sheet { return &sheet{Sheet: s, p: p, g: p.g} }

func (p *Painter) sheet() *sheet { return p.over(p.Blank()) }

// head is a page with its icon, its title over the app's name and the word for its
// kind of figure (FR-002).
func (p *Painter) head(of worded.Head) *sheet { return p.over(p.Head(of)) }
