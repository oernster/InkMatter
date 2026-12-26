package shot

import (
	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// extremes draws extreme phases: each substance's drawing with the list of ice's phases.
func extremes(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Extremes)
	for _, s := range d.Extremes.Of {
		d.OpenExtreme(s.Key)
		add("extremes-"+s.Key, p.Extremes(d.Head(), d.TheExtreme(), ""))
	}
	d.Show(application.Extremes)
	d.ExtremeShown(true)
	add("extremes-phases", p.Figures(d.Head(), d.TheExtremePhases(), 0, ""))
}
