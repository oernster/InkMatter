package sources

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"inkmatter/internal/domain/fluids"
)

// extremesText is a page as it is quoted, with a note within the words.
const extremesText = "| ice I, ice II and slush\n| 213 MPa<ref name=\"a\">{{cite|1}}</ref>\n| −35&nbsp;°C\nIt is made at 1,470&nbsp;°C."

// extremesKept is a small substance as it is kept by hand.
const extremesKept = `{
 "Sources": {"page": {"Page": "Slush", "Revision": 7}, "paper": {"Cite": "A paper"}},
 "Of": [{"Key": "slush", "Name": "Slush", "Unit": "GPa",
  "Edges": [
   {"Key": "melt", "By": "paper", "Fluid": "Water", "Melt": 1},
   {"Key": "boil", "By": "paper", "In": "atm", "Table": [[100, 1], [200, 2]]},
   {"Key": "guess", "Sketch": [[100, 1], [200, 2]]}],
  "Phases": [{"Key": "slush", "Name": "Slush", "Facts": [{"Label": "Made at", "Value": "1,743 K", "By": "page", "Quote": "made at 1,470&nbsp;°C"}]}],
  "Meets": [{"Phases": ["slush"], "Found": [
   {"T": "−35 °C", "P": "213 MPa", "By": "page", "Quote": "slush\n| 213 MPa\n| −35&nbsp;°C"},
   {"T": "238 ± 2 K", "P": "0.2 GPa", "By": "paper"}]}],
  "Groups": [{"Title": "All", "Rows": [
   {"Meet": 0}, {"Edges": ["boil"], "T": "150"},
   {"Label": "Made at", "Value": "1,470 °C", "By": "page", "Quote": "made at 1,470&nbsp;°C"}]}]}]}`

var extremesFluids = []fluids.Substance{{Key: "Water", Melts: []fluids.Melt{
	{Gap: true}, {From: 250, To: 260, Over: 250, Base: 1e8, Terms: []fluids.Term{{N: 1e8, T: 2}}},
}}}

func extremesRead(t *testing.T, kept, text string) (string, error) {
	t.Helper()
	var in ExtremesIn
	if err := json.Unmarshal([]byte(kept), &in); err != nil {
		t.Fatal(err)
	}
	if pages := ExtremesPages(in); len(pages) != 1 || pages["Slush"] != 7 {
		t.Errorf("the pages read are %v", pages)
	}
	out, err := Extremes(in, map[string]string{"Slush": text}, extremesFluids)
	if err != nil {
		return "", err
	}
	s := out.Of[0]
	if p, ok := s.Edge("melt").At(250); !ok || p < 0.19999 || p > 0.20001 {
		t.Errorf("water's line gives %v GPa", p)
	}
	if p, _ := s.Edge("boil").At(200); p != 2*0.000101325 {
		t.Errorf("a table in atmospheres gives %v GPa", p)
	}
	return s.Meets[0].Found[1].T.String(), nil
}

func TestExtremesAreReadFromTheirSources(t *testing.T) {
	t.Parallel()
	if got, err := extremesRead(t, extremesKept, extremesText); err != nil || got != "238 ± 2 K" {
		t.Errorf("read as %q: %v", got, err)
	}
}

// FR-181: a figure its page does not say is refused; so is an edge with no source.
func TestABadExtremeIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ from, to, says string }{
		"other words on the page": {`"Quote": "slush\n| 213 MPa`, `"Quote": "slush\n| 214 MPa`, "does not say"},
		"no quote":                {`, "Quote": "slush\n| 213 MPa\n| −35&nbsp;°C"`, ``, "does not say"},
		"a figure not quoted":     {`"P": "213 MPa"`, `"P": "231 MPa"`, "does not say 231"},
		"a quote of a paper":      {`"P": "0.2 GPa", "By": "paper"`, `"P": "0.2 GPa", "By": "paper", "Quote": "0.2"`, "quoted from no page"},
		"no figure":               {`"T": "238 ± 2 K"`, `"T": "chilly"`, "is no figure"},
		"no number":               {`"T": "238 ± 2 K"`, `"T": "238 ± few K"`, "is no figure"},
		"no such melting line":    {`"Melt": 1`, `"Melt": 0`, "no melting line"},
		"a solid edge by nobody":  {`"Key": "boil", "By": "paper"`, `"Key": "boil", "By": "somebody"`, "has no source"},
	} {
		if !strings.Contains(extremesKept, c.from) {
			t.Fatalf("%s: nothing to change", name)
		}
		_, err := extremesRead(t, strings.Replace(extremesKept, c.from, c.to, 1), extremesText)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
		if !strings.Contains(name, "edge") && !errors.Is(err, ErrSource) {
			t.Errorf("%s is not a fault of the source: %v", name, err)
		}
	}
}
