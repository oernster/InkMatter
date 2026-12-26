package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of electromagnetism asks for.
const (
	ShowMagnetism atlas.Act = ElectromagnetismActs + iota // 0 for the resistivities, 1 for the magnets
	BandGaps                                              // the ranking of the materials by band gap
	OpenRow                                               // the row of the list showing
	TurnScale                                             // the page of it to turn to
)

const bandGapsLabel = "Band gaps"

// Conductors draws a page of the materials by how much they resist (FR-170); apart
// says how far its ends are from each other.
func (p *Painter) Conductors(h worded.Head, of application.ScaledPage, apart string, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Electromagnetism
	buttons := s.scaled(of, at.Conductors, theme.Conducts[:], page, OpenRow, TurnScale)
	s.keyed(of.Keys, theme.Conducts[:], at.Key)
	if at.Note.Room > 0 {
		s.Note(apart, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, 2, atlas.AppNamePx)
	}
	s.Press(buttons[0], ShowMagnetism, 1, "Magnetism")
	s.Press(buttons[1], BandGaps, 0, bandGapsLabel)
	return s.Finish(h)
}

// kinds are the orders drawn beside the magnets, with what comes of each.
var kinds = [electromagnetism.Unknown]struct{ name, says string }{
	electromagnetism.Ferro: {"Ferromagnet", "all one way: a magnet"}, electromagnetism.Ferri: {"Ferrimagnet", "uneven: still a magnet"},
	electromagnetism.Antiferro: {"Antiferromagnet", "they cancel: no magnet"},
}

// Magnets draws a page of the materials by how warm their magnetic order lasts, with
// what each kind of order is (FR-171, FR-173).
func (p *Painter) Magnets(h worded.Head, of application.ScaledPage, page int) atlas.Drawn {
	const (
		edge, side, down, words = 4, 30, 14, 118
		nameUp, saysUp, inside  = 62, 20, 8
	)
	s, at := p.head(h), p.g.Electromagnetism
	buttons := s.scaled(of, at.Magnets, theme.Ordered[:], page, OpenRow, TurnScale)
	for i, k := range kinds {
		r := at.Kinds[i]
		s.Panel(r, 0, edge, theme.White, theme.Black)
		s.spins(image.Rect(r.Min.X+side, r.Min.Y+down, r.Max.X-side, r.Max.Y-words), electromagnetism.Order(i), 6, 3)
		mid, room := r.Min.X+r.Dx()/2, r.Dx()-inside-inside
		s.Label(k.name, image.Pt(mid, r.Max.Y-nameUp), room, atlas.KeyPx, canvas.SansBold, canvas.Middle)
		s.Label(k.says, image.Pt(mid, r.Max.Y-saysUp), room, atlas.AppNamePx, sans, canvas.Middle)
	}
	s.Press(buttons[0], ShowMagnetism, 0, "Conducting")
	s.Press(buttons[1], BandGaps, 0, bandGapsLabel)
	return s.Finish(h)
}

// spins draws the small magnets of an order as arrows, so many across and down.
func (s *sheet) spins(r image.Rectangle, of electromagnetism.Order, across, down int) {
	const (
		long, short        = .72, .4 // of a cell
		headWide, headLong = .3, .45
		shaft, edge        = .32, 3 // the shaft's half in heads
	)
	w, h := float64(r.Dx())/float64(across), float64(r.Dy())/float64(down)
	for i := range across * down {
		column, line := i%across, i/across
		way, tall := -1.0, h*long // up the page
		if of != electromagnetism.Ferro && (column+line)%2 == 1 {
			way = 1
			if of == electromagnetism.Ferri {
				tall = h * short
			}
		}
		x, y := float64(r.Min.X)+w*(float64(column)+.5), float64(r.Min.Y)+h*(float64(line)+.5)
		tail, tip := y-way*tall/2, y+way*tall/2
		head := min(w*headWide, tall*headLong)
		neck, thin := tip-way*head, head*shaft
		arrow := stroke{{x - thin, tail}, {x + thin, tail}, {x + thin, neck}, {x + head, neck}, {x, tip}, {x - head, neck}, {x - thin, neck}, {x - thin, tail}}
		s.Polygon(arrow, theme.Ordered[of])
		screens.Strokes(s.Canvas, theme.Black, edge, arrow)
	}
}

// electromagnetismTile draws a magnet's order beside one that cancels.
func (s *sheet) electromagnetismTile(r image.Rectangle, _ application.ElectromagnetismTile) {
	const across, down, apart = 3, 2, 16
	mid := r.Min.X + r.Dx()/2
	s.spins(image.Rect(r.Min.X, r.Min.Y, mid-apart, r.Max.Y), electromagnetism.Ferro, across, down)
	s.spins(image.Rect(mid+apart, r.Min.Y, r.Max.X, r.Max.Y), electromagnetism.Antiferro, across, down)
}
