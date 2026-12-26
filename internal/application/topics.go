package application

import "remarkablepro-common/application/atlas"

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	switch s {
	case Elements:
		return elementsTopic{d}
	case Nuclides:
		return nuclidesTopic{d}
	case Phases:
		return phasesTopic{d}
	case Materials:
		return materialsTopic{d}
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

// on is a desk of the same data showing p. It has nothing of the shared desk,
// which shows the page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}
