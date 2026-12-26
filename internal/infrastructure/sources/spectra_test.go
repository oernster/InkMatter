package sources

import (
	"errors"
	"os"
	"strings"
	"testing"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/spectra"
	"inkmatter/testkit"
)

// spectraKept is the file of lines that packmatter reads.
const spectraKept = "../../../cmd/packmatter/spectra.txt"

func spectraRead(t *testing.T) SpectraRead {
	t.Helper()
	raw, err := os.ReadFile(spectraKept)
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadSpectra(strings.ReplaceAll(string(raw), "\r\n", "\n"), testkit.Sources().Table.All)
	if err != nil {
		t.Fatal(err)
	}
	return read
}

// FR-142: what is packed is just what the file holds; no line it names as not
// confirmed is there.
func TestNoLineNotConfirmedIsPacked(t *testing.T) {
	t.Parallel()
	read, packed := spectraRead(t), testkit.Sources().Spectra
	held := 0
	for _, s := range read.Held {
		of := packed.Of(s.Z)
		held += len(s.Lines)
		if of.By != s.By || len(of.Lines) != len(s.Lines) {
			t.Fatalf("element %d has %d lines by %d, not %d by %d", s.Z, len(of.Lines), of.By, len(s.Lines), s.By)
		}
		for i, l := range s.Lines {
			if got := of.Lines[i]; got.At != l.At || got.Brightness != l.Brightness {
				t.Errorf("element %d: %+v is packed for %+v", s.Z, got, l)
			}
		}
	}
	out := 0
	for _, s := range read.Out {
		packed := map[float64]bool{}
		for _, l := range testkit.Sources().Spectra.Of(s.Z).Lines {
			packed[l.At.Float()] = true
		}
		for _, l := range s.Lines {
			out++
			if packed[l.At.Float()] {
				t.Errorf("element %d: %v is packed and was not confirmed", s.Z, l.At)
			}
		}
	}
	const metals, helium, others, unconfirmed = 38090, 136, 435, 874
	if held != metals+helium+others || out < unconfirmed || len(read.Held)+1 != len(packed.Elements()) {
		t.Errorf("%d lines of %d elements are held and %d left out", held, len(read.Held), out)
	}
}

var spectraOf = []elements.Element{{Z: 1, Symbol: "H"}, {Z: 8, Symbol: "O"}, {Z: 11, Symbol: "Na"}, {Z: 20, Symbol: "Ca"}}

// A file that is not as it should be is refused.
func TestLinesThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	const good = "# a note\n\n[arc]\nCa 3933.66:42000 3968.47:22000\nCa 4226.73:-\n[helium]\nNa 5889.95:1\n[out]\nCa 3999.9\n"
	read, err := ReadSpectra(good, spectraOf)
	if err != nil || len(read.Held) != 2 || len(read.Out) != 1 {
		t.Fatalf("read as %+v: %v", read, err)
	}
	k, dash := read.Held[1].Lines[0], read.Held[1].Lines[2]
	if k.At.String() != "393.366" || k.Brightness != 42000 || dash.Brightness != 0 || read.Held[0].By != spectra.ByMartin {
		t.Errorf("the lines are %+v", read.Held)
	}
	for what, change := range map[string][2]string{
		"a line held and left out":   {"3999.9", "3933.66"},
		"a line out of order":        {"3968.47:", "3900.00:"},
		"a line twice":               {"3968.47:", "3933.66:"},
		"a brightness of nothing":    {":22000", ":0"},
		"a brightness too fine":      {":22000", ":22400"},
		"a brightness too great":     {":22000", ":220000"},
		"a brightness in letters":    {":22000", ":22O00"},
		"no brightness and no dash":  {":22000", ""},
		"a brightness of a line out": {"3999.9", "3999.9:5"},
		"a wavelength in letters":    {"3968.47", "39G8.47"},
		"an element not known":       {"Na", "Nb"},
		"an element in two parts":    {"Na 5889", "Ca 5889"},
		"rows of no part":            {"[arc]\n", ""},
	} {
		bad := strings.Replace(good, change[0], change[1], 1)
		if bad == good {
			t.Fatalf("%s: nothing was changed", what)
		}
		if _, err := ReadSpectra(bad, spectraOf); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s is taken: %v", what, err)
		}
	}
	if _, err := ReadSpectra("# nothing\n", spectraOf); !errors.Is(err, ErrSpectra) {
		t.Errorf("a file of none is taken: %v", err)
	}
}

// The letters of the Sun's lines are read; those of the air's oxygen are passed over.
func TestTheSunsLetters(t *testing.T) {
	t.Parallel()
	const table = "{|\n| y || [[Oxygen|O]]{{sub|2}} || 898.765\n|-\n| D{{sub|2}} || [[Sodium|Na]] || 588.995\n|-\n| K || Ca{{sup|+}} || 393.366\n|}\n"
	names, err := SunNames(table, spectraOf)
	if err != nil || len(names) != 2 || names[0].Letter != "D₂" || names[0].Z != 11 || names[1].Letter != "K" || names[1].At.String() != "393.366" {
		t.Errorf("read as %+v: %v", names, err)
	}
	for what, bad := range map[string]string{"an element not known": strings.Replace(table, "|Na]]", "|Nb]]", 1), "no rows": "{|\n|}\n"} {
		if _, err := SunNames(bad, spectraOf); !errors.Is(err, ErrSpectra) {
			t.Errorf("%s is taken: %v", what, err)
		}
	}
}
