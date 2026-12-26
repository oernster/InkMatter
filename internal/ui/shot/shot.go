// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"image"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// nowhere keeps no state.
type nowhere struct{}

func (nowhere) Read() (application.State, error) { return application.State{}, nil }
func (nowhere) Write(application.State) error    { return nil }

// What the pictures show.
const (
	carbon  = 6
	iron    = 26
	copper  = 29
	tin     = 50
	mercury = 80

	uranium, inUranium238   = 92, 146
	nihonium, inNihonium278 = 113, 165 // nothing has more steps

	heavy  = 8 // the neutrons of carbon-14
	passed = 2.0 / application.HalfLives

	sought = "carb"
)

// Draw draws the screens over from.
func Draw(from application.Sources, about screens.About, log logging.Logger) ([]Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p, d := paint.New(g, fonts, about), application.Open(from, nowhere{}, &notebooks{}, log)
		add := func(name string, of paint.Drawn) {
			out = append(out, Shot{"inkmatter-" + name + "-" + string(g.Layout) + ".png", of.Frame})
		}
		add("front", p.Front(d.TheFront()))

		d.Show(application.Elements)
		d.Choose(iron)
		table := func(name string) { add(name, p.Table(d.Head(), d.TheTable())) }
		table("table")
		d.Keep()
		d.Colour(elements.Melting)
		table("table-melting")
		add("show", p.Properties(d.Choices()))
		d.OpenElement(carbon)
		add("element", p.Element(d.Head(), d.TheElement(), ""))
		d.Keep()
		d.OpenElement(iron)
		d.Everything()
		add("element-figures", p.Sheet(d.Head(), d.TheElementSheet(), 0, ""))
		d.OpenElement(tin)
		add("element-tin", p.Element(d.Head(), d.TheElement(), ""))
		d.Beside(0, copper)
		d.Beside(1, iron)
		add("compare", p.Compared(d.Head(), d.Compared()))
		add("compare-asks", p.Table(d.Head(), d.Asking(d.CompareWith(1))))
		d.Keep()

		d.Show(application.Nuclides)
		add("towers", p.Towers(d.Head(), d.TheTowers()))
		d.OpenTower(carbon)
		add("tower", p.OneTower(d.Head(), d.TheTower()))
		d.OpenTower(iron)
		add("tower-iron", p.OneTower(d.Head(), d.TheTower()))
		d.OpenTower(mercury)
		add("tower-mercury", p.OneTower(d.Head(), d.TheTower()))
		d.Whole()
		add("chart", p.Chart(d.Head(), d.TheChart()))
		d.Near(carbon, heavy)
		d.Ring(carbon, heavy)
		add("region", p.Region(d.Head(), d.Region()))
		d.OpenNuclide()
		d.Along(passed)
		add("nuclide", p.Nuclide(d.Head(), d.TheNuclide(), ""))
		d.Keep()
		d.Ring(uranium, inUranium238)
		d.Everything()
		add("nuclide-figures", p.Nucleus(d.Head(), d.TheNucleus()))
		d.Becomes()
		add("nuclide-chain", p.Chain(d.Head(), d.TheChain()))
		d.Ring(nihonium, inNihonium278)
		add("nuclide-chain-long", p.Chain(d.Head(), d.TheChain()))

		matter(add, p, d)
		for _, draw := range []func(adds, *paint.Painter, *application.Desk){superconductors, spectra, crystals, electromagnetism, extremes, molecules} {
			draw(add, p, d)
		}
		written(add, p, d)

		add("find", p.Find(d.Find(sought), 0))
		rows, keeps := d.Bookmarks()
		add("bookmarks", p.Bookmarks(rows, keeps, d.HasNotes(), "", 0))
	}
	return out, nil
}
