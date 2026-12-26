// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left, the bookmarks and the words and
// figures of each page, ready to be drawn.
package application

import (
	"slices"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/passage"
)

// Logger takes what went wrong.
type Logger interface {
	Printf(format string, args ...any)
}

// State is what the atlas remembers when it is closed.
type State struct{ Bookmarks []Page }

// Store keeps the state.
type Store interface {
	// Read is the state kept; the zero one when there is none.
	Read() (State, error)
	Write(State) error
}

// Sources are what the pages show: the elements, the nuclides with the day their
// table was taken and the words.
type Sources struct {
	Table *elements.Table
	Chart *nuclides.Chart
	Dated string
	Book  passage.Book
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	store Store
	log   Logger
	page  Page
	marks []Page
	// towers and squares never change, so they are made once; names are what a
	// search reads.
	towers  []Tower
	squares []Square
	names   []string
	named   []int // whose each name is
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, store Store, log Logger) *Desk {
	st, err := store.Read()
	if err != nil {
		log.Printf("the bookmarks: %v", err)
	}
	d := &Desk{Sources: from, store: store, log: log, towers: towersOf(from), squares: squaresOf(from)}
	d.names, d.named = namesOf(from.Table)
	d.page = d.usable(Page{})
	for _, m := range st.Bookmarks {
		if m.Subject > Front && m.Subject < subjects {
			d.marks = append(d.marks, d.usable(m).alone())
		}
	}
	return d
}

func (d *Desk) save() error {
	err := d.store.Write(State{Bookmarks: d.marks})
	if err != nil {
		d.log.Printf("keeping the bookmarks: %v", err)
	}
	return err
}

// Page is what is showing.
func (d *Desk) Page() Page { return d.page }

// Show goes to the page a subject opens on (FR-009).
func (d *Desk) Show(s Subject) {
	d.page.Subject = s
	d.First()
}

// First goes to the page its subject opens on: the table or the towers.
func (d *Desk) First() {
	switch d.page.Subject {
	case Elements:
		d.page.Elements.View = TheTable
	case Nuclides:
		d.page.Nuclides.View = Towers
	}
}

// Inner reports whether another page of the subject leads to the one showing.
func (d *Desk) Inner() bool {
	return d.page.Subject == Elements && d.page.Elements.View != TheTable ||
		d.page.Subject == Nuclides && d.page.Nuclides.View != Towers
}

// Move answers the arrows that go to the element or nuclide before and after: n
// is -1 or 1. It stays where there is none.
func (d *Desk) Move(n int) {
	if d.page.Subject == Elements {
		if z := d.page.Elements.Element + n; d.Table.Has(z) {
			d.page.Elements.Element = z
		}
		return
	}
	at := &d.page.Nuclides
	if at.View == OneTower {
		if z := at.Z + n; d.Table.Has(z) {
			d.OpenTower(z)
		}
		return
	}
	of := d.Chart.Of(at.Z)
	if i := d.among(of) + n; i >= 0 && i < len(of) {
		d.choose(of[i])
	}
}

// Article is the title of the article about what is showing; empty when there is
// none.
func (d *Desk) Article() string {
	switch {
	case d.page.Subject == Elements:
		return d.Book.Elements[d.chosen().Symbol].Article
	case d.page.Subject != Nuclides:
		return ""
	}
	n := d.nuclide()
	if p, ok := d.Book.Nuclides[d.name(n.Z, n.N)]; ok {
		return p.Article
	}
	if n.Z == 0 {
		return neutronName
	}
	return "Isotopes of " + d.Table.Of(n.Z).Lower()
}

// Keep bookmarks the page showing (FR-006) and says what came of it (FR-007).
func (d *Desk) Keep() string {
	before, mark := d.marks, d.page.alone()
	d.marks = append([]Page{mark}, slices.DeleteFunc(slices.Clone(d.marks), func(m Page) bool { return m == mark })...)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return NoteKept
}

// Drop removes the bookmark in place i and says so when it cannot.
func (d *Desk) Drop(i int) string {
	before := d.marks
	d.marks = slices.Delete(slices.Clone(d.marks), i, i+1)
	if d.save() != nil {
		d.marks = before
		return NoteNotKept
	}
	return ""
}
