package application_test

import (
	"testing"

	"inkmatter/testkit"
)

// FR-041: a square has room for three digits, so a unit is chosen that keeps
// the figure short.
func TestASquareSaysAHalfLifeShortly(t *testing.T) {
	t.Parallel()
	d := opened()
	said := map[string]string{}
	for _, n := range testkit.Sources().Chart.All {
		d.Near(n.Z, n.N)
		for _, q := range d.Region().Squares {
			said[q.Name] = q.Life
		}
	}
	for name, want := range map[string]string{
		"C-12": "stable", "C-14": "5,700 y", "Be-8": "81.9 as", "Be-13": "< 1 as", "Be-10": "1.51 My", "Al-26": "717 ky",
	} {
		if got := said[name]; got != want {
			t.Errorf("the square of %s says %q, want %q", name, got, want)
		}
	}
}
