package formula_test

import (
	"errors"
	"math"
	"testing"

	"inkmatter/internal/domain/formula"
)

var known = formula.Known{
	Value: func(name string) (float64, bool) { return 300, name == "T" },
	Of:    map[string]func(float64) float64{"twice": func(v float64) float64 { return 2 * v }},
}

func worked(t *testing.T, text string) float64 {
	t.Helper()
	f := formula.Formula{Text: text, Numbers: map[string]float64{"k": 4, "T_ref": 150}, Lists: map[string][]float64{"a": {1, 2, 3}, "p": {0, 1, 2}, "none": nil}}
	v, err := f.Work(known)
	if err != nil {
		t.Errorf("%q: %v", text, err)
	}
	return v
}

func TestAFormulaIsWorkedOut(t *testing.T) {
	for text, want := range map[string]float64{
		"1 + 2*3 - 8/4":                      5,
		"-3^2":                               -9,
		"2^-1":                               .5,
		"2^3^2":                              512,
		"(1 + 2)*3":                          9,
		"1.5e-3*2e3":                         3,
		"T/T_ref":                            2,
		"let x = T/100\nlet y = x + 1\ny*k":  16,
		"sum(i: a[i]*2^p[i])":                17,
		"sum(i: a[i]*sum(j: p[j])) + 1":      19,
		"sum(i: a[i]*i)":                     8,
		"twice(k) + sqrt(k)":                 10,
		"min(1, 2) + max(1, 2)":              3,
		"when(1, 5, 6) + when(0, 5, 6)":      11,
		"when(T - 1, 7, ln(0 - 1))":          7,
		"exp(ln(5)) + abs(-1) + sin(0)":      6,
		"4*atan(1) - pi + acos(1) + tan(0)":  0,
		"when(T_ref - T, 1, 2) + a[index]*0": 2,
	} {
		if text == "when(T_ref - T, 1, 2) + a[index]*0" {
			text = "let index = 2\n" + text
		}
		if got := worked(t, text); math.Abs(got-want) > 1e-12 {
			t.Errorf("%q is %v, want %v", text, got, want)
		}
	}
}

func TestAFormulaThatCannotBeReadIsRefused(t *testing.T) {
	for _, text := range []string{
		"", "1 +", "(1", "1 2", "let x 3", "nothing", "a[k]", "none[k]", "sum(i a[i])", "sum(i: none[i])", "sum(i: a[i]", "sin(1, 2)", "when(1)", "what(1)", "1..2", "3e", "*",
	} {
		f := formula.Formula{Text: text, Numbers: map[string]float64{"k": 4}, Lists: map[string][]float64{"a": {1}, "none": nil}}
		if v, err := f.Work(known); !errors.Is(err, formula.ErrFormula) || v != 0 {
			t.Errorf("%q: %v, %v", text, v, err)
		}
	}
}
