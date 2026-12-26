package app

import (
	"image"
	"strings"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing.
type drawn struct {
	*paint.Painter
	places *places
	// boom makes the whole chart's page panic.
	boom bool
}

func (p drawn) frame(format string, args ...any) *image.RGBA {
	return commonkit.Frame(p.Geometry().Width, p.Geometry().Height, format, args...)
}

func (p drawn) said(d paint.Drawn, format string, args ...any) paint.Drawn {
	p.places.page.Set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

func namesOf(rows []application.Listed) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return strings.Join(out, ", ")
}

func (p drawn) Message(title, detail string) paint.Drawn {
	return p.said(p.Painter.Message(title, detail), "message %s: %s", title, detail)
}

func (p drawn) Front(of application.FrontPage) paint.Drawn {
	return p.said(p.Painter.Front(of), "front")
}

func (p drawn) Table(h application.Head, of application.TablePage) paint.Drawn {
	return p.said(p.Painter.Table(h, of), "table by %d with %s: %s", of.Property, of.Name, of.Asks)
}

func (p drawn) Element(h application.Head, of application.ElementPage, says string) paint.Drawn {
	return p.said(p.Painter.Element(h, of, says), "element %s: %s", of.Name, says)
}

func (p drawn) Compared(h application.Head, of application.ComparePage) paint.Drawn {
	return p.said(p.Painter.Compared(h, of), "compared %s and %s", of.Names[0], of.Names[1])
}

func (p drawn) Towers(h application.Head, of application.TowersPage) paint.Drawn {
	return p.said(p.Painter.Towers(h, of), "towers")
}

func (p drawn) OneTower(h application.Head, of application.OneTowerPage) paint.Drawn {
	return p.said(p.Painter.OneTower(h, of), "tower of %s", of.Name)
}

func (p drawn) Chart(h application.Head, of application.ChartPage) paint.Drawn {
	if p.boom {
		panic("paint bug")
	}
	return p.said(p.Painter.Chart(h, of), "chart")
}

func (p drawn) Region(h application.Head, of application.RegionPage) paint.Drawn {
	return p.said(p.Painter.Region(h, of), "region from %d %d round %s", of.LeastZ, of.LeastN, of.Name)
}

func (p drawn) Nuclide(h application.Head, of application.NuclidePage, says string) paint.Drawn {
	passed := ""
	if of.Curve != nil {
		passed = of.Curve.Says
	}
	return p.said(p.Painter.Nuclide(h, of, says), "nuclide %s, %s: %s", of.Name, passed, says)
}

func (p drawn) Nucleus(h application.Head, of application.NucleusPage) paint.Drawn {
	return p.said(p.Painter.Nucleus(h, of), "nucleus %s", of.Name)
}

func (p drawn) Chain(h application.Head, of application.ChainPage) paint.Drawn {
	return p.said(p.Painter.Chain(h, of), "chain: %s", of.Title)
}

func (p drawn) Sheet(h application.Head, of application.SheetPage, page int, says string) paint.Drawn {
	return p.said(p.Painter.Sheet(h, of, page, says), "sheet %s: %s", of.Name, says)
}

func (p drawn) Substances(h application.Head, of application.SubstancesPage, page int) paint.Drawn {
	return p.said(p.Painter.Substances(h, of, page), "substances from %s", of.Of[0].Name)
}

func (p drawn) Diagrams(h application.Head, of []application.SubstanceTile, byName bool, page int) paint.Drawn {
	return p.said(p.Painter.Diagrams(h, of, byName, page), "diagrams from %s, page %d", of[0].Name, page)
}

func (p drawn) Substance(h application.Head, of application.SubstancePage, says string) paint.Drawn {
	return p.said(p.Painter.Substance(h, of, says), "substance %s at %s, %s, %s: %s", of.Name, of.Boxes[0].Value, of.Boxes[1].Value, of.Boxes[2].Value, says)
}

func (p drawn) Setting(h application.Head, of application.SettingPage) paint.Drawn {
	then := ""
	for _, c := range of.Then {
		if c.On {
			then = c.Label
		}
	}
	return p.said(p.Painter.Setting(h, of), "setting %s, %s %s, then %s", of.Title, of.Typed, of.Unit, then)
}

func (p drawn) Path(h application.Head, of application.PathPage, says string) paint.Drawn {
	return p.said(p.Painter.Path(h, of, says), "path of %s, warm %v, %s: %s", of.Name, of.Warm, of.Up.Words, says)
}

func (p drawn) Families(h application.Head, of application.FamiliesPage) paint.Drawn {
	return p.said(p.Painter.Families(h, of), "families: %s", of.Asks)
}

func (p drawn) Family(h application.Head, of application.FamilyPage, page int) paint.Drawn {
	return p.said(p.Painter.Family(h, of, page), "family %s: %s", of.Name, of.Asks)
}

func (p drawn) Ranked(h application.Head, of application.RankedPage, page int) paint.Drawn {
	return p.said(p.Painter.Ranked(h, of, page), "ranking: %s", of.Title)
}

func (p drawn) Material(h application.Head, of application.MaterialPage, says string) paint.Drawn {
	return p.said(p.Painter.Material(h, of, says), "material %s: %s", of.Name, says)
}

func (p drawn) Solids(h application.Head, of application.MaterialsPage) paint.Drawn {
	return p.said(p.Painter.Solids(h, of), "solids %s and %s", of.Solids[0].Name, of.Solids[1].Name)
}

func (p drawn) Notes(of []application.Written, page int) paint.Drawn {
	var names []string
	for _, n := range of {
		names = append(names, n.Name)
	}
	return p.said(p.Painter.Notes(of, page), "notes %s, page %d", strings.Join(names, ", "), page)
}

// Pad draws notebooks as they are, their frames saying what was drawn.
func (p drawn) Pad() writing.Drawer { return pad{p.Painter.Pad(), p} }

type pad struct {
	writing.Drawer
	on drawn
}

func (p pad) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	d := p.Drawer.Page(n, l)
	p.on.places.pad.Set(d.Spots)
	d.Frame = p.on.frame("notebook %s, %d strokes: %s", n.Title, len(n.Page().Layer().Strokes), n.Note())
	return d
}

func (p pad) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	d := p.Drawer.Part(image.NewRGBA(frame.Rect), n, l, part)
	p.on.places.pad.Set(d.Spots)
	return d
}

func (p drawn) Properties(labels []string, on int) paint.Drawn {
	return p.said(p.Painter.Properties(labels, on), "properties at %s", labels[on])
}

func (p drawn) Bookmarks(rows []application.Listed, keeps, written bool, note string, page int) paint.Drawn {
	return p.said(p.Painter.Bookmarks(rows, keeps, written, note, page), "bookmarks %d, page %d, keeps %v, notes %v: %s", len(rows), page, keeps, written, note)
}

func (p drawn) Find(of application.Search, page int) paint.Drawn {
	return p.said(p.Painter.Find(of, page), "find %q, page %d: %s%s", of.Typed, page, namesOf(of.Rows), of.None)
}

func (p drawn) Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn {
	return p.said(p.Painter.Article(r, l, page), "article %s %d/%d", r.Topic.Title, page, l.Pages())
}

func (p drawn) Menu() *image.RGBA                       { return p.frame("menu") }
func (p drawn) About(screens.About) *image.RGBA         { return p.frame("about") }
func (p drawn) Licence(v story.View, _ int) *image.RGBA { return p.frame("licence %s", v.Title) }
