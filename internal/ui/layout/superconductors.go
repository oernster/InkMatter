package layout

import "image"

// SuperconductorFamilies is how many families there are to pick from.
const SuperconductorFamilies = 4

// Superconductors is where the parts of that subject's pages sit: the list with the
// key of its colours, in whose place the families to pick from go, then the pages of
// the years and of one superconductor.
type Superconductors struct {
	List  Scaled
	Key   Column
	Picks []image.Rectangle
	Hint  bool // the key says what a dashed bar is

	YearsTitle Column
	YearsKey   Column
	Years      image.Rectangle
	YearsNote  Column

	Name       Column // the formula ends where it does
	FieldTitle image.Point
	Field      image.Rectangle
	FieldNote  Column
	Words      Column // where no curve is drawn
	WordLines  int
	Groups     []Column
	GroupsFoot int
}

func (g *Geometry) superconductors() {
	const list = 16
	if g.Wide() {
		const left, side, sideWide = Margin, 1130, 990
		g.Superconductors = Superconductors{
			List: Scaled{Title: Column{X: left, Room: 1070, TitleY: listTitleY}, Rows: list, Top: 250, Bottom: 1262, Name: Column{X: left, Room: 530},
				FormulaX: left + 550, From: left + 1010, To: 1600, End: 2120},
			Key: Column{X: 1210, Room: 910, TitleY: listTitleY}, Picks: row(1100, 138, 1020, 66, SuperconductorFamilies),
			YearsTitle: Column{X: left, Room: 700, TitleY: listTitleY}, YearsKey: Column{X: 1210, Room: 910, TitleY: listTitleY},
			Years: rect(170, 264, 1930, 882), YearsNote: Column{X: left, Room: 2080, TitleY: 1244},
			Name: Column{X: side, Room: sideWide, TitleY: 206}, FieldTitle: image.Pt(left, 236), Field: rect(150, 290, 910, 820), FieldNote: Column{X: left, Room: 1040, TitleY: 1204},
			Words: Column{X: left, Room: 1010, TitleY: 310}, WordLines: 16, Groups: []Column{{X: side, Room: sideWide, TitleY: 236}}, GroupsFoot: 1266,
		}
		return
	}
	const left, half, second = Side, 720, 840
	g.Superconductors = Superconductors{
		List: Scaled{Title: Column{X: left, Room: sideRoom, TitleY: listTitleY}, Rows: list, Top: 250, Bottom: 1740, Name: Column{X: left, Room: 740},
			From: left + 760, To: 1330, End: 1560, Under: true},
		Key: Column{X: left, Room: sideRoom, TitleY: 1786}, Picks: row(left, 1754, sideRoom, 74, SuperconductorFamilies), Hint: true,
		YearsTitle: Column{X: left, Room: sideRoom, TitleY: listTitleY}, YearsKey: Column{X: left, Room: sideRoom, TitleY: 262},
		Years: rect(170, 330, 1380, 1290), YearsNote: Column{X: left, Room: sideRoom, TitleY: 1740},
		Name: Column{X: left, Room: sideRoom, TitleY: 206}, FieldTitle: image.Pt(left, 300), Field: rect(160, 350, 1390, 640), FieldNote: Column{X: left, Room: sideRoom, TitleY: 1090},
		Words: Column{X: left, Room: sideRoom, TitleY: 360}, WordLines: 13, Groups: []Column{{X: left, Room: half, TitleY: 1160}, {X: second, Room: half, TitleY: 1160}}, GroupsFoot: 1820,
	}
}
