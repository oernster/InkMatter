// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved drawings and of the screens made to
// match them. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what every atlas shares, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Shades  []image.Rectangle // the buttons of the elements' properties
	Front   Front
	Table   Table
	Element Element
	Compare Compare
	Towers  Towers
	Upright Upright
	Chart   Chart
	Region  Region
	Nuclide Nuclide
	Nucleus Nucleus
	Chain   Chain

	Phases     Phases
	Substances Substances
	Substance  Substance
	Setting    Setting
	Path       Path
	Families   Families
	Family     Family
	Ranked     Ranked
	Material   Material
	Solids     Solids

	Superconductors  Superconductors
	Spectra          Spectra
	Crystals         Crystals
	Electromagnetism Electromagnetism
	Extremes         Extremes
	Molecules        Molecules
}

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

// base fills in what both layouts share.
func base(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	g.Shades = shades(g.Geometry)
	g.substances()
	g.families()
	g.nuclei()
	g.superconductors()
	g.spectra()
	g.crystals()
	g.electromagnetism()
	g.extremes()
	g.molecules()
	return g
}

// The two layouts.
var (
	Landscape = landscape()
	Portrait  = portrait()
)

// shades are places for thirteen buttons under a page's head.
func shades(g atlas.Geometry) (out []image.Rectangle) {
	const many, tall, gap = 13, 130, 20
	across := 2
	if g.Wide() {
		across = 3
	}
	w := (g.Room() - (across-1)*gap) / across
	for i := range many {
		out = append(out, rect(atlas.Margin+i%across*(w+gap), atlas.PageTop+gap+i/across*(tall+gap), w, tall))
	}
	return out
}
