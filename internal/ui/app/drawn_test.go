package app

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing.
type drawn struct {
	*paint.Painter
	atlaskit.Saying
	// boom makes the whole chart's page panic.
	boom bool
}

func (p drawn) Front(of application.FrontPage) atlas.Drawn {
	return p.Said(p.Painter.Front(of), "front")
}

func (p drawn) Table(h worded.Head, of application.TablePage) atlas.Drawn {
	return p.Said(p.Painter.Table(h, of), "table by %d with %s: %s", of.Property, of.Name, of.Asks)
}

func (p drawn) Element(h worded.Head, of application.ElementPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Element(h, of, says), "element %s: %s", of.Name, says)
}

func (p drawn) Compared(h worded.Head, of application.ComparePage) atlas.Drawn {
	return p.Said(p.Painter.Compared(h, of), "compared %s and %s", of.Names[0], of.Names[1])
}

func (p drawn) Towers(h worded.Head, of application.TowersPage) atlas.Drawn {
	return p.Said(p.Painter.Towers(h, of), "towers")
}

func (p drawn) OneTower(h worded.Head, of application.OneTowerPage) atlas.Drawn {
	return p.Said(p.Painter.OneTower(h, of), "tower of %s", of.Name)
}

func (p drawn) Chart(h worded.Head, of application.ChartPage) atlas.Drawn {
	if p.boom {
		panic("paint bug")
	}
	return p.Said(p.Painter.Chart(h, of), "chart")
}

func (p drawn) Region(h worded.Head, of application.RegionPage) atlas.Drawn {
	return p.Said(p.Painter.Region(h, of), "region from %d %d round %s", of.LeastZ, of.LeastN, of.Name)
}

func (p drawn) Nuclide(h worded.Head, of application.NuclidePage, says string) atlas.Drawn {
	passed := ""
	if of.Curve != nil {
		passed = of.Curve.Says
	}
	return p.Said(p.Painter.Nuclide(h, of, says), "nuclide %s, %s: %s", of.Name, passed, says)
}

func (p drawn) Nucleus(h worded.Head, of application.NucleusPage) atlas.Drawn {
	return p.Said(p.Painter.Nucleus(h, of), "nucleus %s", of.Name)
}

func (p drawn) Chain(h worded.Head, of application.ChainPage) atlas.Drawn {
	return p.Said(p.Painter.Chain(h, of), "chain: %s", of.Title)
}

func (p drawn) Substances(h worded.Head, of application.SubstancesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Substances(h, of, page), "substances from %s", of.Of[0].Name)
}

func (p drawn) Diagrams(h worded.Head, of []application.SubstanceTile, byName bool, page int) atlas.Drawn {
	return p.Said(p.Painter.Diagrams(h, of, byName, page), "diagrams from %s, page %d", of[0].Name, page)
}

func (p drawn) Substance(h worded.Head, of application.SubstancePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Substance(h, of, says), "substance %s at %s, %s, %s: %s", of.Name, of.Boxes[0].Value, of.Boxes[1].Value, of.Boxes[2].Value, says)
}

func (p drawn) Setting(h worded.Head, of application.SettingPage) atlas.Drawn {
	then := ""
	for _, c := range of.Then {
		if c.On {
			then = c.Label
		}
	}
	return p.Said(p.Painter.Setting(h, of), "setting %s, %s %s, then %s", of.Title, of.Typed, of.Unit, then)
}

func (p drawn) Path(h worded.Head, of application.PathPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Path(h, of, says), "path of %s, warm %v, %s: %s", of.Name, of.Warm, of.Up.Words, says)
}

func (p drawn) Families(h worded.Head, of application.FamiliesPage) atlas.Drawn {
	return p.Said(p.Painter.Families(h, of), "families: %s", of.Asks)
}

func (p drawn) Family(h worded.Head, of application.FamilyPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Family(h, of, page), "family %s: %s", of.Name, of.Asks)
}

func (p drawn) Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Ranked(h, of, page), "ranking: %s", of.Title)
}

func (p drawn) Material(h worded.Head, of application.MaterialPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Material(h, of, says), "material %s: %s", of.Name, says)
}

func (p drawn) Solids(h worded.Head, of application.MaterialsPage) atlas.Drawn {
	return p.Said(p.Painter.Solids(h, of), "solids %s and %s", of.Solids[0].Name, of.Solids[1].Name)
}

func (p drawn) Properties(labels []string, on int) atlas.Drawn {
	return p.Said(p.Painter.Properties(labels, on), "properties at %s", labels[on])
}
