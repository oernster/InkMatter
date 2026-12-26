package fluids

import (
	"math"

	"inkmatter/internal/domain/formula"
)

// Flowing is how a phase flows and conducts heat, in Pa s and W/(m K), each 0 where
// no equation is held.
type Flowing struct{ Viscosity, Conductivity float64 }

// Prandtl is how fast its movement spreads beside its heat; 0 where it cannot be
// told.
func (f Flowing) Prandtl(of Properties) float64 {
	if f.Conductivity == 0 {
		return 0
	}
	return of.Cp * f.Viscosity / f.Conductivity
}

// Flows works out how a phase flows at a temperature (FR-209).
func (s *Substance) Flows(t float64, of Properties) (f Flowing, err error) {
	at := map[string]float64{"T": t, "R": s.Gas, "M": s.Molar, "Cp": of.Cp, "Cv": of.Cv, "Dmass": of.Rho, "Preduce": s.Reduce.P, "Rhoreduce": s.Reduce.Rho}
	known := formula.Known{
		Value: func(name string) (float64, bool) {
			if v, ok := at[name]; ok {
				return v, true
			}
			work, ok := asked[name]
			if !ok {
				return 0, false
			}
			at[name] = work(s, t, of.Rho/s.Molar)
			return at[name], true
		},
		Of: map[string]func(float64) float64{"slope": func(t float64) float64 { return s.slope(t, of.Rho/s.Molar) }},
	}
	total := func(of Flow, first func(float64)) (sum float64) {
		for i, p := range of.Parts {
			v, wrong := p.Work(known)
			if wrong != nil {
				err = wrong
				return 0
			}
			if i == 0 {
				first(v)
			}
			sum += v
		}
		return sum
	}
	f.Viscosity = total(s.Viscosity, func(thin float64) { at["eta0"] = thin })
	at["eta"] = f.Viscosity
	f.Conductivity = total(s.Conductivity, func(float64) {})
	return f, err
}

// slope is how the pressure rises with the density in mol/m³ at a temperature.
func (s *Substance) slope(t, rho float64) float64 {
	d := rho / s.Reduce.Rho
	r := s.residual(d, s.Reduce.T/t)
	return s.Gas * t * (1 + 2*d*r.d + d*d*r.dd)
}

// asked are the figures of the equation of state that some equations of flow go
// by, worked out at a temperature and a density in mol/m³ when one asks.
var asked = map[string]func(s *Substance, t, rho float64) float64{
	"Dmolar": func(_ *Substance, _, rho float64) float64 { return rho },
	"delta":  func(s *Substance, _, rho float64) float64 { return rho / s.Reduce.Rho },
	"tau":    func(s *Substance, t, _ float64) float64 { return s.Reduce.T / t },
	"ArD":    func(s *Substance, t, rho float64) float64 { d, r := s.touch(t, rho); return d * r.d },
	"ArDD":   func(s *Substance, t, rho float64) float64 { d, r := s.touch(t, rho); return d * d * r.dd },
	"ArDT":   func(s *Substance, t, rho float64) float64 { d, r := s.touch(t, rho); return d * s.Reduce.T / t * r.dt },
	"DpDT": func(s *Substance, t, rho float64) float64 {
		d, r := s.touch(t, rho)
		return rho * s.Gas * (1 + d*r.d - d*s.Reduce.T/t*r.dt)
	},
	"Smolar_residual": func(s *Substance, t, rho float64) float64 {
		_, r := s.touch(t, rho)
		return s.Gas * (s.Reduce.T/t*r.t - r.f)
	},
	"Ideal2":  func(s *Substance, t, _ float64) float64 { tau := s.Reduce.T / t; return tau * tau * s.ideal(1, tau).tt },
	"Bvirial": func(s *Substance, t, _ float64) float64 { return s.residual(thinnest, s.Reduce.T/t).d / s.Reduce.Rho },
	"dBvirial_dT": func(s *Substance, t, _ float64) float64 {
		return -s.residual(thinnest, s.Reduce.T/t).dt * s.Reduce.T / (t * t * s.Reduce.Rho)
	},
	"RhoVapour": func(s *Substance, t, _ float64) float64 { _, _, v, _ := s.boiling(t); return v },
}

// thinnest is a density over the reducing one at which pairs alone touch.
const thinnest = 1e-10

func (s *Substance) touch(t, rho float64) (delta float64, r helmholtz) {
	delta = rho / s.Reduce.Rho
	return delta, s.residual(delta, s.Reduce.T/t)
}

// Surface is the tension of the liquid's surface beside its own vapour in N/m; 0
// where there is no such surface or none is held.
func (s *Substance) Surface(t float64) (sum float64) {
	if t < s.Triple.T || t >= s.Critical.T {
		return 0
	}
	for _, e := range s.Tension {
		sum += e.N * math.Pow(1-t/s.TensionOver, e.T)
	}
	return sum
}

// Latent is the heat that boils a kilogram at a pressure, in J; 0 where it does not
// boil or the two are too alike to be told apart.
func (s *Substance) Latent(p float64) float64 {
	t, ok := s.BoilsAt(p)
	if !ok {
		return 0
	}
	_, l, v, _ := s.boiling(t)
	if l == 0 {
		return 0
	}
	return s.at(t, v).H - s.at(t, l).H
}
