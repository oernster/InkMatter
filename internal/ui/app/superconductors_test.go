package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

func (p drawn) Superconductors(h worded.Head, of application.ScaledPage, family, page int) atlas.Drawn {
	return p.Said(p.Painter.Superconductors(h, of, family, page), "superconductors of family %d, page %d", family, page)
}

func (p drawn) SuperconductorYears(h worded.Head, of application.YearsPage) atlas.Drawn {
	return p.Said(p.Painter.SuperconductorYears(h, of), "years of superconductors")
}

func (p drawn) Superconductor(h worded.Head, of application.SuperconductorPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Superconductor(h, of, says), "superconductor %s: %s", of.Name, says)
}

// FR-120 to FR-124: from the tile to the list, a family, the years, one of them, its
// reports, the next one and back.
func TestTheSuperconductors(t *testing.T) {
	t.Parallel()
	of := testkit.Sources().Superconductors.All
	r := opened(t, application.Superconductors)
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Does(paint.ListSuperconductors, 0)
	r.Sees("superconductors of family 0, page 0")
	r.Does(paint.ListSuperconductors, 1)
	r.Sees("superconductors of family 1")
	r.Does(paint.SuperconductorsByYear, 0)
	r.Sees("years of superconductors")
	tin := 0
	for i, o := range of {
		if o.Name == "Niobium-tin" {
			tin = i
		}
	}
	r.Does(paint.OpenSuperconductor, tin)
	r.Sees("superconductor Niobium-tin")
	r.Does(paint.EveryReport, 0)
	r.Sees("sheet Niobium-tin")
	r.Does(paint.OpenSuperconductor, tin)
	r.Sees("superconductor Niobium-tin")
	r.Does(atlas.Move, 1)
	r.Sees("superconductor ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("superconductors of family")
}
