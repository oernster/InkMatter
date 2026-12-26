package layout

import "image"

// Electromagnetism is where the parts of that subject's pages sit: the list of
// resistivities with the key of its colours and a note, where there is room for one,
// then that of magnets with a box for each kind of order.
type Electromagnetism struct {
	Conductors Scaled
	Key        Column
	Note       Column // Room is 0 where there is none

	Magnets Scaled
	Kinds   []image.Rectangle
}

func (g *Geometry) electromagnetism() {
	const conductors, magnets, kinds = 17, 15, 3
	if g.Wide() {
		const left = Margin
		title := Column{X: left, Room: 1100, TitleY: listTitleY}
		g.Electromagnetism = Electromagnetism{
			Conductors: Scaled{Title: title, Rows: conductors, Top: 260, Bottom: 1262, Name: Column{X: left, Room: 470}, FormulaX: left + 480, From: left + 780, To: 1750, End: 2120},
			Key:        Column{X: 1180, Room: 940, TitleY: listTitleY},
			Magnets:    Scaled{Title: title, Rows: magnets, Top: 270, Bottom: 1262, Name: Column{X: left, Room: 425}, From: left + 680, To: 1390, End: 1540},
			Kinds:      grid(rect(1580, 226, 540, 1036), 1, kinds, 14),
		}
		return
	}
	const left = Side
	title := Column{X: left, Room: sideRoom, TitleY: listTitleY}
	g.Electromagnetism = Electromagnetism{
		Conductors: Scaled{Title: Column{X: left, Room: 780, TitleY: listTitleY}, Rows: conductors, Top: 260, Bottom: 1700, Name: Column{X: left, Room: 510}, From: left + 530, To: 1190, End: 1560, Under: true},
		Key:        Column{X: 860, Room: 700, TitleY: listTitleY}, Note: Column{X: left, Room: sideRoom, TitleY: 1752},
		Magnets: Scaled{Title: title, Rows: magnets, Top: 640, Bottom: 1822, Name: Column{X: left, Room: 425}, From: left + 680, To: 1410, End: 1560},
		Kinds:   grid(rect(left, 222, sideRoom, 330), kinds, 1, 18),
	}
}
