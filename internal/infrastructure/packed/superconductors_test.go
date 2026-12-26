package packed

import "testing"

// FR-120: at least 60 are built in, each with a temperature; two claims are withdrawn.
func TestHowManySuperconductorsAreBuiltIn(t *testing.T) {
	t.Parallel()
	const atLeast, withdrawn = 60, 2
	all := loaded(t).Superconductors.All
	keys, gone := map[string]bool{}, 0
	for _, o := range all {
		if keys[o.Key] || o.Key == "" {
			t.Errorf("two are of the key %q", o.Key)
		}
		keys[o.Key] = true
		if o.High.Digits <= 0 {
			t.Errorf("%s has no temperature", o.Name)
		}
		if o.Retracted != 0 {
			gone++
		}
	}
	if len(all) < atLeast || gone != withdrawn {
		t.Errorf("%d are built in, %d withdrawn", len(all), gone)
	}
}
