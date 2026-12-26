package sources

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/materials"
)

var (
	// symbolOf is the element at the head of an atom's label or its kind.
	symbolOf = regexp.MustCompile(`^[A-Z][a-z]?`)
	// spread are the words of a line of a file, those in quotes as one.
	spread = regexp.MustCompile(`'[^']*'|"[^"]*"|\S+`)
	// numbered is a line of symmetry that begins with its own number.
	numbered = regexp.MustCompile(`^\d+$`)
)

// cellOf reads a file of the open database whatever the shape of its cell and the
// order of its columns: its edges, its angles and every place its atoms have by its
// symmetry (C-8).
func cellOf(file string) (*crystals.Cell, error) {
	file = strings.ReplaceAll(file, "\r", "")
	if !strings.Contains(file, free) || narrower.MatchString(file) {
		return nil, fmt.Errorf("%w: a crystal's file that is not free to use", ErrMaterial)
	}
	file = loose.ReplaceAllString(file, "")
	has := map[string]string{}
	for _, m := range field.FindAllStringSubmatch(file, -1) {
		has[m[1]] = m[2]
	}
	c := &crystals.Cell{}
	for i, edge := range []string{"a", "b", "c"} {
		of, err := figures.Parse(has["_cell_length_"+edge])
		if err != nil {
			return nil, fmt.Errorf("edge %s: %w", edge, err)
		}
		c.Edges[i] = of.Shift(2) // ångströms to picometres
	}
	for i, angle := range []string{"alpha", "beta", "gamma"} {
		of, err := figures.Parse(has["_cell_angle_"+angle])
		if err != nil {
			return nil, fmt.Errorf("angle %s: %w", angle, err)
		}
		c.Angles[i] = of
	}
	var ways [][]string
	for _, name := range []string{"_space_group_symop_operation_xyz", "_symmetry_equiv_pos_as_xyz"} {
		for _, row := range looped(file, name) {
			if way := strings.Split(strings.ReplaceAll(strings.ToLower(row[name]), " ", ""), ","); len(ways) == 0 || len(way) == len(ways[0]) {
				ways = append(ways, way)
			}
		}
		if len(ways) > 0 {
			break
		}
	}
	for _, row := range looped(file, "_atom_site_fract_x") {
		element := symbolOf.FindString(row["_atom_site_label"])
		if kind := symbolOf.FindString(row["_atom_site_type_symbol"]); kind != "" {
			element = kind
		}
		if full := row["_atom_site_occupancy"]; full != "" && parted(full) != 1 {
			return nil, fmt.Errorf("%w: %s fills %s of a place", ErrMaterial, element, full)
		}
		at := [3]float64{parted(row["_atom_site_fract_x"]), parted(row["_atom_site_fract_y"]), parted(row["_atom_site_fract_z"])}
		for _, way := range ways {
			var place [3]float64
			for i, sum := range way {
				place[i] = wrapped(added(sum, at))
			}
			if !slices.ContainsFunc(c.Atoms, func(b materials.Atom) bool { return b.Element == element && same(b.At, place) }) {
				c.Atoms = append(c.Atoms, materials.Atom{Element: element, At: place})
			}
		}
	}
	if len(c.Atoms) == 0 {
		return nil, fmt.Errorf("%w: a crystal with no atoms", ErrMaterial)
	}
	slices.SortStableFunc(c.Atoms, func(a, b materials.Atom) int { return strings.Compare(a.Element, b.Element) })
	return c, nil
}

// looped are the rows of the table of a file that has a column of that name, each by
// the names of its columns.
func looped(file, name string) (out []map[string]string) {
	var names []string
	in := false
	for _, line := range strings.Split(file, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "loop_":
			names, in = nil, true
			continue
		case in && strings.HasPrefix(line, "_"):
			names = append(names, strings.Fields(line)[0])
			continue
		}
		if line == "" || line[0] == '#' || line[0] == '_' || line[0] == ';' {
			in, names = false, nil
			continue
		}
		in = false // its columns are all named
		words := spread.FindAllString(line, -1)
		if !slices.Contains(names, name) {
			continue
		}
		if len(names) == 1 && len(words) > 1 { // one column, whose words were not put in quotes
			if numbered.MatchString(words[0]) {
				words = words[1:]
			}
			words = []string{strings.Join(words, "")}
		}
		if len(words) != len(names) {
			continue
		}
		row := map[string]string{}
		for i, n := range names {
			row[n] = strings.Trim(words[i], `'"`)
		}
		out = append(out, row)
	}
	return out
}
