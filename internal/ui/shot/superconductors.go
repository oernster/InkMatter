package shot

import (
	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// superconductors draws the list whole and by family, the years, niobium-tin with
// its reports and lanthanum decahydride, whose field is not known.
func superconductors(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Superconductors)
	list := func(name string) {
		of, family := d.TheSuperconductors()
		add(name, p.Superconductors(d.Head(), of, family, 0))
	}
	list("superconductors")
	d.ListSuperconductors(0)
	list("cuprates")
	d.SuperconductorsByYear()
	add("superconductor-years", p.SuperconductorYears(d.Head(), d.TheYears()))
	for i, o := range d.Superconductors.All {
		switch o.Key {
		case "niobium-tin":
			d.OpenSuperconductor(i)
			add("niobium-tin", p.Superconductor(d.Head(), d.TheSuperconductor(), ""))
			d.EveryReport()
			add("niobium-tin-reports", p.Figures(d.Head(), d.TheReports(), 0, ""))
		case "lanthanum-decahydride":
			d.OpenSuperconductor(i)
			add("lanthanum-decahydride", p.Superconductor(d.Head(), d.TheSuperconductor(), ""))
		}
	}
}
