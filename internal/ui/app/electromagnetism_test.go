package app

import (
	"fmt"
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Conductors(h application.Head, of application.ScaledPage, apart string, page int) paint.Drawn {
	return p.said(p.Painter.Conductors(h, of, apart, page), "electromagnetism: conductors, page %d, at row %d", page, of.Last)
}

func (p drawn) Magnets(h application.Head, of application.ScaledPage, page int) paint.Drawn {
	return p.said(p.Painter.Magnets(h, of, page), "electromagnetism: magnets, page %d, at row %d", page, of.Last)
}

// FR-170 to FR-172: from the tile to both lists, a row's own page and the ranking by
// band gap.
func TestElectromagnetism(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Electromagnetism)
	r.does(paint.TurnScale, 1)
	r.sees("conductors, page 1")
	r.does(paint.ShowMagnetism, 1)
	r.sees("magnets, page 0")
	r.does(paint.ShowMagnetism, 0)
	r.sees("conductors, page 0")
	r.does(paint.OpenRow, 0)
	r.sees("material Silver")
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
	r.does(paint.Open, r.tile(application.Electromagnetism))
	r.sees("conductors")
	r.does(paint.BandGaps, 0)
	r.sees("ranking: All materials by band gap")
}

// FR-014: a row that is held nowhere else is found, its page opens at it and the list
// turns on from there.
func TestARowIsFound(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Electromagnetism)
	r.does(paint.Go, layout.NavFind)
	r.sees(`find ""`)
	r.types(letters, "hard")
	at, _ := r.places.page.First(paint.Look)
	r.does(paint.Look, at)
	r.sees("electromagnetism: conductors, page -1")
	to, _ := r.places.page.First(paint.TurnScale)
	r.does(paint.TurnScale, to)
	r.sees(fmt.Sprintf("conductors, page %d, at row -1", to))
	r.does(paint.ShowMagnetism, 1)
	r.sees("magnets, page 0, at row -1")
}
