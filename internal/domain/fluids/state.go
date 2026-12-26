package fluids

import "math"

// Phase is how a substance is. Vapour is a gas that pressure alone would turn to
// liquid.
type Phase int

const (
	Solid Phase = iota
	Liquid
	Vapour
	Gas
	Supercritical
	PhaseCount
)

// Reason is why a state has no figures.
type Reason int

const (
	Held       Reason = iota // it has them
	Cold                     // under the least temperature of the equation
	Hot                      // over its most
	High                     // over its most pressure
	Frozen                   // solid, which the equation does not cover
	Impossible               // no such state: no pressure or volume at all
	Untold                   // by a border of the solid that is not held
)

// State is what is known of a substance under two conditions. A pressure,
// temperature or volume that cannot be told is 0. Phases holds one phase, two
// that stand together or none where the lines held do not reach; Of has the
// figures of each in turn unless Why says why not.
type State struct {
	T, P, V float64
	Phases  []Phase
	Of      []Properties
	// Vapour is the share that is vapour where Shared.
	Vapour float64
	Shared bool
	Why    Reason
}

// step is half of the last figure a temperature is shown to: a pressure nearer
// than that to a line lies on it.
const step = 0.0005

// on reports whether a pressure lies on a line at a temperature.
func on(t, p float64, line func(float64) float64) bool {
	return math.Abs(p-line(t)) <= math.Abs(line(t-step)-line(t))
}

// told reports whether what is held says how the substance is at a pressure under
// its triple point: where its solid turns to vapour is not needed over the triple
// point's own pressure as long as where it melts is held.
func (s *Substance) told(p float64) bool {
	return len(s.Frosts) > 0 || !s.Superfluid && len(s.Melts) > 0 && p > s.Triple.P
}

// phases are what stands at a temperature and a pressure.
func (s *Substance) phases(t, p float64) []Phase {
	if t < s.Triple.T && !s.told(p) {
		return nil
	}
	if t < s.Triple.T-step {
		if _, ok := s.Frost(t); ok && on(t, p, func(t float64) float64 { p, _ := s.Frost(t); return p }) {
			return []Phase{Solid, Vapour}
		}
	}
	for _, m := range s.Melts {
		if t-step >= m.From && t <= m.To && on(t, p, m.at) {
			return []Phase{Solid, Liquid}
		}
	}
	switch {
	case s.solid(t, p):
		return []Phase{Solid}
	case t < s.Critical.T && t >= s.Triple.T && on(t, p, s.Boils):
		return []Phase{Liquid, Vapour}
	case t >= s.Critical.T && p >= s.Critical.P:
		return []Phase{Supercritical}
	case t >= s.Critical.T:
		return []Phase{Gas}
	case t < s.Triple.T:
		if frost, _ := s.Frost(t); p > frost {
			return []Phase{Liquid}
		}
	case p > s.Boils(t):
		return []Phase{Liquid}
	}
	return []Phase{Vapour}
}

// outside is why the equation does not cover a temperature and a pressure.
func (s *Substance) outside(t, p float64) Reason {
	switch {
	case !(t > 0 && p >= 0):
		return Impossible
	case t < s.Range.Least:
		return Cold
	case t > s.Range.Most:
		return Hot
	case p > s.Range.Pressure:
		return High
	}
	return Held
}

// ByPressure is the state at a temperature and a pressure (FR-061). Where two
// phases stand together their shares cannot be told, so it has no volume
// (FR-064).
func (s *Substance) ByPressure(t, p float64) State {
	st := State{T: t, P: p, Why: s.outside(t, p)}
	if st.Why == Impossible || p == 0 {
		st.Why = Impossible
		return st
	}
	if st.Why == Hot || st.Why == High {
		return st
	}
	st.Phases = s.phases(t, p)
	switch {
	case len(st.Phases) > 0 && st.Phases[0] == Solid:
		st.Why = Frozen
	case len(st.Phases) == 0 && st.Why == Held:
		st.Why = Untold
	}
	if st.Why != Held {
		return st
	}
	if len(st.Phases) > 1 {
		if _, l, v, ok := s.boiling(t); ok {
			st.Of = []Properties{s.at(t, l), s.at(t, v)}
		}
		return st
	}
	st.Of = []Properties{s.at(t, s.solve(t, p))}
	st.V = st.Of[0].Volume()
	return st
}

// ByVolume is the state at a temperature and the volume of a kilogram, with the
// share that is vapour where two phases stand together (FR-062).
func (s *Substance) ByVolume(t, v float64) State {
	st := State{T: t, V: v}
	if st.Why = s.outside(t, 0); st.Why != Held || !(v > 0) {
		if !(v > 0) {
			st.Why = Impossible
		}
		return st
	}
	rho := 1 / (v * s.Molar)
	if t < s.Triple.T {
		if frost, ok := s.Frost(t); ok && rho <= s.solve(t, frost) {
			return s.found(st, rho)
		}
		if least, _, ok := s.melting(t); !ok || rho < s.solve(t, least) {
			if st.Why = Untold; len(s.Frosts) > 0 {
				st.Phases, st.Why = []Phase{Solid}, Frozen
			}
			return st
		}
	} else if p, l, g, ok := s.boiling(t); ok && rho < l && rho > g {
		st.P, st.Phases, st.Shared = p, []Phase{Liquid, Vapour}, true
		st.Of = []Properties{s.at(t, l), s.at(t, g)}
		dense, thin := st.Of[0].Volume(), st.Of[1].Volume()
		st.Vapour = (v - dense) / (thin - dense)
		return st
	}
	top, why := s.Range.Pressure, High
	if _, most, ok := s.melting(t); ok && most < top {
		top, why = most, Frozen
	}
	if rho > s.solve(t, top) {
		st.Why = why
		if why == Frozen {
			st.Phases = []Phase{Solid}
		}
		return st
	}
	return s.found(st, rho)
}

// found fills in a state of one phase from its density.
func (s *Substance) found(st State, rho float64) State {
	of := s.at(st.T, rho)
	st.P, st.Of = of.P, []Properties{of}
	// On the edge of the boiling line itself it is the one phase or the other.
	if st.Phases = s.phases(st.T, of.P); len(st.Phases) > 1 || st.Phases[0] == Solid {
		st.Phases = []Phase{Liquid}
		if of.Rho < s.Reduce.Rho*s.Molar {
			st.Phases = []Phase{Vapour}
		}
	}
	return st
}

// ByBoth is the state at a pressure and the volume of a kilogram (FR-063). Where
// two temperatures have them, as with water near 4 °C, it is the warmer.
func (s *Substance) ByBoth(p, v float64) State {
	st := State{P: p, V: v}
	if !(p > 0 && v > 0) {
		st.Why = Impossible
		return st
	}
	if p > s.Range.Pressure {
		st.Why = High
		return st
	}
	volume := func(t float64) float64 { return 1 / (s.solve(t, p) * s.Molar) }
	hot, cold := s.Range.Most, s.Freezes(p)
	if boils, ok := s.BoilsAt(p); ok {
		if _, l, g, ok := s.boiling(boils); ok {
			switch rho := 1 / (v * s.Molar); {
			case rho >= l:
				hot = boils - step
			case rho <= g:
				cold = boils + step
			default:
				st = s.ByVolume(boils, v)
				st.P = p
				return st
			}
		}
	}
	const steps = 64
	if volume(hot) < v {
		st.Why = Hot
		if hot < s.Range.Most { // between the last liquid and the boiling itself
			return s.ByVolume(hot, v)
		}
		return st
	}
	for i := range steps {
		next := hot - (hot-cold)/float64(steps-i)
		if volume(next) <= v {
			t := halve(next, hot, func(t float64) bool { return volume(t) < v })
			st = s.ByVolume(t, v)
			st.P = p
			return st
		}
		hot = next
	}
	if cold > s.Range.Least {
		st.Phases, st.Why = []Phase{Solid}, Frozen
		return st
	}
	st.Why = Cold
	return st
}
