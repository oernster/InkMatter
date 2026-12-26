// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/infrastructure/packed"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

const (
	carbon = 6
	heavy  = 8 // the neutrons of carbon-14
	// the tallest towers are like this one
	mercury = 80
)

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), &testkit.Kept{}, &commonkit.Notebooks[string]{}, log.Default())
	pages := []struct {
		name string
		to   func()
		draw func(*paint.Painter) paint.Drawn
	}{
		{"front", func() {}, func(p *paint.Painter) paint.Drawn { return p.Front(d.TheFront()) }},
		{"table", func() { d.Show(application.Elements) }, func(p *paint.Painter) paint.Drawn { return p.Table(d.Head(), d.TheTable()) }},
		{"element", func() { d.OpenElement(carbon) }, func(p *paint.Painter) paint.Drawn { return p.Element(d.Head(), d.TheElement(), "") }},
		{"compare", func() { d.Beside(1, heavy) }, func(p *paint.Painter) paint.Drawn { return p.Compared(d.Head(), d.Compared()) }},
		{"towers", func() { d.Show(application.Nuclides) }, func(p *paint.Painter) paint.Drawn { return p.Towers(d.Head(), d.TheTowers()) }},
		{"tower", func() { d.OpenTower(mercury) }, func(p *paint.Painter) paint.Drawn { return p.OneTower(d.Head(), d.TheTower()) }},
		{"chart", func() { d.Whole() }, func(p *paint.Painter) paint.Drawn { return p.Chart(d.Head(), d.TheChart()) }},
		{"region", func() { d.Near(carbon, heavy) }, func(p *paint.Painter) paint.Drawn { return p.Region(d.Head(), d.Region()) }},
		{"nuclide", func() { d.OpenNuclide() }, func(p *paint.Painter) paint.Drawn { return p.Nuclide(d.Head(), d.TheNuclide(), "") }},
		{"phases", func() { d.Show(application.Phases) }, func(p *paint.Painter) paint.Drawn { return p.Substances(d.Head(), d.Substances()) }},
		{"substance", func() { d.OpenSubstance(0) }, func(p *paint.Painter) paint.Drawn { return p.Substance(d.Head(), d.TheSubstance(), "") }},
		{"path", func() { d.Path(false) }, func(p *paint.Painter) paint.Drawn { return p.Path(d.Head(), d.ThePath(), "") }},
		{"isotherm", func() { d.Path(true) }, func(p *paint.Painter) paint.Drawn { return p.Path(d.Head(), d.ThePath(), "") }},
		{"materials", func() { d.Show(application.Materials) }, func(p *paint.Painter) paint.Drawn { return p.Shelves(d.Head(), d.Shelves()) }},
		{"material", func() { d.OpenMaterial(0) }, func(p *paint.Painter) paint.Drawn { return p.Material(d.Head(), d.TheMaterial(), "") }},
		{"solids", func() { d.BesideMaterial(1, 1) }, func(p *paint.Painter) paint.Drawn { return p.Solids(d.Head(), d.MaterialsCompared()) }},
		{"find", func() {}, func(p *paint.Painter) paint.Drawn { return p.Find(d.Find("14"), 0) }},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{})
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// NFR-START-001: what is read before the first page.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		if _, err := packed.Load(); err != nil {
			b.Fatal(err)
		}
	}
}
