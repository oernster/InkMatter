package sources

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/nuclides"
)

// TableAddress is where the IAEA serves its table of the ground states, which
// holds today's.
const TableAddress = "https://nds.iaea.org/relnsd/v1/data?fields=ground_states&nuclides=all"

// How the table writes what it gives.
var (
	units = map[string]nuclides.Unit{
		"Y": nuclides.Years, "d": nuclides.Days, "h": nuclides.Hours, "m": nuclides.Minutes, "s": nuclides.Seconds, "ms": nuclides.Milliseconds,
		"us": nuclides.Microseconds, "ns": nuclides.Nanoseconds, "ps": nuclides.Picoseconds, "as": nuclides.Attoseconds,
		"MeV": nuclides.MeV, "keV": nuclides.KeV, "eV": nuclides.EV,
	}
	limits = map[string]nuclides.Mark{
		"": nuclides.Exact, "GT": nuclides.MoreThan, "LT": nuclides.LessThan, "GE": nuclides.AtLeast, "AP": nuclides.About,
	}
	// spins are put in words in this order.
	spins = strings.NewReplacer("HIGH J", "high", "GE ", "at least ", "GE", "at least ", " TO ", " to ", ">", "more than ", "-", figures.Minus, " ", " or ")
)

const (
	stable     = "STABLE"
	nobody     = "?" // what it says of a half-life nobody has measured
	tenants    = "Y" // a mass from trends
	decayWays  = 3   // at most, of one nuclide
	toUnits    = -6  // powers of ten from the millionths of a unit that masses are in
	wander     = 0.02
	noProton   = "Nn"
	latinStart = 0x80
)

// row reads the cells of one line of the table by their names.
type row struct {
	at    map[string]int
	cells []string
	fault error
}

func (r *row) text(name string) string { return strings.TrimSpace(r.cells[r.at[name]]) }

func (r *row) fail(name string) {
	r.fault = errors.Join(r.fault, fmt.Errorf("%w: %s is %q", ErrSource, name, r.text(name)))
}

func (r *row) decimal(name string) figures.Decimal {
	d, err := figures.Parse(r.text(name))
	if err != nil {
		r.fail(name)
	}
	return d
}

func (r *row) whole(name string) int {
	n, err := strconv.Atoi(r.text(name))
	if err != nil || n < 0 {
		r.fail(name)
	}
	return n
}

// measure is a figure with how far off it may be in a cell of its own.
func (r *row) measure(name, off string) nuclides.Measure {
	if r.text(name) == "" {
		return nuclides.Measure{}
	}
	m := nuclides.Measure{Of: r.decimal(name), Known: true}
	if r.text(off) != "" {
		m.Up = r.decimal(off)
		m.Down = m.Up
	}
	return m
}

// ReadNuclides reads the table of the ground states.
func ReadNuclides(raw []byte) ([]nuclides.Nuclide, error) {
	// The table is in Latin 1, whose letters past ASCII are only in names of
	// people, which are not read.
	raw = bytes.Map(func(b rune) rune {
		if b >= latinStart {
			return -1
		}
		return b
	}, raw)
	lines, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil || len(lines) == 0 {
		return nil, fmt.Errorf("%w: the table of nuclides: %v", ErrSource, err)
	}
	at := map[string]int{}
	for i, name := range lines[0] {
		at[name] = i
	}
	for _, name := range []string{"z", "n", "abundance", "unc_a", "jp", "half_life", "operator_hl", "unc_hl", "unit_hl", "half_life_sec", "unc_hls", "decay_1", "decay_1_%", "decay_3_%", "atomic_mass", "unc_am", "me_systematics", "discovery"} {
		if _, has := at[name]; !has {
			return nil, fmt.Errorf("%w: no column %s", ErrSource, name)
		}
	}
	for _, m := range moreOf {
		if _, has := at[m.name]; !has {
			return nil, fmt.Errorf("%w: no column %s", ErrSource, m.name)
		}
	}
	var out []nuclides.Nuclide
	for _, cells := range lines[1:] {
		r := row{at: at, cells: cells}
		n := nuclides.Nuclide{Z: r.whole("z"), N: r.whole("n"), Spin: spins.Replace(r.text("jp")), Share: r.measure("abundance", "unc_a")}
		n.Life = r.life()
		n.Mass = r.measure("atomic_mass", "unc_am")
		n.Mass.Of, n.Mass.Up, n.Mass.Down = n.Mass.Of.Shift(toUnits), n.Mass.Up.Shift(toUnits), n.Mass.Down.Shift(toUnits)
		n.Mass.Guessed = r.text("me_systematics") == tenants
		for i := 1; i <= decayWays; i++ {
			name := "decay_" + strconv.Itoa(i)
			d := nuclides.Decay{Code: r.text(name)}
			if d.Code == "" {
				continue
			}
			if !nuclides.KnownWay(d.Code) {
				r.fail(name)
			}
			// Nought is what some rows say of a way whose share is not known.
			if share := r.text(name + "_%"); share != "" && share != "0" {
				d.Share = nuclides.Measure{Of: r.decimal(name + "_%"), Known: true}
			}
			n.Decays = append(n.Decays, d)
		}
		r.more(&n)
		if r.fault != nil {
			return nil, fmt.Errorf("%d protons and %d neutrons: %w", n.Z, n.N, r.fault)
		}
		out = append(out, n)
	}
	return out, nil
}

// moreOf are the rest of a nuclide's figures with their columns and how many powers
// of ten larger the table's unit is.
var moreOf = [nuclides.Figures]struct {
	name, off string
	shift     int
}{
	nuclides.Binding: {"binding", "unc_ba", toMeV}, nuclides.NeutronOut: {"sn", "unc_sn", toMeV}, nuclides.ProtonOut: {"sp", "unc_sp", toMeV},
	nuclides.ByBeta: {"qbm", "unc_qb", toMeV}, nuclides.ByBetaNeutron: {"qbm_n", "unc_qbmn", toMeV}, nuclides.ByAlpha: {"qa", "unc_qa", toMeV},
	nuclides.ByCapture: {"qec", "unc_qec", toMeV}, nuclides.Radius: {"radius", "unc_r", 0}, nuclides.Magnetic: {"magnetic_dipole", "unc_md", 0},
	nuclides.Quadrupole: {"electric_quadrupole", "unc_eq", 0},
}

const toMeV = -3 // powers of ten from keV

// more reads them. A lone neutron's radius is a mean square, which is no radius;
// one particle alone is held by nothing.
func (r *row) more(n *nuclides.Nuclide) {
	for f, m := range moreOf {
		f := nuclides.Figure(f)
		if f == nuclides.Radius && n.Z == 0 || f <= nuclides.ProtonOut && n.A() == 1 {
			continue
		}
		v := r.measure(m.name, m.off)
		v.Of, v.Up, v.Down = v.Of.Shift(m.shift), v.Up.Shift(m.shift), v.Down.Shift(m.shift)
		v.Guessed = v.Known && f < nuclides.Radius && n.Mass.Guessed
		n.More[f] = v
	}
	if r.text("discovery") != "" {
		n.Found = r.whole("discovery")
	}
}

// life reads a half-life. How far off it may be is in its own last digits, which
// is held against the same in seconds.
func (r *row) life() nuclides.Life {
	switch r.text("half_life") {
	case "", nobody:
		return nuclides.Life{}
	case stable:
		return nuclides.Life{Kind: nuclides.Stable}
	}
	l := nuclides.Life{Kind: nuclides.Timed, Of: nuclides.Measure{Of: r.decimal("half_life"), Known: true}}
	var known bool
	if l.Unit, known = units[r.text("unit_hl")]; !known {
		r.fail("unit_hl")
	}
	if l.Mark, known = limits[r.text("operator_hl")]; !known {
		r.fail("operator_hl")
	}
	if l.Unit >= nuclides.MeV {
		l.Kind = nuclides.ByWidth
	}
	var err error
	if l.Lasts, err = strconv.ParseFloat(r.text("half_life_sec"), 64); err != nil || l.Lasts <= 0 {
		r.fail("half_life_sec")
	}
	up, down, two := strings.Cut(strings.TrimPrefix(r.text("unc_hl"), "+"), "-")
	if !two {
		down = up
	}
	if up == "" {
		return l
	}
	for _, off := range []struct {
		text string
		into *figures.Decimal
	}{{up, &l.Of.Up}, {down, &l.Of.Down}} {
		digits, err := strconv.ParseInt(off.text, ten, 64)
		if err != nil {
			r.fail("unc_hl")
		}
		*off.into = figures.Decimal{Digits: digits, Places: l.Of.Of.Places}
	}
	if seconds, err := strconv.ParseFloat(r.text("unc_hls"), 64); l.Kind == nuclides.Timed && !two && (err != nil || !near(l.Of.Up.Float()*l.Unit.Length(), seconds)) {
		r.fail("unc_hls")
	}
	return l
}

func near(a, b float64) bool { return math.Abs(a-b) <= wander*math.Max(a, b) }
