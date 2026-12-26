package application

import (
	"fmt"
	"slices"
	"strings"

	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/nuclides"
)

// Run is so many slabs of a tower one after another with one colour.
type Run struct{ Band, Many int }

// Tower is an element's nuclides stood on it, the lightest first (FR-039).
type Tower struct {
	Z      int
	Symbol string
	Runs   []Run
}

// Square is a nuclide on the whole chart (FR-040).
type Square struct{ Z, N, Band int }

func towersOf(from Sources) (out []Tower) {
	for _, e := range from.Table.All {
		t := Tower{Z: e.Z, Symbol: e.Symbol}
		for _, n := range from.Chart.Of(e.Z) {
			band := n.Life.Band()
			if last := len(t.Runs) - 1; last >= 0 && t.Runs[last].Band == band {
				t.Runs[last].Many++
			} else {
				t.Runs = append(t.Runs, Run{band, 1})
			}
		}
		out = append(out, t)
	}
	return out
}

func squaresOf(from Sources) (out []Square) {
	for _, n := range from.Chart.All {
		out = append(out, Square{n.Z, n.N, n.Life.Band()})
	}
	return out
}

// TowersPage is the periodic table with a tower on each element; Counts are how
// many slabs have each colour.
type TowersPage struct {
	Towers []Tower
	Total  int
	Counts [nuclides.BandCount]int
}

// TheTowers is the page Nuclides opens on.
func (d *Desk) TheTowers() TowersPage {
	page := TowersPage{Towers: d.towers}
	for _, t := range d.towers {
		for _, r := range t.Runs {
			page.Counts[r.Band] += r.Many
			page.Total += r.Many
		}
	}
	return page
}

// ChartPage is every nuclide by its protons and neutrons.
type ChartPage struct {
	Squares      []Square
	Counts       [nuclides.BandCount]int
	MostZ, MostN int
}

// TheChart is the whole chart (FR-040).
func (d *Desk) TheChart() ChartPage {
	return ChartPage{Squares: d.squares, Counts: d.Chart.Count, MostZ: d.Chart.MostZ, MostN: d.Chart.MostN}
}

// Small is a nuclide's square in the region.
type Small struct {
	Z, N, Band int
	Name, Life string
}

// Ways are which ways the region can move.
type Ways struct{ Up, Down, Left, Right bool }

// RegionPage is a part of the chart near enough to read (FR-041), with the
// nuclide chosen in it.
type RegionPage struct {
	LeastZ, LeastN int
	Squares        []Small
	Z, N           int
	Name, Made     string
	Rows           []Row
	Ways           Ways
}

// Region is the part of the chart showing.
func (d *Desk) Region() RegionPage {
	at := d.page.Nuclides
	n := d.nuclide()
	page := RegionPage{LeastZ: at.LeastZ, LeastN: at.LeastN, Z: at.Z, N: at.N, Name: d.name(at.Z, at.N), Made: made(n)}
	for _, one := range d.Chart.All {
		if at.showing(one.Z, one.N) {
			page.Squares = append(page.Squares, Small{one.Z, one.N, one.Life.Band(), d.symbol(one.Z, one.N), brief(one.Life)})
		}
	}
	_, short, _ := halfLife(n.Life)
	page.Rows = []Row{row("Half-life", short)}
	if len(n.Decays) > 0 {
		first := n.Decays[0]
		page.Rows = append(page.Rows, row("Decays by", first.Name()))
		if z, of, ok := n.Leaves(first); ok {
			page.Rows = append(page.Rows, row("Leaves", d.lower(z, of)))
		}
	}
	page.Ways = Ways{Up: d.leads(1, 0), Down: d.leads(-1, 0), Left: d.leads(0, -1), Right: d.leads(0, 1)}
	return page
}

func plural(n int, of string) string {
	if n == 1 {
		return "1 " + of
	}
	return fmt.Sprintf("%d %ss", n, of)
}

func made(n nuclides.Nuclide) string {
	return plural(n.Z, "proton") + " and " + plural(n.N, "neutron")
}

// shifted is the corner after moving up and right by half the region each.
func (d *Desk) shifted(up, right int) (z, n int) {
	at := d.page.Nuclides
	return at.held(d.Chart, at.LeastZ+up*RegionTall/2, at.LeastN+right*RegionWide/2)
}

// leads reports whether there is anything further that way (FR-042).
func (d *Desk) leads(up, right int) bool {
	to := d.page.Nuclides
	to.LeastZ, to.LeastN = d.shifted(up, right)
	if to.LeastZ == d.page.Nuclides.LeastZ && to.LeastN == d.page.Nuclides.LeastN {
		return false
	}
	return slices.ContainsFunc(d.squares, func(s Square) bool { return to.showing(s.Z, s.N) })
}

// Shift moves the region up and right by half its size each way; it stays where
// there is nothing further. The nuclide chosen is the nearest to it that shows.
func (d *Desk) Shift(up, right int) {
	if !d.leads(up, right) {
		return
	}
	at := &d.page.Nuclides
	at.LeastZ, at.LeastN = d.shifted(up, right)
	if at.showing(at.Z, at.N) {
		return
	}
	best := -1
	far := func(s Square) int { return (s.Z-at.Z)*(s.Z-at.Z) + (s.N-at.N)*(s.N-at.N) }
	for i, s := range d.squares {
		if at.showing(s.Z, s.N) && (best < 0 || far(s) < far(d.squares[best])) {
			best = i
		}
	}
	d.pick(d.Chart.All[best])
}

// pick makes a nuclide the one chosen, its marker where it starts.
func (d *Desk) pick(n nuclides.Nuclide) {
	at := &d.page.Nuclides
	at.Z, at.N, at.PassedTenths = n.Z, n.N, firstHalfLives*tenths
}

// choose picks a nuclide and puts the region about it.
func (d *Desk) choose(n nuclides.Nuclide) {
	d.pick(n)
	d.page.Nuclides.centre(d.Chart)
}

// Near shows the region round a place on the chart, with the nuclide nearest to
// it chosen (FR-041, FR-042).
func (d *Desk) Near(z, n int) {
	d.choose(d.Chart.All[d.Chart.Nearest(z, n)])
	d.page.Nuclides.View = Closer
}

// Ring chooses a nuclide of the region.
func (d *Desk) Ring(z, n int) {
	if i, ok := d.Chart.At(z, n); ok {
		d.pick(d.Chart.All[i])
	}
}

// NuclidesOf shows the region with an element's stable or longest-lived nuclide
// (FR-049).
func (d *Desk) NuclidesOf(z int) {
	d.page.Subject, d.page.Nuclides.View = Nuclides, Closer
	d.choose(d.Chart.All[d.Chart.Longest(z)])
}

// Whole shows the whole chart, OpenNuclide the page of the one chosen and OnChart
// the region round it.
func (d *Desk) Whole() { d.page.Nuclides.View = WholeChart }

func (d *Desk) OpenNuclide() { d.page.Nuclides.View = OneNuclide }

func (d *Desk) OnChart() {
	d.page.Nuclides.View = Closer
	d.page.Nuclides.centre(d.Chart)
}

func (d *Desk) nuclide() nuclides.Nuclide {
	i, _ := d.Chart.At(d.page.Nuclides.Z, d.page.Nuclides.N)
	return d.Chart.All[i]
}

// among is the place of the nuclide chosen in its element's.
func (d *Desk) among(of []nuclides.Nuclide) int {
	return slices.IndexFunc(of, func(n nuclides.Nuclide) bool { return n.N == d.page.Nuclides.N })
}

// Marker is how much is left at a time (FR-046): Passed in half-lives.
type Marker struct {
	Passed         float64
	Time           string
	Share, Says    string
	Earlier, Later bool
}

// NuclidePage is one nuclide. Curve is nil where the share left cannot be drawn,
// which Still then says (FR-047).
type NuclidePage struct {
	Z              int
	Name, Words    string
	Rows           []Row
	Curve          *Marker
	Still          string
	Element        string // empty where no proton makes it one
	Place          string
	Earlier, Later bool
}

// HalfLives is how many the curve runs to.
const HalfLives = mostHalfLives

// TheNuclide is the page of the nuclide chosen (FR-043).
func (d *Desk) TheNuclide() NuclidePage {
	n := d.nuclide()
	of := d.Chart.Of(n.Z)
	i := d.among(of)
	page := NuclidePage{Z: n.Z, Name: d.name(n.Z, n.N), Words: d.Book.Nuclides[d.name(n.Z, n.N)].Text(), Rows: d.facts(n), Earlier: i > 0, Later: i < len(of)-1}
	if page.Words == "" {
		page.Words = made(n) + "."
	}
	if n.Z > 0 {
		page.Element = d.Table.Of(n.Z).Name
	}
	page.Place = fmt.Sprintf("%s to %s: %d of %d", d.name(n.Z, of[0].N), d.lower(n.Z, of[len(of)-1].N), i+1, len(of))
	if len(of) == 1 {
		page.Place = "The only one known"
	}
	switch {
	case n.Life.Curved():
		page.Curve = d.marker(n.Life)
	case n.Life.Kind == nuclides.Stable:
		page.Still = page.Name + " is stable: no decay of it has been seen."
	case n.Life.Kind == nuclides.Unknown:
		page.Still = "The half-life of " + d.lower(n.Z, n.N) + " is not known, so what is left cannot be drawn."
	default:
		page.Still = "Only a limit to the half-life of " + d.lower(n.Z, n.N) + " is known, so what is left cannot be drawn."
	}
	return page
}

func (d *Desk) marker(l nuclides.Life) *Marker {
	const digits = 3
	at := d.page.Nuclides.PassedTenths
	m := &Marker{Passed: float64(at) / tenths, Time: worked(l, int64(at), tenths), Earlier: at > 0, Later: at < mostHalfLives*tenths}
	left := figures.Near(100*nuclides.Left(m.Passed), digits).String()
	if strings.Contains(left, ".") {
		left = strings.TrimSuffix(strings.TrimRight(left, "0"), ".")
	}
	m.Share = left + "% left"
	many := "half-lives"
	if at == tenths {
		many = "half-life"
	}
	m.Says = fmt.Sprintf("%g %s: %s", m.Passed, many, m.Share)
	return m
}

// Pass moves the marker to the next whole half-life: n is -1 for back and 1 for
// on.
func (d *Desk) Pass(n int) {
	at := d.page.Nuclides.PassedTenths
	to := (at/tenths + n) * tenths
	if n < 0 && at%tenths > 0 {
		to = at / tenths * tenths
	}
	d.page.Nuclides.PassedTenths = min(max(0, to), mostHalfLives*tenths)
}

// Along puts the marker so far along the curve: 0 is its start and 1 its end.
func (d *Desk) Along(part float64) {
	const half = 0.5
	d.page.Nuclides.PassedTenths = min(max(0, int(part*mostHalfLives*tenths+half)), mostHalfLives*tenths)
}

// facts are a nuclide's figures. One way of decay has a row for its name and one
// for what it leaves; several have a row each.
func (d *Desk) facts(n nuclides.Nuclide) []Row {
	whole, short, note := halfLife(n.Life)
	out := []Row{{Label: "Half-life", Note: note, Value: whole, Short: short}}
	if len(n.Decays) == 1 {
		way := n.Decays[0]
		out = append(out, row("Decays by", way.Name()+share(way)))
		if z, of, ok := n.Leaves(way); ok {
			out = append(out, row("Leaves", d.lower(z, of)))
		}
	} else {
		for _, way := range n.Decays {
			name := way.Name()
			r := row(strings.ToUpper(name[:1])+name[1:]+share(way), "splits in many ways")
			if z, of, ok := n.Leaves(way); ok {
				r = row(r.Label, "leaves "+d.lower(z, of))
			}
			out = append(out, r)
		}
	}
	spin := strings.ReplaceAll(n.Spin, "-", figures.Minus)
	if spin == "" {
		spin = notKnown
	}
	return append(out, row("Spin and parity", spin), row("Mass", mass(n.Mass)), row("Share in nature", inNature(n.Share)))
}

func share(way nuclides.Decay) string {
	if !way.Share.Known {
		return ""
	}
	return ", " + way.Share.Of.String() + "%"
}

func mass(m nuclides.Measure) string {
	switch {
	case !m.Known:
		return notKnown
	case m.Guessed:
		return m.Of.String() + " u, estimated"
	}
	return m.Of.String() + " u"
}

func inNature(m nuclides.Measure) string {
	if !m.Known {
		return notListed
	}
	return m.Of.String() + "%"
}
