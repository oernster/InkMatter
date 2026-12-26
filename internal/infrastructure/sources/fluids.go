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
		Most   float64 `json:"T_max"`
		High   float64 `json:"p_max"`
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
		Surface struct {
			A, N numbers
			Over float64 `json:"Tc"`
		} `json:"surface_tension"`
	}
	Transport struct{ Viscosity, Conductivity oneOf }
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
func ReadFluid(of Fluid, body []byte, written Formulas) (fluids.Substance, error) {
	var in coolprop
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&in); err != nil {
		return fluids.Substance{}, err
	}
	if len(in.EOS) == 0 {
		return fluids.Substance{}, fmt.Errorf("%w: no equation", ErrFluid)
	}
	eos, states, near := in.EOS[0], in.States, in.Ancillaries
	s := fluids.Substance{
		Key: of.File, Listed: of.Listed, Name: of.Name, Formula: of.Formula, Paper: of.Paper, Range: of.Range, Superfluid: of.Superfluid,
		Frosts: of.Frosts, FrostFrom: of.FrostFrom, FrostRatio: of.FrostRatio, Gas: eos.Gas, Molar: eos.Molar,
		Reduce:   fluids.Reduce{T: eos.States.Reducing.T, Rho: eos.States.Reducing.Rhomolar, P: eos.States.Reducing.P},
		Critical: fluids.Point{T: states.Critical.T, P: states.Critical.P}, Triple: fluids.Point{T: states.Triple.T, P: states.Triple.P},
		Liquid: near.RhoL.read(), Vapour: near.RhoV.read(),
		Tension: paired(near.Surface.A, near.Surface.N), TensionOver: near.Surface.Over,
	}
	if of.Range == (fluids.Range{}) {
		s.Range = fluids.Range{Least: s.Triple.T, Most: eos.Most, Pressure: eos.High}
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
		if of.NoMelting {
			break
		}
		if p, ok := of.Meets[m.Base]; ok {
			m.Base = p
		}
		one, err := m.read(near.Melting.Type)
		if err != nil {
			return s, err
		}
		s.Melts = append(s.Melts, one)
	}
	var err error
	if s.Viscosity, err = in.Transport.Viscosity.read("viscosity", s.Reduce, written); err != nil {
		return s, err
	}
	s.Conductivity, err = in.Transport.Conductivity.read("conductivity", s.Reduce, written)
	return s, err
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

// read is part of a melting line as a sum. The file writes 1 + Σ a(rᵗ − 1), 1 +
// Σ a(r − 1)ᵗ; for one of Simon's, p₀ + a(rᶜ − 1) about a temperature and the
// paper's own p₀ + a Tᶜ about 1 K. Only so does each start at its triple point.
func (m melting) read(kind string) (fluids.Melt, error) {
	out := fluids.Melt{From: min(m.From, m.To), To: max(m.From, m.To), Over: m.Over, Base: m.Base}
	switch kind {
	case "Simon":
		out.Terms = []fluids.Term{{N: m.A.at(0), T: m.C}}
		if m.Over != 1 {
			out.Base -= m.A.at(0)
		}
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
func ReadFluids(ctx context.Context, sums map[string]string, written Formulas) (all []fluids.Substance, err error) {
	for _, f := range Fluids {
		name := f.File + ".json"
		body, err := pinned.Source{Name: name, Address: coolpropFiles + name}.Read(ctx, "")
		if err == nil {
			err = pinned.Check(name, sums[f.File], body)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		one, err := ReadFluid(f, body, written)
		if err == nil {
			err = flowing(&one)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		all = append(all, one)
	}
	return all, nil
}
