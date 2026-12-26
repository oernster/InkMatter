package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/testkit"
)

// FR-039 and FR-040: every nuclide has its slab or square; the key adds up.
func TestTowersAndChart(t *testing.T) {
	t.Parallel()
	d := opened()
	towers, chart := d.TheTowers(), d.TheChart()
	same(t, "towers", len(towers.Towers), 118)
	same(t, "slabs", towers.Total, 3383)
	same(t, "squares", len(chart.Squares), 3386)
	sum, all := 0, 0
	for i := range towers.Counts {
		sum += towers.Counts[i]
		all += chart.Counts[i]
	}
	same(t, "the towers' key", sum, 3383)
	same(t, "the chart's key", all, 3386)
	same(t, "stable (FR-045)", chart.Counts[nuclides.StableBand], 244)
	same(t, "the heaviest", chart.MostZ, 118)
	many := 0
	for _, r := range towers.Towers[79].Runs {
		many += r.Many
	}
	same(t, "mercury's tower", many, 47)
}

// FR-041 and FR-042.
func TestTheRegion(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Nuclides)
	d.Near(6, 8)
	r := d.Region()
	same(t, "what a tap chooses", r.Name+", "+r.Made, "Carbon-14, 6 protons and 8 neutrons")
	found := false
	for _, s := range r.Squares {
		if s.Z == 6 && s.N == 8 {
			found = s.Name == "C-14" && s.Life == "5,700 y"
		}
	}
	same(t, "its square", found, true)
	same(t, "it decays by", value(t, r.Rows, "Decays by"), "beta minus")
	same(t, "it leaves", value(t, r.Rows, "Leaves"), "nitrogen-14")
	d.Ring(6, 6)
	same(t, "another ringed", d.Region().Name, "Carbon-12")
	d.Ring(6, 90)
	same(t, "a square with none", d.Region().Name, "Carbon-12")

	d.NuclidesOf(1)
	r = d.Region()
	same(t, "from hydrogen", r.Name, "Hydrogen-1")
	if r.Ways.Down || r.Ways.Left || !r.Ways.Up || !r.Ways.Right {
		t.Errorf("from hydrogen: %+v", r.Ways)
	}
	d.Shift(-1, 0)
	same(t, "nothing further down", d.Region().LeastZ, 0)
	d.Shift(0, 1)
	r = d.Region()
	if r.LeastN != 5 || r.N < 5 {
		t.Errorf("one to the right starts at %d and rings %s", r.LeastN, r.Name)
	}
	d.Shift(1, 0)
	name := d.Region().Name
	d.Shift(0, 1)
	d.Shift(0, -1)
	if d.Region().LeastN != 5 || name == "" {
		t.Error("right and left do not undo each other")
	}
	d.Near(90, 3) // far from every nuclide: the nearest is ringed
	r = d.Region()
	if _, is := testkit.Sources().Chart.At(r.Z, r.N); !is || len(r.Squares) == 0 {
		t.Errorf("a tap where none is rings %s", r.Name)
	}
	// FR-049: from tin the region holds Sn-120.
	d.NuclidesOf(50)
	same(t, "from tin", d.Region().Name, "Tin-120")
	d.Near(0, 4)
	same(t, "neutrons alone", d.Region().Name, "4 neutrons")
}

// Wherever the arrows lead, the nuclide ringed is in the region.
func TestTheRingStaysInTheRegion(t *testing.T) {
	t.Parallel()
	d := opened()
	d.NuclidesOf(1)
	for step := range 200 {
		way := [][2]int{{0, 1}, {1, 0}, {0, 1}, {0, -1}, {1, 0}, {-1, 0}, {0, 1}}[step%7]
		d.Shift(way[0], way[1])
		r := d.Region()
		if r.Z < r.LeastZ || r.Z >= r.LeastZ+RegionTall || r.N < r.LeastN || r.N >= r.LeastN+RegionWide {
			t.Fatalf("%s is not in the region at %d, %d", r.Name, r.LeastZ, r.LeastN)
		}
	}
}

// FR-043: carbon-14 and others with something of their own to say.
func TestANuclide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Nuclides)
	page := func(z, n int) NuclidePage {
		d.Near(z, n)
		d.OpenNuclide()
		return d.TheNuclide()
	}
	for _, c := range []struct {
		z, n        int
		label, want string
	}{
		{6, 8, "Half-life", "5,700 ± 30 years"},
		{6, 8, "Decays by", "beta minus, 100%"},
		{6, 8, "Leaves", "nitrogen-14"},
		{6, 8, "Share in nature", "not listed"},
		{6, 6, "Half-life", "stable"},
		{6, 6, "Share in nature", "98.94%"},
		{6, 6, "Mass", "12.000000 u"},
		{92, 146, "Half-life", "(4.468 ± 0.006) billion years"},
		{92, 146, "Alpha, 100%", "leaves thorium-234"},
		{92, 146, "Spontaneous fission, 0.0000545%", "splits in many ways"},
		{4, 4, "Half-life", "worked out from a width of 5.57 eV 81.9 as"},
		{1, 4, "Half-life", "worked out from a width of 5.3 MeV 8.6 × 10⁻²³ seconds"},
		{118, 176, "Half-life", "0.58 +0.44 −0.18 ms"},
		{118, 176, "Mass", "294.213979 u, estimated"},
		{83, 126, "Half-life", "(2.01 ± 0.08) × 10¹⁹ years"},
		{83, 126, "Spin and parity", "9/2−"},
	} {
		same(t, d.name(c.z, c.n)+", "+c.label, value(t, page(c.z, c.n).Rows, c.label), c.want)
	}
	c := page(6, 8)
	same(t, "its place", c.Tower[0], "Carbon's tower: 7 of 14")
	same(t, "its element", c.Element, "Carbon")
	same(t, "its article", d.Article(), "Carbon-14")
	if !strings.HasPrefix(c.Words, "Carbon-14, C-14") {
		t.Errorf("%q", c.Words)
	}
	d.Move(1)
	same(t, "the next", d.TheNuclide().Name, "Carbon-15")
	same(t, "with no words of its own", d.TheNuclide().Words, "6 protons and 9 neutrons.")
	same(t, "its article", d.Article(), "Isotopes of carbon")
	d.OnChart()
	same(t, "on the chart", d.Region().Name, "Carbon-15")
	first := page(6, 2)
	d.Move(-1)
	same(t, "none before the first", d.TheNuclide().Name, first.Name)
	n := page(0, 1)
	same(t, "the neutron", n.Name+n.Element+", "+n.Words, "Neutron, 0 protons and 1 neutron.")
	same(t, "which has no tower", len(n.Tower), 0)
	same(t, "its place", n.Place, "Neutron to 6 neutrons: 1 of 3")
	same(t, "its article", d.Article(), "Neutron")
	same(t, "the only one", page(118, 176).Tower[0], "Oganesson's tower: 1 of 1")
}

// name is a nuclide as the tests write it.
func (d desk) name(z, n int) string { return d.Table.Of(z).Name + "-" + atlas.Count(z+n) }

// FR-044 and FR-045: every mark of the source is in words, stable and not known
// stand only where the source has them.
func TestEveryHalfLifeSaysWhatItsSourceDoes(t *testing.T) {
	t.Parallel()
	d := opened()
	words := map[nuclides.Mark]string{nuclides.MoreThan: "more than ", nuclides.LessThan: "less than ", nuclides.AtLeast: "at least ", nuclides.About: "about "}
	marks := 0
	for _, n := range testkit.Sources().Chart.All {
		d.Near(n.Z, n.N)
		short := value(t, d.Region().Rows, "Half-life")
		d.OpenNuclide()
		whole := d.TheNuclide().Rows[0].Value
		if want := words[n.Life.Mark]; want != "" {
			marks++
			if !strings.HasPrefix(whole, want) || !strings.HasPrefix(short, want) {
				t.Errorf("%d, %d: %q and %q for %q", n.Z, n.N, whole, short, want)
			}
		}
		if (whole == "stable") != (n.Life.Kind == nuclides.Stable) || (whole == "not known") != (n.Life.Kind == nuclides.Unknown) {
			t.Errorf("%d, %d: %q", n.Z, n.N, whole)
		}
		guessed := strings.HasSuffix(value(t, d.TheNuclide().Rows, "Mass"), "estimated")
		same(t, "a mass from trends says so", guessed, n.Mass.Guessed)
	}
	if marks == 0 {
		t.Error("no limit is in the data")
	}
}

// FR-046 and FR-047.
func TestHowMuchIsLeft(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Near(6, 8)
	at := func() string {
		m := d.TheNuclide().Curve
		return m.Time + ": " + m.Says
	}
	same(t, "at first", at(), "11,400 years: 2 half-lives: 25% left")
	d.Pass(-1)
	same(t, "one back", at(), "5,700 years: 1 half-life: 50% left")
	d.Along(0.25)
	same(t, "a tap", at(), "8,550 years: 1.5 half-lives: 35.4% left")
	d.Pass(-1)
	same(t, "back to a whole one", at(), "5,700 years: 1 half-life: 50% left")
	d.Along(0.25)
	d.Pass(1)
	same(t, "on to a whole one", at(), "11,400 years: 2 half-lives: 25% left")
	d.Along(-1)
	same(t, "the start", at(), "0 years: 0 half-lives: 100% left")
	same(t, "nothing earlier", d.TheNuclide().Curve.Earlier, false)
	d.Along(2)
	same(t, "the end", at(), "34,200 years: 6 half-lives: 1.56% left")
	same(t, "nothing later", d.TheNuclide().Curve.Later, false)
	d.Near(4, 4) // known by its width
	same(t, "a width", at(), "164 as: 2 half-lives: 25% left")
	d.Along(0)
	same(t, "a width's start", at(), "0 seconds: 0 half-lives: 100% left")
	d.Near(1, 4)
	same(t, "a very short one", at(), "1.7 × 10⁻²² seconds: 2 half-lives: 25% left")

	still := func(z, n int) string {
		d.Near(z, n)
		p := d.TheNuclide()
		if p.Curve != nil {
			return "a curve"
		}
		return p.Still
	}
	same(t, "a stable one", still(6, 6), "Carbon-12 is stable: no decay of it has been seen.")
	unknown, limit := 0, 0
	for _, n := range testkit.Sources().Chart.All {
		switch {
		case n.Life.Kind == nuclides.Unknown && unknown == 0:
			unknown++
			if s := still(n.Z, n.N); !strings.Contains(s, "is not known, so") {
				t.Errorf("%q", s)
			}
		case n.Life.Mark == nuclides.MoreThan && limit == 0:
			limit++
			if s := still(n.Z, n.N); !strings.Contains(s, "Only a limit") {
				t.Errorf("%q", s)
			}
		}
	}
	same(t, "one of each", unknown+limit, 2)
}
