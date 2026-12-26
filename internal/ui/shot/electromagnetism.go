package shot

import (
	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// electromagnetism draws the first and the last page of the resistivities and the
// first of the magnets.
func electromagnetism(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Electromagnetism)
	last := len(d.TheScale().Rows)
	add("conductors", p.Conductors(d.Head(), d.TheScale(), d.Apart(), 0))
	add("insulators", p.Conductors(d.Head(), d.TheScale(), d.Apart(), last))
	d.ShowMagnetism(true)
	add("magnets", p.Magnets(d.Head(), d.TheScale(), 0))
}
