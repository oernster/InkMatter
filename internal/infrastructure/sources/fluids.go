package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"remarkablepro-common/infrastructure/pinned"

	"inkmatter/internal/domain/fluids"
)

// ErrFluid is a fluid's file that says something this does not know.
var ErrFluid = errors.New("a fluid file with something new in it")

// Fluid is what a fluid's file does not say: its paper, the range that paper
// gives its equation and the line along which its solid turns to vapour.
type Fluid struct {
	File, Name, Formula, Paper string
	Range                      fluids.Range
	Superfluid                 bool
	Frosts                     []fluids.Term
	FrostFrom                  float64
	FrostRatio                 bool
	// OwnZero leaves out what the file adds to move the zero of enthalpy and
	// entropy from where the paper has it, so that both agree with its tables.
	OwnZero bool
	// Meets puts right a pressure at which parts of the melting line meet: the
	// paper's by the file's.
	Meets map[float64]float64
}

// Fluids are the substances in the order they are shown. The ranges are those of
// the papers named; the lines of frost are Lemmon's for nitrogen (1999) and
// oxygen (2003), Tegeler, Span and Wagner's for argon (1999), Span and Wagner's
// for carbon dioxide (1996) and the IAPWS's for water (R14-08, 2011, equation 6).
var Fluids = []Fluid{
	{
		File: "Water", Name: "Water", Formula: "H₂O", Paper: "Wagner and Pruß, 2002", Range: fluids.Range{Least: 251.165, Most: 1273, Pressure: 1e9},
		Frosts: []fluids.Term{{N: -21.2144006, T: 0.00333333333}, {N: 27.3203819, T: 1.20666667}, {N: -6.10598130, T: 1.70333333}}, FrostFrom: 611.657, FrostRatio: true,
		// Two figures of the file are the wrong way round: R14-08 has 632.4 MPa,
		// which its check value at 320 K needs.
		Meets: map[float64]float64{623.4e6: 632.4e6},
	},
	{
		File: "Nitrogen", Name: "Nitrogen", Formula: "N₂", Paper: "Span and others, 2000", Range: fluids.Range{Least: 63.151, Most: 1000, Pressure: 2.2e9},
		Frosts: []fluids.Term{{N: -13.088692, T: 1}}, FrostFrom: 12523,
	},
	{
		File: "Oxygen", Name: "Oxygen", Formula: "O₂", Paper: "Schmidt and Wagner, 1985", Range: fluids.Range{Least: 54.361, Most: 300, Pressure: 8e7},
		Frosts: []fluids.Term{{N: -20.714, T: 1.06}}, FrostFrom: 146.28,
	},
	{
		File: "Argon", Name: "Argon", Formula: "Ar", Paper: "Tegeler, Span and Wagner, 1999", Range: fluids.Range{Least: 83.8058, Most: 700, Pressure: 1e9},
		Frosts: []fluids.Term{{N: -11.391604, T: 1}, {N: -0.39513431, T: 2.7}}, FrostFrom: 68891, OwnZero: true,
	},
	{
		File: "CarbonDioxide", Name: "Carbon dioxide", Formula: "CO₂", Paper: "Span and Wagner, 1996", Range: fluids.Range{Least: 216.592, Most: 1100, Pressure: 8e8},
		Frosts: []fluids.Term{{N: -14.740846, T: 1}, {N: 2.4327015, T: 1.9}, {N: -5.3061778, T: 2.9}}, FrostFrom: 517950, OwnZero: true,
	},
	{
		File: "Helium", Name: "Helium-4", Formula: "He", Paper: "Ortiz Vega and others, 2023", Range: fluids.Range{Least: 2.1768, Most: 1500, Pressure: 2e9},
		Superfluid: true,
	},
}

// numbers takes one number as a list of one.
type numbers []float64

func (l *numbers) UnmarshalJSON(b []byte) error {
	if b[0] == '[' {
		return json.Unmarshal(b, (*[]float64)(l))
	}
	var one float64
	err := json.Unmarshal(b, &one)
	*l = numbers{one}
	return err
}

// at is the i-th number; the last where one stands for all, 0 for none.
func (l numbers) at(i int) float64 {
	if len(l) == 0 {
		return 0
	}
	return l[min(i, len(l)-1)]
}

// term is part of an equation, its numbers by the names the file gives them. The
// file uses A and a for different things, which a struct cannot tell apart.
type term map[string]json.RawMessage

func (t term) of(name string) (l numbers) {
	if raw, ok := t[name]; ok && json.Unmarshal(raw, &l) != nil {
		return nil
	}
	return l
}

func (t term) kind() (s string) {
	_ = json.Unmarshal(t["type"], &s) // one that is no word matches no kind
	return s
}

type conditions struct {
	T        float64
	P        float64 `json:"p"`
	Rhomolar float64
}

type coolprop struct {
	EOS []struct {
		Gas    float64 `json:"gas_constant"`
		Molar  float64 `json:"molar_mass"`
		Alphar []term
		Alpha0 []term
		States struct{ Reducing conditions }
	}
	States struct {
		Critical conditions
		Triple   conditions `json:"triple_liquid"`
	}
	Ancillaries struct {
		RhoL    guess `json:"rhoL"`
		RhoV    guess `json:"rhoV"`
		Melting struct {
			Type  string
			Parts []melting
		} `json:"melting_line"`
	}
}

type guess struct {
	N, T []float64
	Rho  float64 `json:"reducing_value"`
	Type string
	Tau  bool `json:"using_tau_r"`
}

type melting struct {
	Over float64 `json:"T_0"`
	From float64 `json:"T_min"`
	To   float64 `json:"T_max"`
	Base float64 `json:"p_0"`
	A    numbers
	T    numbers
	C    float64
}

// ReadFluid is a substance from CoolProp's file of it.
func ReadFluid(of Fluid, body []byte) (fluids.Substance, error) {
	var in coolprop
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&in); err != nil {
		return fluids.Substance{}, err
	}
	if len(in.EOS) == 0 {
		return fluids.Substance{}, fmt.Errorf("%w: no equation", ErrFluid)
	}
	eos, states, near := in.EOS[0], in.States, in.Ancillaries
	s := fluids.Substance{
		Key: of.File, Name: of.Name, Formula: of.Formula, Paper: of.Paper, Range: of.Range, Superfluid: of.Superfluid,
		Frosts: of.Frosts, FrostFrom: of.FrostFrom, FrostRatio: of.FrostRatio, Gas: eos.Gas, Molar: eos.Molar,
		Reduce:   fluids.Reduce{T: eos.States.Reducing.T, Rho: eos.States.Reducing.Rhomolar},
		Critical: fluids.Point{T: states.Critical.T, P: states.Critical.P}, Triple: fluids.Point{T: states.Triple.T, P: states.Triple.P},
		Liquid: near.RhoL.read(), Vapour: near.RhoV.read(),
	}
	for _, t := range eos.Alphar {
		if err := residual(&s, t); err != nil {
			return s, err
		}
	}
	for _, t := range eos.Alpha0 {
		if of.OwnZero && t.kind() == "IdealGasHelmholtzEnthalpyEntropyOffset" {
			continue
		}
		if err := ideal(&s.Ideal, t); err != nil {
			return s, err
		}
	}
	for _, m := range near.Melting.Parts {
		if p, ok := of.Meets[m.Base]; ok {
			m.Base = p
		}
		one, err := m.read(near.Melting.Type)
		if err != nil {
			return s, err
		}
		s.Melts = append(s.Melts, one)
	}
	return s, nil
}

func (g guess) read() fluids.Guess {
	return fluids.Guess{Rho: g.Rho, Terms: paired(g.N, g.T), Exp: g.Type != "rhoLnoexp", Tau: g.Tau}
}

func paired(n, t numbers) (out []fluids.Term) {
	for i := range n {
		out = append(out, fluids.Term{N: n[i], T: t.at(i)})
	}
	return out
}

func residual(s *fluids.Substance, t term) error {
	if len(t.of("n")) == 0 {
		return fmt.Errorf("%w: %s with no terms", ErrFluid, t.kind())
	}
	for i, n := range t.of("n") {
		of := func(name string) float64 { return t.of(name).at(i) }
		switch t.kind() {
		case "ResidualHelmholtzPower":
			s.Powers = append(s.Powers, fluids.Power{N: n, D: of("d"), T: of("t"), L: of("l")})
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
	default:
		return fmt.Errorf("%w: %s", ErrFluid, t.kind())
	}
	return nil
}

// read is part of a melting line as a sum. The file writes 1 + Σ a(rᵗ − 1), 1 +
// Σ a(r − 1)ᵗ; for one of Simon's, p₀ + a rᶜ.
func (m melting) read(kind string) (fluids.Melt, error) {
	out := fluids.Melt{From: min(m.From, m.To), To: max(m.From, m.To), Over: m.Over, Base: m.Base}
	switch kind {
	case "Simon":
		out.Terms = []fluids.Term{{N: m.A.at(0), T: m.C}}
		return out, nil
	case "polynomial_in_Theta":
		out.Gap = true
	case "polynomial_in_Tr":
		for _, a := range m.A {
			out.Base -= a * m.Base
		}
	default:
		return out, fmt.Errorf("%w: a melting line of %s", ErrFluid, kind)
	}
	for _, e := range paired(m.A, m.T) {
		out.Terms = append(out.Terms, fluids.Term{N: e.N * m.Base, T: e.T})
	}
	if math.IsNaN(out.Base) {
		return out, fmt.Errorf("%w: a melting line with no pressure", ErrFluid)
	}
	return out, nil
}

// coolpropFiles is where the files are, at the release they are taken from.
const coolpropFiles = "https://raw.githubusercontent.com/CoolProp/CoolProp/v8.1.0/dev/fluids/"

// ReadFluids are the substances from their files, each held to its SHA-256.
func ReadFluids(ctx context.Context, sums map[string]string) (all []fluids.Substance, err error) {
	for _, f := range Fluids {
		name := f.File + ".json"
		body, err := pinned.Source{Name: name, Address: coolpropFiles + name}.Read(ctx, "")
		if err == nil {
			err = pinned.Check(name, sums[f.File], body)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		one, err := ReadFluid(f, body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		all = append(all, one)
	}
	return all, nil
}
