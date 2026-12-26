package nuclides

import "slices"

// Figure is something more measured of a nuclide than its life (FR-205). The
// packed file holds its number.
type Figure int

// The figures: the energies are in MeV, the radius in femtometres, the moments in
// nuclear magnetons and in barns.
const (
	Binding Figure = iota // for each particle
	NeutronOut
	ProtonOut
	ByBeta // what each way of decay lets go
	ByBetaNeutron
	ByAlpha
	ByCapture
	Radius
	Magnetic
	Quadrupole
	Figures
)

// energies are the ways whose energy the source gives.
var energies = map[string]Figure{
	"B-": ByBeta, "B-N": ByBetaNeutron, "A": ByAlpha, "EC": ByCapture, "EC+B+": ByCapture, "B+": ByCapture,
}

// LetsGo is the energy a decay of n lets go, where the source gives it.
func (n Nuclide) LetsGo(d Decay) (Measure, bool) {
	f, ok := energies[d.Code]
	return n.More[f], ok && n.More[f].Known
}

// Sort is what a decay does, as a chain is coloured by it.
type Sort int

const (
	Settled Sort = iota // stable
	Alpha
	BetaMinus
	Capture
	Another // some other way
	Lost    // where a chain ends for want of a way
	Sorts
)

// Sort is which a decay is.
func (d Decay) Sort() Sort {
	switch d.Code {
	case "A":
		return Alpha
	case "B-":
		return BetaMinus
	case "EC", "B+", "EC+B+":
		return Capture
	}
	return Another
}

// End is why a chain goes no further (FR-207).
type End int

const (
	AtStable  End = iota
	Splits        // in ways nobody can name beforehand
	NotHeld       // what is left is not in the source
	NoWay         // the source gives no way it decays
	Backwards     // it comes back to one it has passed
)

// Step is a nuclide of a chain with the way it goes on by. Others are the ways
// that one in a thousand or more take besides; Unsure is set where the source has
// no share for any of several.
type Step struct {
	Nuclide
	Way    Decay
	Others []Decay
	Unsure bool
}

// Least is the least share, in hundredths, of a way that is told of.
const Least = 0.1

// likeliest is the way most of n goes. A change of state alone leaves the same
// nuclide, so it is none.
func (n Nuclide) likeliest() (s Step, ok bool) {
	s.Nuclide = n
	ways := slices.DeleteFunc(slices.Clone(n.Decays), func(d Decay) bool {
		z, of, named := n.Leaves(d)
		return named && z == n.Z && of == n.N
	})
	if len(ways) == 0 {
		return s, false
	}
	best := 0
	for i, d := range ways {
		if d.Share.Of.Float() > ways[best].Share.Of.Float() {
			best = i
		}
	}
	s.Way, s.Unsure = ways[best], len(ways) > 1 && !ways[best].Share.Known
	for i, d := range ways {
		if i != best && d.Share.Of.Float() >= Least {
			s.Others = append(s.Others, d)
		}
	}
	return s, true
}

// Chain follows a nuclide down its likeliest decays to where that ends (FR-206).
func (c *Chart) Chain(z, n int) (steps []Step, end End) {
	seen := map[key]bool{}
	for {
		i, held := c.At(z, n)
		if !held {
			return steps, NotHeld
		}
		if seen[key{z, n}] {
			return steps, Backwards
		}
		seen[key{z, n}] = true
		one := c.All[i]
		if one.Life.Kind == Stable {
			return append(steps, Step{Nuclide: one}), AtStable
		}
		s, ok := one.likeliest()
		steps = append(steps, s)
		if !ok {
			return steps, NoWay
		}
		if z, n, ok = one.Leaves(s.Way); !ok {
			return steps, Splits
		}
	}
}

// Firmest is the measured nuclide held firmest of each mass number, the lightest
// first.
func (c *Chart) Firmest() (out []Nuclide) {
	best := map[int]Nuclide{}
	for _, n := range c.All {
		m := n.More[Binding]
		if had, ok := best[n.A()]; m.Known && !m.Guessed && (!ok || m.Of.Float() > had.More[Binding].Of.Float()) {
			best[n.A()] = n
		}
	}
	for _, n := range best {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b Nuclide) int { return a.A() - b.A() })
	return out
}
