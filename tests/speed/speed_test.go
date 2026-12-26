// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/qtfb"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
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
	iron    = 26
	// uranium-238, whose decay goes on longest of what nature holds
	uranium  = 92
	heaviest = 146
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), &commonkit.Kept[worded.State[application.Page]]{}, &commonkit.Notebooks[string]{}, log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"table", func() { d.Show(application.Elements) }, func(p *paint.Painter) atlas.Drawn { return p.Table(d.Head(), d.TheTable()) }},
		{"element", func() { d.OpenElement(carbon) }, func(p *paint.Painter) atlas.Drawn { return p.Element(d.Head(), d.TheElement(), "") }},
		{"compare", func() { d.Beside(1, heavy) }, func(p *paint.Painter) atlas.Drawn { return p.Compared(d.Head(), d.Compared()) }},
		{"towers", func() { d.Show(application.Nuclides) }, func(p *paint.Painter) atlas.Drawn { return p.Towers(d.Head(), d.TheTowers()) }},
		{"tower", func() { d.OpenTower(mercury) }, func(p *paint.Painter) atlas.Drawn { return p.OneTower(d.Head(), d.TheTower()) }},
		{"chart", func() { d.Whole() }, func(p *paint.Painter) atlas.Drawn { return p.Chart(d.Head(), d.TheChart()) }},
		{"region", func() { d.Near(carbon, heavy) }, func(p *paint.Painter) atlas.Drawn { return p.Region(d.Head(), d.Region()) }},
		{"nuclide", func() { d.OpenNuclide() }, func(p *paint.Painter) atlas.Drawn { return p.Nuclide(d.Head(), d.TheNuclide(), "") }},
		{"phases", func() { d.Show(application.Phases) }, func(p *paint.Painter) atlas.Drawn { return p.Substances(d.Head(), d.TheSubstances(), 0) }},
		{"diagrams", func() { d.List(true) }, func(p *paint.Painter) atlas.Drawn { return p.Diagrams(d.Head(), d.Diagrams(), false, 0) }},
		{"substance-figures", func() { d.OpenSubstance(0); d.Everything() }, func(p *paint.Painter) atlas.Drawn { return p.Figures(d.Head(), d.TheSubstanceSheet(), 0, "") }},
		{"substance", func() { d.OpenSubstance(0) }, func(p *paint.Painter) atlas.Drawn { return p.Substance(d.Head(), d.TheSubstance(), "") }},
		{"path", func() { d.Path(false) }, func(p *paint.Painter) atlas.Drawn { return p.Path(d.Head(), d.ThePath(), "") }},
		{"isotherm", func() { d.Path(true) }, func(p *paint.Painter) atlas.Drawn { return p.Path(d.Head(), d.ThePath(), "") }},
		{"materials", func() { d.Show(application.Materials) }, func(p *paint.Painter) atlas.Drawn { return p.Families(d.Head(), d.TheFamilies()) }},
		{"material", func() { d.OpenMaterial(0) }, func(p *paint.Painter) atlas.Drawn { return p.Material(d.Head(), d.TheMaterial(), "") }},
		{"element-figures", func() { d.OpenElement(iron); d.Everything() }, func(p *paint.Painter) atlas.Drawn { return p.Figures(d.Head(), d.TheElementSheet(), 0, "") }},
		{"nuclide-figures", func() { d.Near(uranium, heaviest); d.OpenNuclide(); d.Everything() }, func(p *paint.Painter) atlas.Drawn { return p.Nucleus(d.Head(), d.TheNucleus()) }},
		{"nuclide-chain", func() { d.Becomes() }, func(p *paint.Painter) atlas.Drawn { return p.Chain(d.Head(), d.TheChain()) }},
		{"family", func() { d.OpenFamily(0) }, func(p *paint.Painter) atlas.Drawn { return p.Family(d.Head(), d.TheFamily(), 0) }},
		{"ranked", func() { d.Rank(true) }, func(p *paint.Painter) atlas.Drawn { return p.Ranked(d.Head(), d.TheRanking(), 0) }},
		{"material-figures", func() { d.OpenMaterial(0); d.Everything() }, func(p *paint.Painter) atlas.Drawn { return p.Figures(d.Head(), d.TheMaterialSheet(), 0, "") }},
		{"solids", func() { d.BesideMaterial(1, 1) }, func(p *paint.Painter) atlas.Drawn { return p.Solids(d.Head(), d.MaterialsCompared()) }},
		{"find", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Find(d.Find("14"), 0) }},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range append(pages, further(d)...) {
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
