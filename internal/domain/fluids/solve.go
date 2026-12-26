package fluids

import "math"

const (
	// near is how much of the critical temperature the boiling line is worked out
	// to. Above it liquid and vapour are too alike to be told apart in numbers.
	near = 0.9999
	// settled is when a density counts as found, as a part of itself.
	settled = 1e-11
	// cautious is the most a step takes of what lies between liquid and vapour.
	cautious = .25
	// tries is more than any search takes.
	tries = 100
)

func (g Guess) at(over float64) float64 {
	sum := 0.0
	for _, e := range g.Terms {
		sum += e.N * math.Pow(1-over, e.T)
	}
	if g.Tau {
		sum /= over
	}
	if g.Exp {
		return g.Rho * math.Exp(sum)
	}
	return g.Rho * (1 + sum)
}

// boiling finds the liquid and the vapour, in mol/m³, that stand together at a
// temperature: those of one pressure and one Gibbs energy. False where there are
// none to be told apart.
func (s *Substance) boiling(t float64) (p, liquid, vapour float64, ok bool) {
	over := t / s.Critical.T
	if t > near*s.Critical.T {
		return 0, 0, 0, false
	}
	tau := s.Reduce.T / t
	l, v := s.Liquid.at(over)/s.Reduce.Rho, s.Vapour.at(over)/s.Reduce.Rho
	for range tries {
		a, b := s.residual(l, tau), s.residual(v, tau)
		jl, jv := l*(1+l*a.d), v*(1+v*b.d)
		kl, kv := l*a.d+a.f+math.Log(l), v*b.d+b.f+math.Log(v)
		jld, jvd := 1+2*l*a.d+l*l*a.dd, 1+2*v*b.d+v*v*b.dd
		kld, kvd := 2*a.d+l*a.dd+1/l, 2*b.d+v*b.dd+1/v
		det := jvd*kld - jld*kvd
		dl := ((kv-kl)*jvd - (jv-jl)*kvd) / det
		dv := ((kv-kl)*jld - (jv-jl)*kld) / det
		// Close to the critical point a whole step can carry the two past each other.
		if bold := max(math.Abs(dl), math.Abs(dv)) / (l - v); bold > cautious {
			dl, dv = dl*cautious/bold, dv*cautious/bold
		}
		l, v = l+dl, v+dv
		if math.Abs(dl) < settled*l && math.Abs(dv) < settled*v {
			break
		}
	}
	return v * s.Reduce.Rho * s.Gas * t * (1 + v*s.residual(v, tau).d), l * s.Reduce.Rho, v * s.Reduce.Rho, true
}

// Boils is the pressure at which a temperature boils, up to the critical point:
// the last hair before that is a straight line.
func (s *Substance) Boils(t float64) float64 {
	p, _, _, ok := s.boiling(t)
	if ok {
		return p
	}
	last := near * s.Critical.T
	p, _, _, _ = s.boiling(last)
	return p + (s.Critical.P-p)*(t-last)/(s.Critical.T-last)
}

// BoilsAt is the temperature at which a pressure boils; false where none does.
func (s *Substance) BoilsAt(p float64) (t float64, ok bool) {
	if p < s.Triple.P || p >= s.Critical.P {
		return 0, false
	}
	return halve(s.Triple.T, s.Critical.T, func(t float64) bool { return s.Boils(t) < p }), true
}

// BoilingLine is the line from the triple point to the critical one.
func (s *Substance) BoilingLine(points int) []Point {
	line := make([]Point, points)
	for i := range line {
		t := s.Triple.T + (s.Critical.T-s.Triple.T)*float64(i)/float64(points-1)
		line[i] = Point{t, s.Boils(t)}
	}
	return line
}

// density is the density of a pressure between lo and hi: Newton's way, halving
// where that strays.
func (s *Substance) density(t, p, lo, hi, guess float64) float64 {
	tau, rt := s.Reduce.T/t, s.Gas*t
	rho := guess
	for range tries {
		d := rho / s.Reduce.Rho
		r := s.residual(d, tau)
		miss := rho*rt*(1+d*r.d) - p
		if miss > 0 {
			hi = rho
		} else {
			lo = rho
		}
		next := rho - miss/(rt*(1+2*d*r.d+d*d*r.dd))
		if !(next > lo && next < hi) {
			next = (lo + hi) / 2
		}
		done := math.Abs(next-rho) < settled*rho
		if rho = next; done {
			break
		}
	}
	return rho
}

// dense is a density, at or over from, whose pressure is over p.
func (s *Substance) dense(t, p, from float64) float64 {
	const grow = 1.05
	for s.pressure(t, from) <= p {
		from *= grow
	}
	return from
}

// pressure is the pressure at a density in mol/m³.
func (s *Substance) pressure(t, rho float64) float64 {
	d := rho / s.Reduce.Rho
	return rho * s.Gas * t * (1 + d*s.residual(d, s.Reduce.T/t).d)
}

// solve is the density at a temperature and a pressure on the side of the
// boiling line that the pressure lies on.
func (s *Substance) solve(t, p float64) float64 {
	const (
		hair = 1e-9 // of a density, so that its own pressure is inside
		thin = 2    // a cold vapour is never so much denser than an ideal gas
	)
	ideal := p / (s.Gas * t)
	if boils, l, v, ok := s.boiling(t); ok {
		if p < boils {
			return s.density(t, p, 0, v*(1+hair), min(ideal, v))
		}
		return s.density(t, p, l*(1-hair), s.dense(t, p, l), l)
	}
	return s.density(t, p, 0, s.dense(t, p, s.Reduce.Rho/thin), min(ideal, s.Reduce.Rho))
}
