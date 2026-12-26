// Package formula works out equations written as text, so that a paper's equation
// stays data. A formula is lines of `let name = …` with its value on the last: +, −,
// ×, /, ^, brackets, the functions below, list[i] and sum(i: …) over the lists named
// inside.
package formula

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ErrFormula is a formula that cannot be read.
var ErrFormula = errors.New("a formula that cannot be read")

// Formula is an equation with the numbers and the lists it names.
type Formula struct {
	Text    string
	Numbers map[string]float64
	Lists   map[string][]float64
}

// Known is what a formula may ask for by name beside its own numbers.
type Known struct {
	Value func(name string) (float64, bool)
	Of    map[string]func(float64) float64
}

// plain are the functions of one number.
var plain = map[string]func(float64) float64{
	"ln": math.Log, "exp": math.Exp, "sqrt": math.Sqrt, "abs": math.Abs, "sin": math.Sin, "tan": math.Tan, "atan": math.Atan, "acos": math.Acos,
}

type reader struct {
	of    Formula
	known Known
	own   map[string]float64
	text  string
	at    int
	long  int // of the longest list the innermost sum has met
	err   error
}

// Work is a formula's value.
func (f Formula) Work(known Known) (v float64, err error) {
	r := &reader{of: f, known: known, own: map[string]float64{"pi": math.Pi}}
	for line := range strings.SplitSeq(f.Text, "\n") {
		r.text, r.at = line, 0
		name := ""
		if rest, ok := strings.CutPrefix(line, "let "); ok {
			r.text = rest
			name = r.name()
			r.expect('=')
		}
		v = r.sum()
		if r.peek() != 0 {
			r.fail("something over")
		}
		if r.err != nil {
			return 0, r.err
		}
		if name != "" {
			r.own[name] = v
		}
	}
	return v, nil
}

// fail keeps the first thing wrong and reads no further.
func (r *reader) fail(what string) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: %s at %d of %q", ErrFormula, what, r.at, r.text)
	}
	r.at = len(r.text)
}

// peek is the next character that is no space, 0 at the end.
func (r *reader) peek() byte {
	for r.at < len(r.text) && r.text[r.at] == ' ' {
		r.at++
	}
	if r.at == len(r.text) {
		return 0
	}
	return r.text[r.at]
}

func (r *reader) take(c byte) bool {
	if r.peek() != c {
		return false
	}
	r.at++
	return true
}

func (r *reader) expect(c byte) {
	if !r.take(c) {
		r.fail("no " + string(c))
	}
}

func (r *reader) run(of func(byte) bool) string {
	r.peek()
	from := r.at
	for r.at < len(r.text) && of(r.text[r.at]) {
		r.at++
	}
	return r.text[from:r.at]
}

func digit(c byte) bool  { return c >= '0' && c <= '9' || c == '.' }
func letter(c byte) bool { return c|' ' >= 'a' && c|' ' <= 'z' || c == '_' }

func (r *reader) name() string {
	return r.run(func(c byte) bool { return letter(c) || digit(c) && c != '.' })
}

func (r *reader) sum() float64 {
	v := r.product()
	for {
		switch {
		case r.take('+'):
			v += r.product()
		case r.take('-'):
			v -= r.product()
		default:
			return v
		}
	}
}

func (r *reader) product() float64 {
	v := r.signed()
	for {
		switch {
		case r.take('*'):
			v *= r.signed()
		case r.take('/'):
			v /= r.signed()
		default:
			return v
		}
	}
}

// signed is a power with any sign before it: −x² is −(x²).
func (r *reader) signed() float64 {
	if r.take('-') {
		return -r.signed()
	}
	v := r.one()
	if r.take('^') {
		return math.Pow(v, r.signed())
	}
	return v
}

func (r *reader) one() float64 {
	switch c := r.peek(); {
	case r.take('('):
		v := r.sum()
		r.expect(')')
		return v
	case digit(c):
		return r.number()
	case letter(c):
		return r.named(r.name())
	}
	r.fail("no figure")
	return 0
}

func (r *reader) number() float64 {
	from := r.at
	r.run(digit)
	if r.at < len(r.text) && r.text[r.at] == 'e' {
		r.at++
		if r.at < len(r.text) && r.text[r.at] == '-' {
			r.at++
		}
		r.run(digit)
	}
	v, err := strconv.ParseFloat(r.text[from:r.at], 64)
	if err != nil {
		r.fail("no number")
	}
	return v
}

// named is what a name stands for: a list's figure, a function's, else a number.
func (r *reader) named(name string) float64 {
	switch {
	case r.take('['):
		i := r.value(r.name())
		r.expect(']')
		list := r.of.Lists[name]
		if r.long = max(r.long, len(list)); int(i) >= len(list) {
			r.fail("no such figure in " + name)
			return 0
		}
		return list[int(i)]
	case r.take('('):
		if name == "sum" {
			return r.over()
		}
		return r.does(name)
	}
	return r.value(name)
}

func (r *reader) value(name string) float64 {
	if v, ok := r.own[name]; ok {
		return v
	}
	if v, ok := r.of.Numbers[name]; ok {
		return v
	}
	v, ok := r.known.Value(name)
	if !ok {
		r.fail("nothing called " + name)
	}
	return v
}

// over adds up what follows for each place in the lists it names.
func (r *reader) over() (v float64) {
	by := r.name()
	r.expect(':')
	from, outer := r.at, r.long
	r.long = 0
	for i := 0; i == 0 || i < r.long && r.err == nil; i++ {
		r.at, r.own[by] = from, float64(i)
		v += r.sum()
	}
	r.expect(')')
	r.long = outer
	return v
}

// does is a function of what is in its brackets. when(a, b, c) is b where a is over
// 0, else c.
func (r *reader) does(name string) float64 {
	in := []float64{r.sum()}
	for r.take(',') {
		in = append(in, r.sum())
	}
	r.expect(')')
	f, ok := plain[name]
	if !ok {
		f, ok = r.known.Of[name]
	}
	switch {
	case ok && len(in) == 1:
		return f(in[0])
	case name == "min" && len(in) == 2:
		return math.Min(in[0], in[1])
	case name == "max" && len(in) == 2:
		return math.Max(in[0], in[1])
	case name == "when" && len(in) == 3:
		if in[0] > 0 {
			return in[1]
		}
		return in[2]
	}
	r.fail("no function " + name + " of so much")
	return 0
}
