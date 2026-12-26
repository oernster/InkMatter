package fluids_test

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"inkmatter/internal/domain/fluids"
	"inkmatter/testkit"
)

const (
	water = iota
	nitrogen
	oxygen
	argon
	dioxide
	helium
)

func fluid(i int) *fluids.Substance { return &testkit.Sources().Fluids[i] }

// near checks a figure to a part of itself.
func near(t *testing.T, what string, got, want, part float64) {
	t.Helper()
	if !(math.Abs(got-want) <= part*math.Abs(want)) {
		t.Errorf("%s: %.10g, want %.10g", what, got, want)
	}
}

// Water agrees with the values IAPWS publishes to check a program by (R6-95,
// table 7): temperature, density, pressure in MPa, Cv and entropy in kJ/(kg K).
func TestWaterAgreesWithItsCheckValues(t *testing.T) {
	const nine, five = 5.1e-9, 1e-5
	for _, c := range [][5]float64{
		{300, 996.5560, 0.0992418352, 4.13018112, 0.393062643},
		{300, 1005.308, 20.0022515, 4.06798347, 0.387405401},
		{300, 1188.202, 700.004704, 3.46135580, 0.132609616},
		{500, 0.4350000, 0.0999679423, 1.50817541, 7.94488271},
		{500, 4.532000, 0.999938125, 1.66991025, 6.82502725},
		{500, 838.0250, 10.0003858, 3.22106219, 2.56690919},
		{500, 1084.564, 700.000405, 3.07437693, 2.03237509},
		{647, 358.0000, 22.0384756, 6.18315728, 4.32092307},
		{900, 0.2410000, 0.100062559, 1.75890657, 9.16653194},
		{900, 52.61500, 20.0000690, 1.93510526, 6.59070225},
		{900, 870.7690, 700.000006, 2.66422350, 4.17223802},
	} {
		// A state at 900 K and 0.1 MPa is a gas; each is found by its volume.
		s := fluid(water).ByVolume(c[0], 1/c[1])
		if len(s.Of) != 1 {
			t.Fatalf("%v K, %v kg/m³: %+v", c[0], c[1], s)
		}
		part := nine
		if c[1] == 996.5560 {
			part = five // the release says that this one loses digits
		}
		near(t, "pressure", s.P/1e6, c[2], part)
		near(t, "Cv", s.Of[0].Cv/1e3, c[3], nine)
		near(t, "entropy", s.Of[0].S/1e3, c[4], nine)
	}
}

// boiled is a published pair of liquid and vapour: MPa, kg/m³, kJ/kg, kJ/(kg K).
type boiled struct {
	of                     int
	t, p                   float64
	rho, h, s              [2]float64
	partP, partRho, partHS float64
}

func TestBoilingAgreesWithThePapers(t *testing.T) {
	const water8 = 1.1e-8
	for _, c := range []boiled{
		{water, 275, 0.698451167e-3, [2]float64{999.887406, 0.550664919e-2}, [2]float64{7.75972202, 2504.28995}, [2]float64{0.0283094670, 9.10660121}, water8, water8, water8},
		{water, 450, 0.932203564, [2]float64{890.341250, 4.81200360}, [2]float64{749.161585, 2774.41078}, [2]float64{2.10865845, 6.60921221}, water8, water8, water8},
		{water, 625, 16.9082693, [2]float64{567.090385, 118.290280}, [2]float64{1686.26976, 2550.71625}, [2]float64{3.80194683, 5.18506121}, water8, water8, water8},
		{argon, 90, 0.13351, [2]float64{1378.63, 7.4362}, [2]float64{-269.61, -110.55}, [2]float64{-2.4645, -0.69718}, 5e-5, 1e-5, 5e-5},
		{dioxide, 240, 1.2825, [2]float64{1088.87, 33.295}, [2]float64{-379.94, -70.293}, [2]float64{-2.0155, -0.72532}, 5e-5, 2e-5, 5e-5},
		{dioxide, 300, 6.7131, [2]float64{679.24, 268.58}, [2]float64{-223.40, -119.70}, [2]float64{-1.4631, -1.1175}, 5e-5, 2e-5, 5e-5},
		{nitrogen, 63.151, 0.01252, [2]float64{30.957 * 28.01348, 0.02407 * 28.01348}, [2]float64{-4222.6 / 28.01348, 1814.7 / 28.01348}, [2]float64{67.951 / 28.01348, 163.55 / 28.01348}, 3e-4, 2e-4, 5e-5},
		{helium, 2.1768, 0.005039330380576782, [2]float64{36480.345279536894 * 0.004002602, 293.4086620597635 * 0.004002602}, [2]float64{-27.453949214172045 / 4.002602, 63.49300552397472 / 4.002602}, [2]float64{-7.706351456624658 / 4.002602, 34.07376372995501 / 4.002602}, 1e-6, 1e-6, 1e-6},
	} {
		s := fluid(c.of)
		// Half of each, by weight, is a state of both.
		got := s.ByVolume(c.t, (1/c.rho[0]+1/c.rho[1])/2)
		if !got.Shared || len(got.Of) != 2 {
			t.Fatalf("%s at %v K: %+v", s.Name, c.t, got)
		}
		near(t, s.Name+"'s share of vapour", got.Vapour, 0.5, 1e-3)
		near(t, s.Name+"'s pressure", got.P/1e6, c.p, c.partP)
		for i, of := range got.Of {
			near(t, s.Name+"'s density", of.Rho, c.rho[i], c.partRho)
			near(t, s.Name+"'s enthalpy", of.H/1e3, c.h[i], c.partHS)
			near(t, s.Name+"'s entropy", of.S/1e3, c.s[i], c.partHS)
		}
	}
	// Oxygen's paper gives the densities (Schmidt and Wagner, table 4).
	got := fluid(oxygen).ByVolume(150, 1/300.0)
	near(t, "oxygen's liquid", got.Of[0].Rho, 21.1096*31.9988, 5e-6)
	near(t, "oxygen's vapour", got.Of[1].Rho, 6.71701*31.9988, 5e-6)
}

// The borders of ice are held to IAPWS's check values (R14-08, table 3), the
// others to the points at which their own lines meet.
func TestTheSolidsBorders(t *testing.T) {
	w := fluid(water)
	if p, _ := w.Frost(230); math.Abs(p-8.94735) > 5e-6 {
		t.Errorf("frost at 230 K: %v Pa", p)
	}
	at := map[float64]float64{260: 138.268, 254: 268.685, 265: 479.640, 320: 1356.76}
	line := w.MeltingLine(1601, w.Range.Most)
	for i, m := range line[1:] {
		for T, p := range at {
			// Between the two points on either side it is as good as straight.
			a := line[i]
			if low, high := min(a.T, m.T), max(a.T, m.T); low <= T && T <= high && high-low < 1 && math.Abs(m.P/1e6-p) < p/10 {
				near(t, "ice's edge", (a.P+(m.P-a.P)*(T-a.T)/(m.T-a.T))/1e6, p, 5e-6)
				delete(at, T)
			}
		}
	}
	if len(at) > 0 {
		t.Errorf("no edge of ice at %v", at)
	}
	for i := range helium {
		s := fluid(i)
		p, ok := s.Frost(s.Triple.T)
		if !ok {
			t.Fatal(s.Name)
		}
		near(t, s.Name+"'s triple point", p, s.Triple.P, 3e-4)
	}
	if _, ok := fluid(helium).Frost(2); ok {
		t.Error("helium has frost")
	}
	if _, ok := w.Frost(300); ok {
		t.Error("frost over the triple point")
	}
}

func only(s fluids.State) fluids.Phase {
	if len(s.Phases) != 1 {
		return fluids.PhaseCount
	}
	return s.Phases[0]
}

func TestAStateByTemperatureAndPressure(t *testing.T) {
	for _, c := range []struct {
		of    int
		t, p  float64
		phase fluids.Phase
		why   fluids.Reason
	}{
		{water, 298.15, 1e5, fluids.Liquid, fluids.Held},
		{water, 260, 1.5e8, fluids.Liquid, fluids.Held},
		{water, 260, 10, fluids.Vapour, fluids.Held},
		{water, 260, 1e5, fluids.Solid, fluids.Frozen},
		{water, 260, 9e8, fluids.Solid, fluids.Frozen},
		{water, 220, 1, fluids.Vapour, fluids.Cold},
		{water, 220, 1e5, fluids.Solid, fluids.Frozen},
		{water, 290, 9.9e8, fluids.Solid, fluids.Frozen},
		{water, 400, 1e5, fluids.Vapour, fluids.Held},
		{water, 700, 1e5, fluids.Gas, fluids.Held},
		{water, 700, 3e7, fluids.Supercritical, fluids.Held},
		{water, 647.09, 3e7, fluids.Liquid, fluids.Held},
		{nitrogen, 50, 1e6, fluids.Solid, fluids.Frozen},
		{helium, 4, 1e5, fluids.Liquid, fluids.Held},
		{helium, 4, 9e6, fluids.Liquid, fluids.Held},
		{helium, 4, 3e7, fluids.Solid, fluids.Frozen},
		{oxygen, 295, 7e7, fluids.Supercritical, fluids.Held},
	} {
		s := fluid(c.of)
		got := s.ByPressure(c.t, c.p)
		if only(got) != c.phase || got.Why != c.why || (c.why == fluids.Held) != (len(got.Of) == 1) {
			t.Errorf("%s at %v K, %v Pa: %+v", s.Name, c.t, c.p, got)
		}
	}
	room := fluid(water).ByPressure(298.15, 1e5)
	near(t, "water at 25 °C", room.Of[0].Rho, 997.05, 1e-4)
	near(t, "its volume", room.V*room.Of[0].Rho, 1, 1e-12)
}

func TestTwoPhasesStandTogether(t *testing.T) {
	w := fluid(water)
	s := w.ByPressure(373.124, 101325)
	if !slices.Equal(s.Phases, []fluids.Phase{fluids.Liquid, fluids.Vapour}) || s.V != 0 || s.Shared || len(s.Of) != 2 {
		t.Errorf("boiling water: %+v", s)
	}
	melts := w.MeltingLine(3, w.Range.Most)[1]
	if end := slices.MaxFunc(w.MeltingLine(3, 300), func(a, b fluids.Point) int { return cmp.Compare(a.T, b.T) }); end.T != 300 {
		t.Errorf("stopped at 300 K the line ends at %v", end.T)
	}
	if short := w.MeltingLine(3, 255); len(short) != 6 { // of the two sorts of ice that melt under it
		t.Errorf("up to 255 K there are %d points", len(short))
	}
	if s := w.ByPressure(melts.T, melts.P); !slices.Equal(s.Phases, []fluids.Phase{fluids.Solid, fluids.Liquid}) || s.Why != fluids.Frozen || len(s.Of) != 0 {
		t.Errorf("melting ice: %+v", s)
	}
	frost, _ := w.Frost(260)
	if s := w.ByPressure(260, frost); !slices.Equal(s.Phases, []fluids.Phase{fluids.Solid, fluids.Vapour}) {
		t.Errorf("frost: %+v", s)
	}
	// In the last hair before the critical point no two densities are told.
	c := w.Critical.T - 0.01
	if s := w.ByPressure(c, w.Boils(c)); len(s.Phases) != 2 || len(s.Of) != 0 {
		t.Errorf("by the critical point: %+v", s)
	}
}

func TestOutsideTheRange(t *testing.T) {
	w := fluid(water)
	for _, c := range []struct {
		s   fluids.State
		why fluids.Reason
	}{
		{w.ByPressure(3000, 1e5), fluids.Hot},
		{w.ByPressure(300, 2e9), fluids.High},
		{w.ByPressure(300, 0), fluids.Impossible},
		{w.ByPressure(-1, 1e5), fluids.Impossible},
		{fluid(helium).ByPressure(2, 1e5), fluids.Cold},
		{w.ByVolume(3000, 1), fluids.Hot},
		{w.ByVolume(300, 0), fluids.Impossible},
		{w.ByVolume(300, 1e-9), fluids.Frozen},
		{w.ByVolume(1000, 1e-9), fluids.High},
		{w.ByVolume(260, 0.5), fluids.Frozen},
		{fluid(argon).ByVolume(83.8059, 0.0005), fluids.Frozen},
		{w.ByBoth(0, 1), fluids.Impossible},
		{w.ByBoth(2e9, 1), fluids.High},
		{w.ByBoth(1e5, 100), fluids.Hot},
		{w.ByBoth(1e5, 1e-5), fluids.Frozen},
		{w.ByBoth(2.09e8, 1e-5), fluids.Frozen},
		{fluid(helium).ByBoth(1e5, 1e-5), fluids.Cold},
	} {
		if c.s.Why != c.why || len(c.s.Of) != 0 {
			t.Errorf("want %v: %+v", c.why, c.s)
		}
	}
	if s := fluid(helium).ByPressure(2, 1e5); len(s.Phases) != 0 {
		t.Errorf("superfluid helium: %+v", s)
	}
}

// Whatever two of the three are set, the third is the same (FR-062, FR-063).
func TestTheThirdIsWorkedOut(t *testing.T) {
	const part = 1e-4
	for _, c := range []struct {
		of   int
		t, p float64
	}{
		{water, 298.15, 1e5}, {water, 373.0, 101325}, {water, 374, 101325}, {water, 600, 5e7}, {water, 1200, 1e3}, {water, 262, 1.6e8}, {water, 260, 100}, {water, 280, 1e5},
		{water, 646.5, 2.3e7}, {nitrogen, 70, 1e5}, {nitrogen, 300, 1e5}, {oxygen, 90, 1e5}, {argon, 90, 1e6}, {dioxide, 300, 7e6}, {dioxide, 310, 8e6}, {helium, 4, 1e5}, {helium, 300, 1e5},
	} {
		s := fluid(c.of)
		first := s.ByPressure(c.t, c.p)
		if first.V == 0 {
			t.Fatalf("%s at %v K, %v Pa: %+v", s.Name, c.t, c.p, first)
		}
		second := s.ByVolume(c.t, first.V)
		near(t, s.Name+"'s pressure", second.P, c.p, part)
		third := s.ByBoth(c.p, first.V)
		near(t, s.Name+"'s temperature", third.T, c.t, part)
		if only(second) != only(first) || only(third) != only(first) {
			t.Errorf("%s: %v, %v, %v", s.Name, first.Phases, second.Phases, third.Phases)
		}
	}
	w := fluid(water)
	mixed := w.ByBoth(101325, 0.5)
	if !mixed.Shared || mixed.Vapour < 0.29 || mixed.Vapour > 0.31 {
		t.Errorf("wet steam: %+v", mixed)
	}
	near(t, "its temperature", mixed.T, 373.1243, 1e-6)
	// Water's own boiling densities are of the one phase or the other.
	for i, of := range w.ByPressure(373.124, 101325).Of {
		s := w.ByBoth(101325, of.Volume())
		near(t, "at the edge", s.T, 373.1243, 1e-5)
		if s = w.ByVolume(373.124, of.Volume()); only(s) != fluids.Liquid+fluids.Phase(i) {
			t.Errorf("at the edge %d: %+v", i, s)
		}
	}
	// Just under the critical pressure liquid and vapour are not told apart.
	if s := w.ByBoth(w.Critical.P*0.99999, 1/322.0); s.Shared || s.T < 646 || s.T > 648 {
		t.Errorf("by the critical point: %+v", s)
	}
}

func TestHeating(t *testing.T) {
	const points = 40
	w := fluid(water)
	h := w.Heat(101325, 200, 600, points)
	near(t, "water boils", h.Boils, 373.1243, 1e-6)
	if len(h.Lines) != 2 {
		t.Fatalf("%d lines", len(h.Lines))
	}
	last, first := h.Lines[0][points], h.Lines[1][0]
	near(t, "the last liquid", last.Of.Rho, 958.37, 1e-4)
	near(t, "the first steam", first.Of.Rho, 0.5977, 1e-3)
	near(t, "melts", h.Lines[0][0].T, 273.15, 1e-4)
	if h := w.Heat(3e7, 200, 800, points); h.Boils != 0 || len(h.Lines) != 1 || len(h.Lines[0]) != points {
		t.Errorf("over the critical pressure: %+v", h)
	}
	if h := w.Heat(101325, 400, 600, points); h.Boils != 0 || len(h.Lines) != 1 {
		t.Errorf("steam alone: %+v", h)
	}
	for _, p := range []float64{0, 2e9} {
		if h := w.Heat(p, 200, 600, points); h.Lines != nil {
			t.Errorf("at %v Pa: %+v", p, h)
		}
	}
	if h := fluid(argon).Heat(1e9, 55, 230, points); h.Lines != nil {
		t.Errorf("frozen throughout: %+v", h)
	}
}

func TestSqueezing(t *testing.T) {
	const points = 40
	w := fluid(water)
	q := w.Squeeze(550, 1e-3, 1, points)
	near(t, "the pressure at 550 K", q.Flat[0].P, 6117183.6, 1e-6)
	near(t, "the last liquid", q.Flat[0].V, 0.00132309, 1e-5)
	near(t, "the first vapour", q.Flat[1].V, 0.0317721, 1e-5)
	if len(q.Lines) != 2 || q.Lines[0][points-1].V > q.Flat[0].V*(1+1e-9) || q.Lines[0][0].P > w.Range.Pressure*(1+1e-6) {
		t.Errorf("%+v", q)
	}
	if q := w.Squeeze(700, 1e-3, 1, points); q.Flat[0].P != 0 || len(q.Lines) != 1 {
		t.Errorf("over the critical point: %+v", q)
	}
	if q := w.Squeeze(300, 0.01, 1, points); q.Lines[0] != nil {
		t.Errorf("no liquid is so thin: %+v", q.Lines[0])
	}
	if q := w.Squeeze(260, 1e-3, 1, points); q.Lines != nil {
		t.Errorf("under the triple point: %+v", q)
	}
	dome := w.Dome(points)
	if len(dome) != 2*points || dome[0].V > dome[points].V || dome[points].V > dome[2*points-1].V {
		t.Errorf("the dome: %v", dome)
	}
	line := w.BoilingLine(points)
	near(t, "it ends", line[points-1].P, w.Critical.P, 1e-9)
}

func TestTheFigures(t *testing.T) {
	p := fluids.Properties{P: 1, Rho: 2, H: 3, S: 4, Cv: 5, Cp: 6}
	want := []float64{2, 0.5, 3, 4, 6, 5}
	for f := range fluids.FigureCount {
		if got := f.Of(p); got != want[f] {
			t.Errorf("figure %d: %v", f, got)
		}
	}
}
