package packed

import (
	"errors"
	"testing"

	"inkmatter/internal/domain/molecules"
)

// FR-191: a file that joins an atom to one that is not there is refused.
func TestDamagedMolecules(t *testing.T) {
	t.Parallel()
	of := func(a, b int) molecules.Atlas {
		return molecules.Atlas{All: []molecules.Molecule{{Name: "Hydrogen", Atoms: []molecules.Atom{{Element: "H"}, {Element: "H"}}, Joins: []molecules.Join{{A: a, B: b, Order: 1}}}, {Name: "Helium"}}}
	}
	for what, one := range map[string]struct {
		of  molecules.Atlas
		bad bool
	}{"whole": {of(0, 1), false}, "one too many": {of(0, 2), true}, "one before the first": {of(-1, 1), true}} {
		raw, err := EncodeMolecules(one.of)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readMolecules(raw); errors.Is(err, ErrData) != one.bad {
			t.Errorf("%s: %v", what, err)
		}
	}
}
