// Package fluids works out a substance's phase and figures from its published
// equation of state: the Helmholtz energy as a function of temperature and
// density, from which every other figure follows (FR-060 to FR-066). It works in
// kelvin, pascals, moles and metres and answers by the kilogram.
package fluids

import (
	"math"

	"inkmatter/internal/domain/formula"
)

// Substance is a fluid as its papers give it.
type Substance struct {
	Key, Name, Formula string
	Listed             int    // its place among the substances as they are shown at first
	Paper              string // of the equation of state, by its authors and year
	Gas                float64
	Molar              float64 // kg/mol
	// Reduce is what the equation divides temperature and density by.
	Reduce   Reduce
	Critical Point
	Triple   Point // for helium-4 the lambda point, under which it is superfluid
	Range    Range
	// Superfluid is a fluid whose equation ends where it turns superfluid.
	Superfluid bool

	Powers []Power
	Bells  []Bell
	Dents  []Dent
	Nears  []Near
	Ideal  Ideal

	// Liquid and Vapour start the search for the boiling densities.
	Liquid, Vapour Guess
	Melts          []Melt
	// Frosts are the terms of ln(p/FrostFrom) T/Tt for the solid's vapour.
	Frosts     []Term
	FrostFrom  float64
	FrostRatio bool // the terms are powers of T over the triple point's, not of 1 less that

	// Viscosity and Conductivity are published apart from the equation of state;
	// Tension are the terms of the surface tension by 1 − T/TensionOver.
	Viscosity, Conductivity Flow
	Tension                 []Term
	TensionOver             float64
}

// Flow is an equation as a sum of parts: a thin gas's first. It has no parts
// where none is held.
type Flow struct {
	Paper string
	Parts []formula.Formula
}

// Reduce is a temperature with a density in mol/m³ and the pressure they have.
type Reduce struct{ T, Rho, P float64 }

// Point is a temperature with a pressure.
type Point struct{ T, P float64 }

// Range is what an equation covers, from its paper.
type Range struct{ Least, Most, Pressure float64 }

// Term is a factor with a power.
type Term struct{ N, T float64 }

// Power is one term N δ^D τ^T exp(−Fade δ^L − Cool τ).
type Power struct{ N, D, T, L, Fade, Cool float64 }

// Dent is one term N δ^D τ^T exp(Eta(δ−Eps)² + 1/(Beta(τ−Gamma)² + B)).
type Dent struct{ N, D, T, Eta, Eps, Beta, Gamma, B float64 }

// Bell is one term N δ^D τ^T exp(−Eta(δ−Eps)² − Beta(τ−Gamma)²).
type Bell struct{ N, D, T, Eta, Eps, Beta, Gamma float64 }

// Near is a term of water's equation that matters near its critical point; the
// letters are IAPWS-95's.
type Near struct{ N, SmallA, SmallB, Beta, A, B, C, D float64 }

// Ideal is the part of a gas whose molecules do not touch: Lead + Slope τ +
// LogTau ln τ, powers of τ and N ln(1 − exp(−T τ)) for each of Shakes.
type Ideal struct {
	Lead, Slope, LogTau float64
	Powers, Shakes      []Term
}

// Guess is a density over Rho: 1 + a sum of powers of 1 − T/Tc, else the
// exponential of one, times Tc/T where Tau is set.
type Guess struct {
	Rho      float64
	Terms    []Term
	Exp, Tau bool
}

// helmholtz is a reduced energy with its derivatives by density and by
// temperature.
type helmholtz struct{ f, d, dd, t, tt, dt float64 }

// residual is what the molecules' touching adds.
func (s *Substance) residual(delta, tau float64) (sum helmholtz) {
	ld, lt := math.Log(delta), math.Log(tau)
	for i := range s.Powers {
		e := &s.Powers[i]
		var dl float64
		if e.Fade > 0 {
			dl = e.Fade * math.Exp(e.L*ld)
		}
		d, b := e.D-e.L*dl, e.T-e.Cool*tau
		sum.add(e.N*math.Exp(e.D*ld+e.T*lt-dl-e.Cool*tau), d, d*(d-1)-e.L*e.L*dl, b, b*b-e.T, delta, tau)
	}
	for i := range s.Bells {
		e := &s.Bells[i]
		x, y := delta-e.Eps, tau-e.Gamma
		v := e.N * math.Exp(e.D*ld+e.T*lt-e.Eta*x*x-e.Beta*y*y)
		a, b := e.D-2*e.Eta*delta*x, e.T-2*e.Beta*tau*y
		sum.add(v, a, a*a-e.D-2*e.Eta*delta*delta, b, b*b-e.T-2*e.Beta*tau*tau, delta, tau)
	}
	for i := range s.Dents {
		e := &s.Dents[i]
		x, y := delta-e.Eps, tau-e.Gamma
		u := 1 / (e.Beta*y*y + e.B)
		v := e.N * math.Exp(e.D*ld+e.T*lt+e.Eta*x*x+u)
		slope := -2 * e.Beta * y * u * u // of u by τ
		a, b := e.D+2*e.Eta*delta*x, e.T+tau*slope
		bend := 2*slope*slope/u - 2*e.Beta*u*u
		sum.add(v, a, a*a-e.D+2*e.Eta*delta*delta, b, b*b-e.T+tau*tau*bend, delta, tau)
	}
	for i := range s.Nears {
		sum.near(&s.Nears[i], delta, tau)
	}
	return sum
}

// add takes a term's value v and its derivatives as multiples of it.
func (h *helmholtz) add(v, d, dd, t, tt, delta, tau float64) {
	h.f += v
	h.d += v * d / delta
	h.dd += v * dd / (delta * delta)
	h.t += v * t / tau
	h.tt += v * tt / (tau * tau)
	h.dt += v * d * t / (delta * tau)
}

// near adds a term as IAPWS-95 writes it. Its derivatives have no value at just
// the critical density, so it is taken a hair beside it there.
func (h *helmholtz) near(e *Near, delta, tau float64) {
	const hair = 1e-9
	x, y := delta-1, tau-1
	if math.Abs(x) < hair {
		x = hair
	}
	xx := x * x
	half := 1 / (2 * e.Beta)
	theta := -y + e.A*math.Pow(xx, half)
	big := theta*theta + e.B*math.Pow(xx, e.SmallA)
	xh := math.Pow(xx, half-1)
	bd := x * (e.A*theta*2/e.Beta*xh + 2*e.B*e.SmallA*math.Pow(xx, e.SmallA-1))
	bdd := bd/x + xx*(4*e.B*e.SmallA*(e.SmallA-1)*math.Pow(xx, e.SmallA-2)+2*e.A*e.A/(e.Beta*e.Beta)*xh*xh+e.A*theta*4/e.Beta*(half-1)*xh/xx)
	b := e.SmallB
	p0, p1 := math.Pow(big, b), math.Pow(big, b-1)
	p2 := p1 / big
	pd, pdd := b*p1*bd, b*(p1*bdd+(b-1)*p2*bd*bd)
	pt, ptt := -2*theta*b*p1, 2*b*p1+4*theta*theta*b*(b-1)*p2
	pdt := -e.A*b*2/e.Beta*p1*x*xh - 2*theta*b*(b-1)*p2*bd
	q := math.Exp(-e.C*xx - e.D*y*y)
	qd, qdd := -2*e.C*x*q, (2*e.C*xx-1)*2*e.C*q
	qt, qtt := -2*e.D*y*q, (2*e.D*y*y-1)*2*e.D*q
	qdt := 4 * e.C * e.D * x * y * q
	h.f += e.N * p0 * delta * q
	h.d += e.N * (p0*(q+delta*qd) + pd*delta*q)
	h.dd += e.N * (p0*(2*qd+delta*qdd) + 2*pd*(q+delta*qd) + pdd*delta*q)
	h.t += e.N * delta * (pt*q + p0*qt)
	h.tt += e.N * delta * (ptt*q + 2*pt*qt + p0*qtt)
	h.dt += e.N * (p0*(qt+delta*qdt) + delta*pd*qt + pt*(q+delta*qd) + pdt*delta*q)
}

// ideal is the ideal part with its derivatives by temperature.
func (s *Substance) ideal(delta, tau float64) (h helmholtz) {
	i := &s.Ideal
	h.f = math.Log(delta) + i.Lead + i.Slope*tau + i.LogTau*math.Log(tau)
	h.t = i.Slope + i.LogTau/tau
	h.tt = -i.LogTau / (tau * tau)
	for _, e := range i.Powers {
		v := e.N * math.Pow(tau, e.T)
		h.f += v
		h.t += v * e.T / tau
		h.tt += v * e.T * (e.T - 1) / (tau * tau)
	}
	for _, e := range i.Shakes {
		x := math.Exp(-e.T * tau)
		h.f += e.N * math.Log(1-x)
		h.t += e.N * e.T * x / (1 - x)
		h.tt -= e.N * e.T * e.T * x / ((1 - x) * (1 - x))
	}
	return h
}

// Properties are the figures of one phase by the kilogram: Pa, kg/m³, J/kg and
// J/(kg K); then the speed of sound in m/s, how much it grows for each kelvin and
// shrinks for each pascal as parts of itself; Z is its volume over an ideal gas's.
type Properties struct {
	P, Rho, H, S, Cv, Cp, U float64
	Sound, Grows, Shrinks   float64
	Z                       float64
}

// Volume is the volume of a kilogram.
func (p Properties) Volume() float64 { return 1 / p.Rho }

// at is every figure at a temperature and a density in mol/m³.
func (s *Substance) at(t, rho float64) Properties {
	delta, tau := rho/s.Reduce.Rho, s.Reduce.T/t
	r, o := s.residual(delta, tau), s.ideal(delta, tau)
	gas := s.Gas / s.Molar
	dr := delta * r.d
	cv := -tau * tau * (o.tt + r.tt)
	up := 1 + dr - delta*tau*r.dt
	stiff := 1 + 2*dr + delta*delta*r.dd
	cp, u := cv+up*up/stiff, tau*(o.t+r.t)
	return Properties{
		P: rho * s.Gas * t * (1 + dr), Rho: rho * s.Molar, H: gas * t * (1 + u + dr), U: gas * t * u,
		S: gas * (u - o.f - r.f), Cv: gas * cv, Cp: gas * cp, Z: 1 + dr,
		Sound: math.Sqrt(gas * t * stiff * cp / cv), Grows: up / (t * stiff), Shrinks: 1 / (rho * s.Gas * t * stiff),
	}
}
