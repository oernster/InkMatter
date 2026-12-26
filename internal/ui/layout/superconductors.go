package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// SuperconductorFamilies is how many families there are to pick from.
const SuperconductorFamilies = 4

// Superconductors is where the parts of that subject's pages sit: the list with the
// key of its colours, in whose place the families to pick from go, then the pages of
// the years and of one superconductor.
type Superconductors struct {
	List  Scaled
	Key   atlas.Column
	Picks []image.Rectangle
	Hint  bool // the key says what a dashed bar is

	YearsTitle atlas.Column
	YearsKey   atlas.Column
	Years      image.Rectangle
	YearsNote  atlas.Column

	Name       atlas.Column // the formula ends where it does
	FieldTitle image.Point
	Field      image.Rectangle
	FieldNote  atlas.Column
	Words      atlas.Column // where no curve is drawn
	WordLines  int
	Groups     []atlas.Column
	GroupsFoot int
}

func (g *Geometry) superconductors() {
	const list = 16
	if g.Wide() {
		const left, side, sideWide = atlas.Margin, 1130, 990
		g.Superconductors = Superconductors{
			List: Scaled{Title: atlas.Column{X: left, Room: 1070, TitleY: listTitleY}, Rows: list, Top: 250, Bottom: 1262, Name: atlas.Column{X: left, Room: 530},
				FormulaX: left + 550, From: left + 1010, To: 1600, End: 2120},
			Key: atlas.Column{X: 1210, Room: 910, TitleY: listTitleY}, Picks: atlas.Row(1100, 138, 1020, 66, SuperconductorFamilies),
			YearsTitle: atlas.Column{X: left, Room: 700, TitleY: listTitleY}, YearsKey: atlas.Column{X: 1210, Room: 910, TitleY: listTitleY},
			Years: rect(170, 264, 1930, 882), YearsNote: atlas.Column{X: left, Room: 2080, TitleY: 1244},
			Name: atlas.Column{X: side, Room: sideWide, TitleY: 206}, FieldTitle: image.Pt(left, 236), Field: rect(150, 290, 910, 820), FieldNote: atlas.Column{X: left, Room: 1040, TitleY: 1204},
			Words: atlas.Column{X: left, Room: 1010, TitleY: 310}, WordLines: 16, Groups: []atlas.Column{{X: side, Room: sideWide, TitleY: 236}}, GroupsFoot: 1266,
		}
		return
	}
	const left, half, second = atlas.Side, 720, 840
	g.Superconductors = Superconductors{
		List: Scaled{Title: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: listTitleY}, Rows: list, Top: 250, Bottom: 1740, Name: atlas.Column{X: left, Room: 740},
			From: left + 760, To: 1330, End: 1560, Under: true},
		Key: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1786}, Picks: atlas.Row(left, 1754, atlas.SideRoom, 74, SuperconductorFamilies), Hint: true,
		YearsTitle: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: listTitleY}, YearsKey: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 262},
		Years: rect(170, 330, 1380, 1290), YearsNote: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1740},
		Name: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 206}, FieldTitle: image.Pt(left, 300), Field: rect(160, 350, 1390, 640), FieldNote: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1090},
		Words: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 360}, WordLines: 13, Groups: []atlas.Column{{X: left, Room: half, TitleY: 1160}, {X: second, Room: half, TitleY: 1160}}, GroupsFoot: 1820,
	}
}
