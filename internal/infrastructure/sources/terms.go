package sources

import (
	"fmt"
	"math"

	"inkmatter/internal/domain/fluids"
)

// residual takes in what a term of the file adds where molecules touch.
func residual(s *fluids.Substance, t term) error {
	if len(t.of("n")) == 0 {
		return fmt.Errorf("%w: %s with no terms", ErrFluid, t.kind())
	}
	for i, n := range t.of("n") {
		of := func(name string) float64 { return t.of(name).at(i) }
		switch t.kind() {
		case "ResidualHelmholtzPower":
			e := fluids.Power{N: n, D: of("d"), T: of("t"), L: of("l")}
			if e.L > 0 {
				e.Fade = 1
			}
			s.Powers = append(s.Powers, e)
		case "ResidualHelmholtzExponential":
			s.Powers = append(s.Powers, fluids.Power{N: n, D: of("d"), T: of("t"), L: of("l"), Fade: of("g")})
		case "ResidualHelmholtzDoubleExponential":
			if of("lt") != 1 {
				return fmt.Errorf("%w: a temperature to a power within %s", ErrFluid, t.kind())
			}
			s.Powers = append(s.Powers, fluids.Power{N: n, D: of("d"), T: of("t"), L: of("ld"), Fade: of("gd"), Cool: of("gt")})
		case "ResidualHelmholtzGaoB":
			s.Dents = append(s.Dents, fluids.Dent{N: n, D: of("d"), T: of("t"), Eta: of("eta"), Eps: of("epsilon"), Beta: of("beta"), Gamma: of("gamma"), B: of("b")})
		case "ResidualHelmholtzGaussian":
			s.Bells = append(s.Bells, fluids.Bell{N: n, D: of("d"), T: of("t"), Eta: of("eta"), Eps: of("epsilon"), Beta: of("beta"), Gamma: of("gamma")})
		case "ResidualHelmholtzNonAnalytic":
			s.Nears = append(s.Nears, fluids.Near{N: n, SmallA: of("a"), SmallB: of("b"), Beta: of("beta"), A: of("A"), B: of("B"), C: of("C"), D: of("D")})
		default:
			return fmt.Errorf("%w: %s", ErrFluid, t.kind())
		}
	}
	return nil
}

// ideal takes in what one adds of the gas whose molecules do not.
func ideal(to *fluids.Ideal, t term) error {
	switch t.kind() {
	case "IdealGasHelmholtzLead", "IdealGasHelmholtzEnthalpyEntropyOffset":
		to.Lead += t.of("a1").at(0)
		to.Slope += t.of("a2").at(0)
	case "IdealGasHelmholtzLogTau":
		to.LogTau += t.of("a").at(0)
	case "IdealGasHelmholtzPower":
		to.Powers = append(to.Powers, paired(t.of("n"), t.of("t"))...)
	case "IdealGasHelmholtzPlanckEinstein":
		to.Shakes = append(to.Shakes, paired(t.of("n"), t.of("t"))...)
	case "IdealGasHelmholtzPlanckEinsteinFunctionT":
		warm := t.of("v")
		for i := range warm {
			warm[i] /= t.of("Tcrit").at(0)
		}
		to.Shakes = append(to.Shakes, paired(t.of("n"), warm)...)
	case "IdealGasHelmholtzPlanckEinsteinGeneralized":
		if t.of("c").at(0) != 1 || t.of("d").at(0) != -1 {
			return fmt.Errorf("%w: %s of another shape", ErrFluid, t.kind())
		}
		warm := t.of("t")
		for i := range warm {
			warm[i] = -warm[i]
		}
		to.Shakes = append(to.Shakes, paired(t.of("n"), warm)...)
	case "IdealGasHelmholtzCP0PolyT":
		// A heat capacity that stays the same, counted from T0.
		if len(t.of("t")) != 1 || t.of("t").at(0) != 0 {
			return fmt.Errorf("%w: %s of another shape", ErrFluid, t.kind())
		}
		c, start := t.of("c").at(0), t.of("Tc").at(0)/t.of("T0").at(0)
		to.Lead += c * (1 - math.Log(start))
		to.Slope -= c / start
		to.LogTau += c
	default:
		return fmt.Errorf("%w: %s", ErrFluid, t.kind())
	}
	return nil
}
