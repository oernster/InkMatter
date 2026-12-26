package application

import "inkmatter/internal/domain/elements"

// topic is a subject as the rest of the desk uses it: what stands round the page
// of it that is showing and where the reader goes from there.
type topic interface {
	title() string
	kind() string
	credit() string
	article() string
	// usable mends the subject's place in p.
	usable(p *Page)
	// open goes to the page the subject opens on; first to the one that leads to
	// the page showing.
	open()
	first()
	move(n int)
	// name is what a bookmark of the page showing is called.
	name() string
	// about is the thing the page is about; false for a page about no one thing.
	about() (key, name, sort string, ok bool)
	// entries are the things a search finds, each with its page.
	entries() []Findable
	// figures are the subject's part of About these figures.
	figures() (heading string, words []string)
}

// Findable is a thing a search finds by its name and by others.
type Findable struct {
	Name, Under string
	Also        []string
	Page        Page
}

// topic is that of a subject; nil for one the desk answers for itself.
func (d *Desk) topic(s Subject) topic {
	switch s {
	case Superconductors:
		return superconductorsTopic{d}
	case Spectra:
		return spectraTopic{d}
	case Crystals:
		return crystalsTopic{d}
	case Electromagnetism:
		return electromagnetismTopic{d}
	case Extremes:
		return extremesTopic{d}
	case Molecules:
		return moleculesTopic{d}
	}
	return nil
}

// further are the subjects with a topic.
var further = []Subject{Superconductors, Spectra, Crystals, Electromagnetism, Extremes, Molecules}

// firstEntry is what the things of the topics are counted from in a row of a
// search, past every nuclide.
const firstEntry = firstNuclide + 100*elements.Count

// entered are the things of every topic.
func (d *Desk) entered() (all []Findable) {
	for _, s := range further {
		all = append(all, d.topic(s).entries()...)
	}
	return all
}

// on is a desk of the same data showing p.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.page = p
	return &at
}
