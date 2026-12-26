package packed

import (
	"fmt"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/packing"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/spectra"
	"remarkablepro-common/domain/passage"
)

// SpectraFile holds spectra.
const SpectraFile = "spectra.bin"

// spectraMagic is its first line, which names the format.
const spectraMagic = "InkMatter spectra 1\n"

const (
	// spectraPlaces are the most places behind the point a wavelength has; they are
	// written as whole numbers of the last of them, each from the one before.
	spectraPlaces = 6
	mostWave      = 2000000000 // of those, more than any line held
	mostGlow      = 1000000    // more than any brightness
	mostSentences = 20
	tenEach       = 10
)

func spectraScale(places int) (whole int64) {
	whole = 1
	for range spectraPlaces - places {
		whole *= tenEach
	}
	return whole
}

// EncodeSpectra packs the lines, the letters some have in the Sun and the words
// about them.
func EncodeSpectra(all []spectra.Spectrum, names []spectra.Name, words passage.Passage) ([]byte, error) {
	var w packing.Writer
	w.Count(len(all))
	for _, s := range all {
		w.Count(s.Z)
		w.Count(int(s.By))
		w.Count(len(s.Lines))
		last := int64(0)
		for _, l := range s.Lines {
			if l.At.Places < 0 || l.At.Places > spectraPlaces {
				return nil, fmt.Errorf("%w: a line at %v", ErrData, l.At)
			}
			at := l.At.Digits * spectraScale(l.At.Places)
			w.Signed(int(at - last))
			w.Count(l.At.Places)
			w.Count(l.Brightness)
			last = at
		}
	}
	w.Count(len(names))
	for _, n := range names {
		w.Text(n.Letter)
		w.Count(n.Z)
		number(&w, n.At)
	}
	w.Text(words.Article)
	w.Signed(int(words.Revision))
	w.Count(len(words.Sentences))
	for _, s := range words.Sentences {
		w.Text(s)
	}
	return w.Packed(spectraMagic)
}

func readSpectra(raw []byte) (spectra.Atlas, error) {
	r, err := packing.Open(raw, spectraMagic)
	if err != nil {
		return spectra.Atlas{}, err
	}
	var all []spectra.Spectrum
	for range r.Count(elements.Count) {
		s := spectra.Spectrum{Z: r.Count(elements.Count), By: spectra.Source(r.Count(int(spectra.Sources) - 1))}
		last := int64(0)
		for range r.Count(r.Left()) {
			at := last + int64(r.Signed())
			places := r.Count(spectraPlaces)
			if at <= last || at > mostWave {
				r.Fail(fmt.Errorf("%w: a line out of order", ErrData))
				at = last
			}
			s.Lines = append(s.Lines, spectra.Line{At: figures.Decimal{Digits: at / spectraScale(places), Places: places}, Brightness: r.Count(mostGlow)})
			last = at
		}
		all = append(all, s)
	}
	if len(all) == 0 {
		r.Fail(fmt.Errorf("%w: no spectra", ErrData))
	}
	var names []spectra.Name
	for range r.Count(r.Left()) {
		names = append(names, spectra.Name{Letter: r.Text(), Z: r.Count(elements.Count), At: readNumber(r)})
	}
	words := passage.Passage{Article: r.Text(), Revision: int64(r.Signed())}
	for range r.Count(mostSentences) {
		words.Sentences = append(words.Sentences, r.Text())
	}
	if err := r.Done(); err != nil {
		return spectra.Atlas{}, err
	}
	return spectra.New(all, names, words), nil
}
