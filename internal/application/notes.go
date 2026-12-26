package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
)

// Notebooks keeps the notebook of each thing by its key. Read answers one with
// no pages when none is kept; Write may be called beside the rest.
type Notebooks interface {
	Read(key string) (ink.Book, error)
	Write(key string, b ink.Book) error
	Names() []string
}

// NotesTitle heads the list of everything written; AllNotes is the button that
// opens it.
const (
	NotesTitle  = "Notes"
	AllNotes    = "Everything you wrote"
	LatestFirst = "Latest first"
)

// Keys of what may be written about: an element's by its number, a nuclide's by
// its protons and neutrons, the others by their own keys.
const (
	elementKey   = "element-%d"
	nuclideKey   = "nuclide-%d-%d"
	substanceKey = "substance-"
	materialKey  = "material-"
)

// thing is something that may be written about: its key, what it is called, the
// sort it is of and its page.
type thing struct {
	key, name, sort string
	page            Page
}

// about is what the page showing is about; false for one about nothing alone.
func (d *Desk) about() (t thing, ok bool) {
	at := d.page.alone()
	switch at.Subject {
	case Elements:
		t = thing{fmt.Sprintf(elementKey, at.Elements.Element), d.chosen().Name, "Element", at}
		ok = at.Elements.View == OneElement || at.Elements.View == AllOfElement
	case Nuclides:
		n := at.Nuclides
		t = thing{fmt.Sprintf(nuclideKey, n.Z, n.N), d.name(n.Z, n.N), "Nuclide", at}
		ok = n.View == OneNuclide || n.View == AllOfNuclide || n.View == ItsChain
	case Phases:
		t = thing{substanceKey + d.substance().Key, d.substance().Name, "Substance", at}
		ok = at.Phases.View != AllSubstances && at.Phases.View != AllDiagrams
	case Materials:
		t = thing{materialKey + d.material().Key, d.material().Name, "Material", at}
		ok = at.Materials.View == OneMaterial || at.Materials.View == AllOfMaterial
	default:
		if of := d.topic(at.Subject); of != nil {
			t.page = at
			t.key, t.name, t.sort, ok = of.about()
		}
	}
	return t, ok
}

// keyed is what a key is of, a substance as it was last set; false for a key that
// is of nothing here, such as one of a later version.
func (d *Desk) keyed(key string) (t thing, ok bool) {
	at := Desk{Sources: d.Sources, page: d.page}
	var z, n int
	if _, err := fmt.Sscanf(key, elementKey, &z); err == nil && d.Table.Has(z) {
		at.OpenElement(z)
	} else if _, err := fmt.Sscanf(key, nuclideKey, &z, &n); err == nil && at.has(z, n) {
		at.OpenNuclide()
	} else if own, is := strings.CutPrefix(key, substanceKey); is {
		for i := range d.Fluids {
			if d.Fluids[i].Key == own {
				at.OpenSubstance(i)
			}
		}
	} else if own, is := strings.CutPrefix(key, materialKey); is {
		for i := range d.Materials {
			if d.Materials[i].Key == own {
				at.OpenMaterial(i)
			}
		}
	}
	if t, ok = at.about(); ok && t.key == key {
		return t, true
	}
	for _, e := range d.things {
		if t, ok = d.on(e.Page).about(); ok && t.key == key {
			return t, true
		}
	}
	return thing{}, false
}

// has goes to a nuclide if there is one of so many protons and neutrons.
func (d *Desk) has(z, n int) bool {
	i, ok := d.Chart.At(z, n)
	if ok {
		d.page.Subject = Nuclides
		d.choose(d.Chart.All[i])
	}
	return ok
}

// book reads the notebook of a key once, until it is written in again.
func (d *Desk) book(key string) ink.Book {
	b, known := d.books[key]
	if !known {
		var err error
		if b, err = d.notebooks.Read(key); err != nil {
			d.log.Printf("reading a notebook: %v", err)
		}
		d.books[key] = b
	}
	return b
}

// NotesLabel is the control that opens the notebook of what is showing, with how
// many pages are written in it; empty where there is nothing to write in, so that
// no control is there to tap.
func (d *Desk) NotesLabel() string {
	t, ok := d.about()
	if !ok {
		return ""
	}
	if n := d.book(t.key).Written(); n > 0 {
		return fmt.Sprintf("%s %d", NotesTitle, n)
	}
	return NotesTitle
}

// HasNotes reports whether anything is written.
func (d *Desk) HasNotes() bool { return len(d.notes()) > 0 }

// Write opens the notebook of what is showing (FR-100); nil for a page about
// nothing alone, which has no control for it. Wrote is called when it is left.
func (d *Desk) Write() *notebook.Notebook {
	t, ok := d.about()
	if !ok {
		return nil
	}
	return d.kit.Open(t.name, notebook.Place{
		Read:  func() (ink.Book, error) { return d.notebooks.Read(t.key) },
		Write: func(b ink.Book) error { return d.notebooks.Write(t.key, b) },
	})
}

// Wrote puts what is showing at the head of the list of notes, when it has any.
func (d *Desk) Wrote() {
	t, ok := d.about()
	if !ok {
		return
	}
	delete(d.books, t.key)
	d.wrote = slices.DeleteFunc(d.wrote, func(key string) bool { return key == t.key })
	if d.book(t.key).Written() > 0 {
		d.wrote = append([]string{t.key}, d.wrote...)
	}
	d.save()
}

// Written is a line of the list of notes: Strokes are those of its first page
// with any.
type Written struct {
	Name, Sort, Pages string
	Strokes           []ink.Stroke
}

// notes are the things written about, the latest first; those whose place in the
// order was lost follow by name.
func (d *Desk) notes() (out []thing) {
	at := func(key string) int {
		if i := slices.Index(d.wrote, key); i >= 0 {
			return i
		}
		return len(d.wrote)
	}
	keys := d.notebooks.Names()
	slices.SortFunc(keys, func(a, b string) int { return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a, b)) })
	for _, key := range keys {
		if t, ok := d.keyed(key); ok && d.book(key).Written() > 0 {
			out = append(out, t)
		}
	}
	return out
}

// Notes are everything written, the latest first (FR-100).
func (d *Desk) Notes() (out []Written) {
	for _, t := range d.notes() {
		b := d.book(t.key)
		w := Written{Name: t.name, Sort: t.sort, Pages: "1 page"}
		if n := b.Written(); n > 1 {
			w.Pages = fmt.Sprintf("%d pages", n)
		}
		for _, p := range b.Pages {
			if len(w.Strokes) == 0 {
				p.Seen(func(s ink.Stroke) { w.Strokes = append(w.Strokes, s) })
			}
		}
		out = append(out, w)
	}
	return out
}

// OpenNotes goes to the page that the line i of the list is about.
func (d *Desk) OpenNotes(i int) { d.page = d.page.with(d.notes()[i].page) }
