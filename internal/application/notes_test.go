package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "inkmatter/internal/application"
)

// writes puts one stroke in the notebook of what is showing.
func (d desk) writes(t *testing.T) {
	t.Helper()
	n := d.Write()
	if n == nil {
		t.Fatal("there is no notebook here")
	}
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	work := n.Saving()
	if work == nil {
		t.Fatal("nothing is to be kept")
	}
	n.Saved(work())
	d.Wrote()
}

func written(d desk) string {
	return labels(d.Notes(), func(w atlas.Written) string { return w.Name + ", " + w.Sort + ", " + w.Pages })
}

// FR-100, FR-102: each thing has its notebook; the list has the latest first and
// is so after a restart.
func TestNotes(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "none yet", d.HasNotes(), false)
	if d.Write() != nil {
		t.Error("the front page has a notebook")
	}
	for _, s := range []Subject{Front, Elements, Nuclides, Phases, Materials} {
		d.Show(s)
		same(t, "no control where nothing can be written", d.NotesLabel(), "")
	}
	d.Wrote()
	same(t, "nothing kept for it", len(d.kept.State.Written), 0)
	d.OpenElement(26)
	same(t, "the control", d.NotesLabel(), "Notes")
	d.Write()
	d.Wrote()
	same(t, "a notebook left empty", written(d), "")
	d.writes(t)
	same(t, "with a page", d.NotesLabel(), "Notes 1")
	d.Show(Nuclides)
	d.Near(6, 8)
	d.OpenNuclide()
	d.writes(t)
	d.OpenSubstance(water)
	d.Path(true)
	d.writes(t)
	d.OpenMaterial(called(t, "Diamond"))
	d.writes(t)
	d.First()
	same(t, "no control over all the materials", d.NotesLabel(), "")
	same(t, "some", d.HasNotes(), true)
	const all = "Diamond, Material, 1 page; Water, Substance, 1 page; Carbon-14, Nuclide, 1 page; Iron, Element, 1 page"
	same(t, "all", written(d), all)
	same(t, "its writing", len(d.Notes()[0].Strokes), 1)

	again := desk{Desk: Open(d.Sources, d.kept, d.books, d.log), kept: d.kept, books: d.books, log: d.log}
	same(t, "after a restart", written(again), all)
	again.OpenNotes(1)
	same(t, "the page it is about", again.TheSubstance().Name, "Water")
	again.writes(t)
	has(t, written(again), "Water, Substance, 1 page; Diamond")

	d.kept.State.Written = []string{"material-diamond"}
	again.Desk = Open(d.Sources, d.kept, d.books, d.log)
	same(t, "an order partly lost", written(again), "Diamond, Material, 1 page; Iron, Element, 1 page; Carbon-14, Nuclide, 1 page; Water, Substance, 1 page")
}

// A notebook of something not here stays unlisted; one that cannot be read is
// logged.
func TestNotesThatCannotBeShown(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(26)
	d.writes(t)
	b, _ := d.books.Read("element-26")
	for _, key := range []string{"element-999", "nuclide-1-99", "substance-Phlogiston", "material-spice", "planet-3", "element-26x"} {
		if err := d.books.Write(key, b); err != nil {
			t.Fatal(err)
		}
	}
	same(t, "those of something", written(d), "Iron, Element, 1 page")
	d.books.Set(errFull, nil, nil)
	d.OpenElement(27)
	same(t, "one that cannot be read", d.NotesLabel(), "Notes")
	same(t, "the log", d.log.Says("reading a notebook"), true)
}

func TestSeveralPagesOfNotes(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(1)
	d.writes(t)
	b, _ := d.books.Read("element-1")
	b.Pages = append(b.Pages, b.Pages[0])
	if err := d.books.Write("element-1", b); err != nil {
		t.Fatal(err)
	}
	d.Wrote()
	same(t, "both", written(d), "Hydrogen, Element, 2 pages")
}

// The pen is found as it was left.
func TestThePenIsKept(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(1)
	d.Keep()
	was := *d.kept.State.Tools
	n := d.Write()
	n.Take(n.Tools().WithThickness(ink.Thick))
	if now := *d.kept.State.Tools; now == was {
		t.Errorf("the pen kept is still %+v", now)
	}
	d.Desk = Open(d.Sources, d.kept, d.books, d.log)
	d.OpenElement(1)
	same(t, "the pen after a restart", d.Write().Tools(), *d.kept.State.Tools)
}
