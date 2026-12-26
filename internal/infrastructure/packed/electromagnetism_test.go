package packed

import (
	"slices"
	"testing"

	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/materials"
)

// FR-170 and FR-171: every row that names a material or an element names one held.
func TestTheRowsOfElectromagnetismAreHeld(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	var all []electromagnetism.Named
	for _, c := range d.Electromagnetism.Conductors {
		all = append(all, c.Named)
	}
	for _, m := range d.Electromagnetism.Magnets {
		all = append(all, m.Named)
	}
	if len(all) == 0 {
		t.Fatal("there are none")
	}
	for _, of := range all {
		if of.Material != "" && !slices.ContainsFunc(d.Materials, func(m materials.Material) bool { return m.Key == of.Material }) {
			t.Errorf("%s is of the material %q", of.Name, of.Material)
		}
		if of.Element == "" {
			continue
		}
		found := false
		for _, e := range d.Elements.All {
			found = found || e.Symbol == of.Element
		}
		if !found {
			t.Errorf("%s is of the element %q", of.Name, of.Element)
		}
	}
}
