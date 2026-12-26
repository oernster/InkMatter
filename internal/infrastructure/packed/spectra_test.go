package packed

import (
	"errors"
	"reflect"
	"testing"

	"inkmatter/internal/domain/spectra"
	"remarkablepro-common/domain/passage"
)

// FR-140 to FR-142: spectra are read back whole; a part of the file never is, nor
// one whose lines are out of order.
func TestPackingSpectra(t *testing.T) {
	t.Parallel()
	lines := []spectra.Line{{At: decimal(393366, 3), Brightness: 42000}, {At: decimal(5889950, 4)}}
	all := []spectra.Spectrum{{Z: 20, By: spectra.ByArc, Lines: lines}}
	names := []spectra.Name{{Letter: "K", Z: 20, At: decimal(393366, 3)}}
	words := passage.Passage{Article: "Light", Revision: 7, Sentences: []string{"It shines."}}
	raw, err := EncodeSpectra(all, names, words)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readSpectra(raw)
	if want := spectra.New(all, names, words); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read back as %+v: %v", got, err)
	}
	for cut := range raw {
		if _, err := readSpectra(raw[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(raw))
		}
	}
	for what, bad := range map[string][]spectra.Spectrum{
		"none":         nil,
		"out of order": {{Z: 20, By: spectra.ByArc, Lines: []spectra.Line{lines[1], lines[0]}}},
		"far off":      {{Z: 20, By: spectra.ByArc, Lines: []spectra.Line{{At: decimal(9999, 0)}}}},
	} {
		raw, err := EncodeSpectra(bad, nil, words)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readSpectra(raw); err == nil {
			t.Errorf("lines %s are taken", what)
		}
	}
	for _, places := range []int{-1, spectraPlaces + 1} {
		all[0].Lines[0].At.Places = places
		if _, err := EncodeSpectra(all, nil, words); !errors.Is(err, ErrData) {
			t.Errorf("%d places are written: %v", places, err)
		}
	}
}
