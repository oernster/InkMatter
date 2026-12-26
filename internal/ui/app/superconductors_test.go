package app

import (
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

func (p drawn) Superconductors(h application.Head, of application.ScaledPage, family, page int) paint.Drawn {
	return p.said(p.Painter.Superconductors(h, of, family, page), "superconductors of family %d, page %d", family, page)
}

func (p drawn) SuperconductorYears(h application.Head, of application.YearsPage) paint.Drawn {
	return p.said(p.Painter.SuperconductorYears(h, of), "years of superconductors")
}

func (p drawn) Superconductor(h application.Head, of application.SuperconductorPage, says string) paint.Drawn {
	return p.said(p.Painter.Superconductor(h, of, says), "superconductor %s: %s", of.Name, says)
}

// FR-120 to FR-124: from the tile to the list, a family, the years, one of them, its
// reports, the next one and back.
func TestTheSuperconductors(t *testing.T) {
	t.Parallel()
	of := testkit.Sources().Superconductors.All
	r := opened(t, application.Superconductors)
	r.does(paint.Turn, 1)
	r.sees("page 1")
	r.does(paint.ListSuperconductors, 0)
	r.sees("superconductors of family 0, page 0")
	r.does(paint.ListSuperconductors, 1)
	r.sees("superconductors of family 1")
	r.does(paint.SuperconductorsByYear, 0)
	r.sees("years of superconductors")
	tin := 0
	for i, o := range of {
		if o.Name == "Niobium-tin" {
			tin = i
		}
	}
	r.does(paint.OpenSuperconductor, tin)
	r.sees("superconductor Niobium-tin")
	r.does(paint.EveryReport, 0)
	r.sees("sheet Niobium-tin")
	r.does(paint.OpenSuperconductor, tin)
	r.sees("superconductor Niobium-tin")
	r.does(paint.Move, 1)
	r.sees("superconductor ")
	r.does(paint.Go, layout.NavFirst)
	r.sees("superconductors of family")
}
