package fluids

import "math"

// Figure is one of a state's figures.
type Figure int

const (
	Density Figure = iota
	Volume
	Enthalpy
	Entropy
	Cp
	Cv
	FigureCount
)

// Of is a figure among a phase's.
func (f Figure) Of(p Properties) float64 {
	return [FigureCount]float64{p.Rho, p.Volume(), p.H, p.S, p.Cp, p.Cv}[f]
}

// Stop is a temperature with a phase's figures there.
type Stop struct {
	T  float64
	Of Properties
}

// Heated is a substance warmed at one pressure: a line for each phase, broken
// where one turns to the other (FR-066). Boils is where, 0 for nowhere.
type Heated struct {
	Boils float64
	Lines [][]Stop
}

// Heat warms the substance at a pressure from where it melts, else from from, to to
// with so many points in all. There is none at a pressure the equation does not
// cover or where it is solid throughout.
func (s *Substance) Heat(p, from, to float64, points int) (h Heated) {
	if s.outside(s.Range.Least, p) != Held || p == 0 {
		return h
	}
	from, to = max(from, s.Freezes(p)), min(to, s.Range.Most)
	line := func(from, to float64) (stops []Stop) {
		if from >= to {
			return nil
		}
		for i := range points {
			t := from + (to-from)*float64(i)/float64(points-1)
			stops = append(stops, Stop{t, s.at(t, s.solve(t, p))})
		}
		return stops
	}
	boils, _ := s.BoilsAt(p)
	_, l, g, ok := s.boiling(boils)
	if !ok || boils == 0 || boils <= from || boils >= to {
		if one := line(from, to); one != nil {
			h.Lines = [][]Stop{one}
		}
		return h
	}
	h.Boils = boils
	h.Lines = [][]Stop{
		append(line(from, boils-step), Stop{boils, s.at(boils, l)}),
		append([]Stop{{boils, s.at(boils, g)}}, line(boils+step, to)...),
	}
	return h
}

// Bulk is a volume of a kilogram with a pressure.
type Bulk struct{ V, P float64 }

// Squeezed is a substance pressed at one temperature: its pressure by volume.
// Flat are the last liquid and the first vapour, between which the pressure stays
// as it is; both are 0 where the two cannot be told apart.
type Squeezed struct {
	Flat  [2]Bulk
	Lines [][]Bulk
}

// Squeeze presses the substance at a temperature from a volume down to another
// with so many points in all, evenly spaced as the volume is multiplied. It ends
// where the substance freezes or the equation does.
func (s *Substance) Squeeze(t, from, to float64, points int) (q Squeezed) {
	if s.outside(t, 0) != Held || t < s.Triple.T {
		return q
	}
	_, l, g, ok := s.boiling(t)
	if ok {
		dense, thin := s.at(t, l), s.at(t, g)
		q.Flat = [2]Bulk{{dense.Volume(), dense.P}, {thin.Volume(), thin.P}}
	}
	top := s.Range.Pressure
	if _, most, ok := s.melting(t); ok {
		top = min(top, most)
	}
	least := 1 / (s.solve(t, top) * s.Molar)
	line := func(a, b float64) (out []Bulk) {
		a = max(a, least)
		if a >= b {
			return nil
		}
		for i := range points {
			v := a * math.Pow(b/a, float64(i)/float64(points-1))
			out = append(out, Bulk{v, s.pressure(t, 1/(v*s.Molar))})
		}
		return out
	}
	if !ok {
		q.Lines = [][]Bulk{line(from, to)}
		return q
	}
	q.Lines = [][]Bulk{line(from, q.Flat[0].V), line(q.Flat[1].V, to)}
	return q
}

// Dome is where liquid and vapour stand together, by volume: the boiling liquid
// up to the critical point, then the vapour down.
func (s *Substance) Dome(points int) (line []Bulk) {
	var right []Bulk
	for i := range points {
		t := min(near*s.Critical.T, s.Triple.T+(near*s.Critical.T-s.Triple.T)*float64(i)/float64(points-1))
		p, l, g, _ := s.boiling(t)
		line, right = append(line, Bulk{1 / (l * s.Molar), p}), append(right, Bulk{1 / (g * s.Molar), p})
	}
	for i := range right {
		line = append(line, right[len(right)-1-i])
	}
	return line
}
