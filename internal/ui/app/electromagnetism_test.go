package app

import (
	"fmt"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Conductors(h worded.Head, of application.ScaledPage, apart string, page int) atlas.Drawn {
	return p.Said(p.Painter.Conductors(h, of, apart, page), "electromagnetism: conductors, page %d, at row %d", page, of.Last)
}

func (p drawn) Magnets(h worded.Head, of application.ScaledPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Magnets(h, of, page), "electromagnetism: magnets, page %d, at row %d", page, of.Last)
}

// FR-170 to FR-172: from the tile to both lists, a row's own page and the ranking by
// band gap.
func TestElectromagnetism(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Electromagnetism)
	r.Does(paint.TurnScale, 1)
	r.Sees("conductors, page 1")
	r.Does(paint.ShowMagnetism, 1)
	r.Sees("magnets, page 0")
	r.Does(paint.ShowMagnetism, 0)
	r.Sees("conductors, page 0")
	r.Does(paint.OpenRow, 0)
	r.Sees("material Silver")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, r.tile(application.Electromagnetism))
	r.Sees("conductors")
	r.Does(paint.BandGaps, 0)
	r.Sees("ranking: All materials by band gap")
}

// FR-014: a row that is held nowhere else is found, its page opens at it and the list
// turns on from there.
func TestARowIsFound(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Electromagnetism)
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees(`find ""`)
	r.Types(letters, "hard")
	at, _ := r.Places.Page.First(atlas.Look)
	r.Does(atlas.Look, at)
	r.Sees("electromagnetism: conductors, page -1")
	to, _ := r.Places.Page.First(paint.TurnScale)
	r.Does(paint.TurnScale, to)
	r.Sees(fmt.Sprintf("conductors, page %d, at row -1", to))
	r.Does(paint.ShowMagnetism, 1)
	r.Sees("magnets, page 0, at row -1")
}
