package fluids

import "math"

// Melt is part of a melting line: Base plus a sum of N times a power of T over
// Over; else of that less 1 where Gap is set.
type Melt struct {
	From, To   float64
	Over, Base float64
	Terms      []Term
	Gap        bool
}

func (m Melt) at(t float64) float64 {
	r := t / m.Over
	if m.Gap {
		r--
	}
	p := m.Base
	for _, e := range m.Terms {
		p += e.N * math.Pow(r, e.T)
	}
	return p
}

// melting are the least and the most pressure of the melting line at a
// temperature: water's bends back, so that two sorts of ice border the liquid
// there. False where the line does not reach.
func (s *Substance) melting(t float64) (least, most float64, ok bool) {
	least = math.Inf(1)
	for _, m := range s.Melts {
		if t >= m.From && t <= m.To {
			p := m.at(t)
			least, most, ok = min(least, p), max(most, p), true
		}
	}
	return least, most, ok
}

// MeltingLine is the line from the triple point up to a temperature, with so many
// points for each of its parts.
func (s *Substance) MeltingLine(each int, hottest float64) (line []Point) {
	for _, m := range s.Melts {
		if m.From >= hottest {
			continue
		}
		// The first ice's melting point falls as the pressure rises.
		from, to := m.From, min(m.To, hottest)
		if m.at(from) > m.at(to) {
			from, to = to, from
		}
		for i := range each {
			t := from + (to-from)*float64(i)/float64(each-1)
			line = append(line, Point{t, m.at(t)})
		}
	}
	return line
}

// Frost is the pressure at which the solid turns to vapour; false where no such
// line is held.
func (s *Substance) Frost(t float64) (p float64, ok bool) {
	if len(s.Frosts) == 0 || t > s.Triple.T || t <= 0 {
		return 0, false
	}
	r := t / s.Triple.T
	x := 1 - r
	if s.FrostRatio {
		x = r
	}
	sum := 0.0
	for _, e := range s.Frosts {
		sum += e.N * math.Pow(x, e.T)
	}
	return s.FrostFrom * math.Exp(sum/r), true
}

// solid reports whether a temperature and a pressure belong to a solid.
func (s *Substance) solid(t, p float64) bool {
	least, most, melts := s.melting(t)
	if t >= s.Triple.T {
		return melts && p > most
	}
	if frost, ok := s.Frost(t); ok && p <= frost {
		return false
	}
	return !melts || p < least || p > most
}

// Freezes is the lowest temperature the equation covers at a pressure: where the
// solid ends, else where its range starts.
func (s *Substance) Freezes(p float64) float64 {
	if !s.solid(s.Range.Least, p) {
		return s.Range.Least
	}
	return halve(s.Range.Least, s.Range.Most, func(t float64) bool { return s.solid(t, p) })
}

// halve is where below stops being true between hi and lo, where it is.
func halve(lo, hi float64, below func(float64) bool) float64 {
	const times = 50 // beyond what a float64 tells apart
	for range times {
		if mid := (lo + hi) / 2; below(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}
