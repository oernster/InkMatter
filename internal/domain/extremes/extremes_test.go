package extremes_test

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	. "inkmatter/internal/domain/extremes"
	"inkmatter/testkit"
)

// built is a copy of what is built in, to change at will.
func built(t *testing.T) (out Atlas) {
	t.Helper()
	raw, err := json.Marshal(testkit.Sources().Extremes)
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func of(t *testing.T, a Atlas, key string) *Substance {
	t.Helper()
	i, ok := a.Find(key)
	if !ok {
		t.Fatalf("no %s", key)
	}
	return &a.Of[i]
}

// FR-181: the ice equations answer the values IAPWS R14-08(2011) checks a program by; the others answer
// what their papers' own words do.
func TestTheEquationsAgreeWithTheirSources(t *testing.T) {
	t.Parallel()
	a := built(t)
	for _, c := range []struct {
		of, edge string
		t        float64
		p, off   float64 // in gigapascals
	}{
		{"ice", "melt-i", 260, 0.138268, 5e-7},
		{"ice", "melt-iii", 254, 0.268685, 5e-7},
		{"ice", "melt-v", 265, 0.479640, 5e-7},
		{"ice", "melt-vi", 320, 1.35676, 5e-6},
		{"helium", "melt", 2, 0.003774, 1e-6},
		{"carbon", "berman", 2000, 61000 * 101325e-9, 1e-12},
		{"silica", "hemingway", 1000, 2.76, 1e-9},
		{"silica", "bose", 1000, 2.8846, 1e-9},
		{"silica", "ono", 1500, 9.35, 1e-9},
		{"silica", "zhang", 2773.15, 12.8, 1e-9},
	} {
		if p, ok := of(t, a, c.of).Edge(c.edge).At(c.t); !ok || math.Abs(p-c.p) > c.off {
			t.Errorf("%s of %s at %v K: %v GPa, not %v", c.edge, c.of, c.t, p, c.p)
		}
	}
	// Its check is at 550 K, past what the drawing shows.
	vii := of(t, a, "ice").Edge("melt-vii")
	vii.To = 715
	if p, ok := vii.At(550); !ok || math.Abs(p-6.30871) > 5e-6 {
		t.Errorf("ice VII melts at %v GPa at 550 K", p)
	}
	// What the page of ice says of water's boiling point.
	if p, _ := vii.At(373.15); math.Abs(p-2.45) > 0.005 {
		t.Errorf("ice VII melts at %v GPa where water boils", p)
	}
}

// An edge reaches no further than its source gives it.
func TestAnEdgeEnds(t *testing.T) {
	t.Parallel()
	a := built(t)
	lambda := of(t, a, "helium").Edge("lambda")
	if p, ok := lambda.At(2.172); !ok || math.Abs(p-0.0497*101325e-9) > 1e-12 {
		t.Errorf("the superfluid begins at %v GPa", p)
	}
	for _, warm := range []float64{1.7, 2.2} {
		if _, ok := lambda.At(warm); ok {
			t.Errorf("the table reaches %v K", warm)
		}
	}
	for _, warm := range []float64{100, 280} {
		if _, ok := of(t, a, "ice").Edge("melt-i").At(warm); ok {
			t.Errorf("ice I melts at %v K", warm)
		}
	}
}

// FR-181: every solid edge has a source that is named; the rest are sketches.
func TestEverySolidEdgeHasASource(t *testing.T) {
	t.Parallel()
	a := built(t)
	solid, sketches := 0, 0
	for _, s := range a.Of {
		for _, e := range s.Edges {
			if e.Sketch() {
				sketches++
				continue
			}
			solid++
			if from := a.Sources[e.By]; from.Cite == "" && from.Page == "" {
				t.Errorf("%s of %s is solid by nobody", e.Key, s.Key)
			}
		}
	}
	if solid != 13 || sketches != 22 {
		t.Errorf("%d solid edges and %d sketches", solid, sketches)
	}
}

// The edges meet where the phases do, so that no phase has a gap in what bounds it: from a corner the
// drawing's own side leads on.
func TestTheEdgesJoin(t *testing.T) {
	t.Parallel()
	a := built(t)
	const apart = 0.006 // of the drawing's width or height
	for i := range a.Of {
		s := &a.Of[i]
		for _, p := range s.Phases {
			var last Point
			corner := true // an edge that comes first is held to nothing
			for _, c := range p.Ring {
				from, to := c.At, c.At
				if e := s.Edge(c.Edge); e != nil {
					line := e.Line()
					from, to = line[0], line[len(line)-1]
					if c.Back {
						from, to = to, from
					}
					warmer, harder := math.Abs(from.T-last.T) > apart*(s.Most.T-s.Least.T), math.Abs(from.P-last.P) > apart*(s.Most.P-s.Least.P)
					side := from.T == last.T && (from.T == s.Least.T || from.T == s.Most.T)
					if c.Edge != p.Ring[0].Edge && !side && (warmer && harder || !corner && (warmer || harder)) {
						t.Errorf("%s of %s: %s starts at %v, %v before it", p.Key, s.Key, c.Edge, from, last)
					}
				}
				last, corner = to, c.Edge == ""
			}
		}
	}
}

// FR-180: which phase stands where.
func TestWhichPhaseStandsWhere(t *testing.T) {
	t.Parallel()
	a := built(t)
	for _, c := range []struct {
		of, phase string
		at        Point
	}{
		{"ice", "i", Point{T: 260, P: 0.0001}}, {"ice", "ii", Point{T: 215, P: 0.4}}, {"ice", "iii", Point{T: 250, P: 0.3}},
		{"ice", "v", Point{T: 250, P: 0.5}}, {"ice", "vi", Point{T: 300, P: 1.5}}, {"ice", "vii", Point{T: 300, P: 2.5}},
		{"ice", "viii", Point{T: 250, P: 2.5}}, {"ice", "liquid", Point{T: 300, P: 0.0001}},
		{"helium", "superfluid", Point{T: 1.5, P: 0.001}}, {"helium", "liquid", Point{T: 3, P: 0.001}},
		{"helium", "gas", Point{T: 5, P: 0.0001}}, {"helium", "helium", Point{T: 1.5, P: 0.005}},
		{"carbon", "graphite", Point{T: 293, P: 0.0001}}, {"carbon", "diamond", Point{T: 293, P: 5}},
		{"silica", "quartz", Point{T: 500, P: 0.1}}, {"silica", "coesite", Point{T: 1500, P: 5}}, {"silica", "stishovite", Point{T: 1500, P: 12}},
	} {
		if p := of(t, a, c.of).Under(c.at); p.Key != c.phase {
			t.Errorf("%s at %v is %s, not %s", c.of, c.at, p.Key, c.phase)
		}
	}
}

func TestWhatIsLeftOverIsTheWholeDrawing(t *testing.T) {
	t.Parallel()
	ice := of(t, built(t), "ice")
	if ring := ice.Bounds(ice.Phase("liquid")); len(ring) != 4 || ring[0] != ice.Least || ring[2] != ice.Most {
		t.Errorf("the liquid is bounded by %v", ring)
	}
	if at := ice.Meets[3].Found[0].Point(); at.T != 355 || math.Abs(at.P-2.216) > 1e-12 {
		t.Errorf("ice VI and VII melt at %v", at)
	}
}

// FR-182: sources differ where they are further apart than they say they may be off.
func TestWhereSourcesDiffer(t *testing.T) {
	t.Parallel()
	given := func(v, off int64, unit string) Given {
		return Given{Of: figures.Decimal{Digits: v}, Off: figures.Decimal{Digits: off}, Unit: unit}
	}
	for name, c := range map[string]struct {
		found []Claim
		want  bool
	}{
		"one source":           {[]Claim{{T: given(300, 0, "K"), P: given(3, 0, "GPa")}}, false},
		"within their error":   {[]Claim{{T: given(300, 5, "K"), P: given(3, 1, "GPa")}, {T: given(309, 4, "K"), P: given(4, 0, "GPa")}}, false},
		"other temperatures":   {[]Claim{{T: given(300, 5, "K"), P: given(3, 0, "GPa")}, {T: given(310, 4, "K"), P: given(3, 0, "GPa")}}, true},
		"other pressures":      {[]Claim{{T: given(300, 0, "K"), P: given(3, 0, "GPa")}, {T: given(300, 0, "K"), P: given(4, 0, "GPa")}}, true},
		"one in other units":   {[]Claim{{T: given(300, 0, "K"), P: given(3, 0, "GPa")}, {T: given(300, 0, "K"), P: given(3000, 0, "MPa")}}, false},
		"no temperature in it": {[]Claim{{T: given(300, 0, "K"), P: given(3, 0, "GPa")}, {P: given(3, 0, "GPa")}}, false},
	} {
		if got := (Meet{Found: c.found}).Differ(); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	a, differ := built(t), []string{}
	for _, s := range a.Of {
		for _, m := range s.Meets {
			if m.Differ() {
				differ = append(differ, s.Key+" "+strings.Join(m.Phases, " "))
			}
		}
	}
	if got, want := strings.Join(differ, "; "), "ice ii v vi; carbon graphite diamond liquid; silica coesite stishovite liquid"; got != want {
		t.Errorf("sources differ over %s", got)
	}
}

func TestAFigureKeepsItsDigits(t *testing.T) {
	t.Parallel()
	for want, g := range map[string]Given{
		"4,100 ± 200 K": {Of: figures.Decimal{Digits: 4100}, Off: figures.Decimal{Digits: 200}, Unit: "K"},
		"350.1 MPa":     {Of: figures.Decimal{Digits: 3501, Places: 1}, Unit: "MPa"},
	} {
		if g.String() != want {
			t.Errorf("%s, not %s", g, want)
		}
	}
	cold := Given{Of: figures.Decimal{Digits: -35}, Unit: Celsius}
	if k := cold.Kelvin().String(); k != "238.15" {
		t.Errorf("%s is %s K", cold, k)
	}
	if Units("atm") != 0.000101325 || Units("bushel") != 0 {
		t.Error("a unit is not what it is")
	}
}

// What does not hold together is refused with the reason.
func TestWhatDoesNotHoldIsRefused(t *testing.T) {
	t.Parallel()
	for why, spoil := range map[string]func(a *Atlas, ice *Substance){
		"no substance":                       func(a *Atlas, _ *Substance) { a.Of = nil },
		"no unit":                            func(_ *Atlas, s *Substance) { s.Unit = "bushel" },
		"no phase":                           func(_ *Atlas, s *Substance) { s.Phases = nil },
		"the solid edge melt-i has":          func(_ *Atlas, s *Substance) { s.Edge("melt-i").By = "nobody" },
		"the edge melt-i is no line":         func(_ *Atlas, s *Substance) { s.Edge("melt-i").By = "" },
		"the edge i-ii is no line":           func(_ *Atlas, s *Substance) { s.Edge("i-ii").Points = nil },
		"no edge gone":                       func(_ *Atlas, s *Substance) { s.Phase("i").Ring[1].Edge = "gone" },
		"Crystal of i has no source":         func(_ *Atlas, s *Substance) { s.Phase("i").Facts[0].By = "" },
		"no phase ix":                        func(_ *Atlas, s *Substance) { s.Meets[0].Phases[1] = "ix" },
		"nobody found":                       func(_ *Atlas, s *Substance) { s.Meets[0].Found = nil },
		"no source or pressure":              func(_ *Atlas, s *Substance) { s.Meets[0].Found[0].By = "" },
		"no such meeting":                    func(_ *Atlas, s *Substance) { s.Groups[0].Rows[0].Meet = 99 },
		"says nothing: no edge gone":         func(_ *Atlas, s *Substance) { s.Groups[0].Rows[0].Edges = []string{"gone"} },
		"says nothing: melt-i does not reac": func(_ *Atlas, s *Substance) { s.Groups[0].Rows[0].Edges = []string{"melt-i"} },
		"a row of Where three meet says":     func(_ *Atlas, s *Substance) { s.Groups[0].Rows[0].Value = "many" },
	} {
		a := built(t)
		if err := a.Check(); err != nil {
			t.Fatal(err)
		}
		spoil(&a, of(t, a, "ice"))
		if err := a.Check(); !errors.Is(err, ErrAtlas) || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", why, err)
		}
	}
	a := built(t)
	if _, ok := a.Find("treacle"); ok {
		t.Error("treacle is found")
	}
}
