package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	mol "inkmatter/internal/domain/molecules"
)

// Shape is one molecule as PubChem had it on the day it was asked: its flat drawing
// and the shape it worked out, in ångströms, atom after atom. Joins are three
// numbers each: the places of two atoms and how many times they are joined.
type Shape struct {
	CID       int
	Conformer string `json:",omitempty"`
	Formula   string
	Weight    string
	Bends     int // the bonds it can turn about
	Elements  []string
	Charges   []int     `json:",omitempty"`
	Flat      []float64 // two to an atom
	At        []float64 `json:",omitempty"` // three to an atom; none where no shape is held
	Joins     []int
}

const joinParts = 3

// shaped are the elements PubChem works out shapes for and bends how many bonds a
// molecule may turn about, by its page on them (release3d.html).
var shaped = []string{"H", "C", "N", "O", "F", "Si", "P", "S", "Cl", "Br", "I"}

const bends = 15

// lacks is why no shape is held.
func (s Shape) lacks() mol.Reason {
	switch {
	case len(s.At) > 0:
		return mol.Shaped
	case slices.ContainsFunc(s.Elements, func(e string) bool { return !slices.Contains(shaped, e) }):
		return mol.Element
	case s.Bends > bends:
		return mol.Flexible
	}
	return mol.Unknown
}

// recordsAddress is where PubChem gives the records of the compounds named.
const recordsAddress = "https://pubchem.ncbi.nlm.nih.gov/rest/pug/compound/cid/%s/record/SDF?record_type=%s"

// RecordKind is the kind of answer PubChem gives its records as.
const RecordKind = "chemical/x-mdl-sdfile"

// AskShapes asks PubChem for the records of some compounds, all of them in two
// requests.
func AskShapes(ctx context.Context, client *http.Client, of []int) ([]Shape, error) {
	var ids []string
	for _, id := range of {
		ids = append(ids, strconv.Itoa(id))
	}
	var texts [2]string
	for i, sort := range []string{"2d", "3d"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(recordsAddress, strings.Join(ids, ","), sort), nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, most))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		texts[i] = string(body)
	}
	return ReadShapes(texts[0], texts[1])
}

// record is one of an answer's: its atoms, what joins them and its named values.
type record struct {
	elements []string
	at       []float64 // three to an atom
	joins    []int
	charges  []int
	named    map[string]string
}

var named = regexp.MustCompile(`(?m)^> *<([^>]+)>\n(.*)$`)

// records reads an answer (the CTfile format, V2000).
func records(text string) (out []record, err error) {
	const counts, tall, width = 3, 4, 10 // the line that counts, the lines ahead of the atoms, a number's
	for _, part := range strings.Split(strings.ReplaceAll(text, "\r", ""), "$$$$\n") {
		if !strings.Contains(part, "V2000") {
			continue
		}
		lines := strings.Split(part, "\n")
		r := record{named: map[string]string{}}
		column := func(line, from, to int) string {
			if line >= len(lines) || len(lines[line]) < to {
				err = fmt.Errorf("%w: a record cut short", ErrSource)
				return "0"
			}
			return strings.TrimSpace(lines[line][from:to])
		}
		whole := func(line, from, to int) int {
			n, fault := strconv.Atoi(column(line, from, to))
			if fault != nil {
				err = fmt.Errorf("%w: %w", ErrSource, fault)
			}
			return n
		}
		atoms, joins := whole(counts, 0, 3), whole(counts, 3, 6)
		for i := range atoms {
			for j := range 3 {
				v, fault := strconv.ParseFloat(column(tall+i, j*width, (j+1)*width), 64)
				if fault != nil {
					err = fmt.Errorf("%w: %w", ErrSource, fault)
				}
				r.at = append(r.at, v)
			}
			r.elements = append(r.elements, column(tall+i, 31, 34))
		}
		for i := range joins {
			line := tall + atoms + i
			r.joins = append(r.joins, whole(line, 0, 3)-1, whole(line, 3, 6)-1, whole(line, 6, 9))
		}
		for _, l := range lines {
			if of, is := strings.CutPrefix(l, "M  CHG"); is {
				if r.charges == nil {
					r.charges = make([]int, atoms)
				}
				for pair := range slices.Chunk(strings.Fields(of)[1:], 2) {
					atom, _ := strconv.Atoi(pair[0])
					if atom < 1 || atom > atoms || len(pair) < 2 {
						return nil, fmt.Errorf("%w: a charge on no atom", ErrSource)
					}
					r.charges[atom-1], _ = strconv.Atoi(pair[1])
				}
			}
		}
		for _, m := range named.FindAllStringSubmatch(part, -1) {
			r.named[m[1]] = m[2]
		}
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// ReadShapes puts the flat drawings of an answer together with the shapes of
// another, whose atoms must be the same in the same order.
func ReadShapes(flat, solid string) ([]Shape, error) {
	drawings, err := records(flat)
	if err != nil {
		return nil, err
	}
	solids, err := records(solid)
	if err != nil {
		return nil, err
	}
	var out []Shape
	const id = "PUBCHEM_COMPOUND_CID"
	for _, r := range drawings {
		s := Shape{Formula: r.named["PUBCHEM_MOLECULAR_FORMULA"], Weight: r.named["PUBCHEM_MOLECULAR_WEIGHT"], Elements: r.elements, Charges: r.charges, Joins: r.joins}
		s.CID, _ = strconv.Atoi(r.named[id])
		s.Bends, _ = strconv.Atoi(r.named["PUBCHEM_CACTVS_ROTATABLE_BOND"])
		if n := r.named["PUBCHEM_COMPONENT_COUNT"]; n != "1" {
			return nil, fmt.Errorf("%w: compound %d is in %s pieces", ErrSource, s.CID, n)
		}
		for at := range slices.Chunk(r.at, 3) {
			s.Flat = append(s.Flat, at[0], at[1])
		}
		if i := slices.IndexFunc(solids, func(o record) bool { return o.named[id] == r.named[id] }); i >= 0 {
			o := solids[i]
			from, is := matched(r, o)
			if !is {
				return nil, fmt.Errorf("%w: compound %d has other atoms in its shape", ErrSource, s.CID)
			}
			for _, atom := range from {
				s.At = append(s.At, o.at[atom*3:atom*3+3]...)
			}
			s.Conformer = o.named["PUBCHEM_CONFORMER_ID"]
		}
		out = append(out, s)
	}
	return out, nil
}

// matched tells for each atom of a record which of another's it is: of the same
// element with the same joined to it. PubChem numbers a few otherwise in a shape
// than flat. How many times a pair is joined is left out: nitrous oxide is written
// one way flat and another in its shape, both of them right.
func matched(to, from record) ([]int, bool) {
	if len(to.elements) != len(from.elements) || len(to.joins) != len(from.joins) {
		return nil, false
	}
	pairs := func(r record) map[[2]int]bool {
		out := map[[2]int]bool{}
		for j := range slices.Chunk(r.joins, joinParts) {
			out[[2]int{j[0], j[1]}], out[[2]int{j[1], j[0]}] = true, true
		}
		return out
	}
	of, other := pairs(to), pairs(from)
	at := make([]int, 0, len(to.elements))
	var next func() bool
	next = func() bool {
		i := len(at)
		if i == len(to.elements) {
			return true
		}
		for step := range to.elements { // its own number first
			c := (i + step) % len(to.elements)
			fits := from.elements[c] == to.elements[i] && !slices.Contains(at, c)
			for j, d := range at {
				fits = fits && of[[2]int{i, j}] == other[[2]int{c, d}]
			}
			if !fits {
				continue
			}
			at = append(at, c)
			if next() {
				return true
			}
			at = at[:i]
		}
		return false
	}
	is := next()
	return at, is
}

// EncodeShapes writes shapes a line to each, in the order of their numbers.
func EncodeShapes(all []Shape) ([]byte, error) {
	slices.SortFunc(all, func(a, b Shape) int { return a.CID - b.CID })
	var out bytes.Buffer
	for i, s := range all {
		line, err := json.Marshal(s)
		if err != nil {
			return nil, err
		}
		out.WriteString([]string{",\n", "[\n"}[max(0, 1-i)])
		out.Write(line)
	}
	out.WriteString("\n]\n")
	return out.Bytes(), nil
}
