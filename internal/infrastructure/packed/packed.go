// Package packed holds the data built into the atlas and the format it is
// written and read in. cmd/packmatter makes the files from the published
// sources (REQUIREMENTS.md 3.4).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"

	"remarkablepro-common/infrastructure/packing"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/extremes"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/passage"
	"inkmatter/internal/domain/spectra"
	"inkmatter/internal/domain/superconductors"
)

// The files, in the folder data beside this one.
const (
	ElementsFile  = "elements.json"
	NuclidesFile  = "nuclides.bin"
	FluidsFile    = "fluids.json"
	MaterialsFile = "materials.json"
	WordsFile     = "words.json"
	folder        = "data"
)

//go:embed data
var files embed.FS

// What stops the data being read.
var (
	ErrMissing = errors.New("missing: go run ./cmd/packmatter makes it")
	ErrData    = errors.New("not the data of this atlas")
)

// Data is what the atlas is built from.
type Data struct {
	Elements  *elements.Table
	Chart     *nuclides.Chart
	Dated     string // the day the table of nuclides was taken
	Fluids    []fluids.Substance
	Materials []materials.Material
	Book      passage.Book

	Superconductors  superconductors.Atlas
	Spectra          spectra.Atlas
	Crystals         crystals.Atlas
	Electromagnetism electromagnetism.Atlas
	Extremes         extremes.Atlas
	Molecules        molecules.Atlas
}

// Sources are the data as the desk takes them.
func (d Data) Sources() application.Sources {
	return application.Sources{Table: d.Elements, Chart: d.Chart, Dated: d.Dated, Fluids: d.Fluids, Materials: d.Materials, Book: d.Book,
		Superconductors:  d.Superconductors,
		Spectra:          d.Spectra,
		Crystals:         d.Crystals,
		Electromagnetism: d.Electromagnetism,
		Extremes:         d.Extremes,
		Molecules:        d.Molecules,
	}
}

// Load reads what is built in. A failure is a build defect, since the files are
// part of the binary.
func Load() (Data, error) {
	in, err := fs.Sub(files, folder)
	if err != nil {
		return Data{}, err
	}
	return Read(in)
}

// Read reads the files in a folder.
func Read(in fs.FS) (d Data, err error) {
	read := func(name string, into func([]byte) error) {
		if err != nil {
			return
		}
		raw, fault := fs.ReadFile(in, name)
		if errors.Is(fault, fs.ErrNotExist) {
			fault = ErrMissing
		}
		if fault == nil {
			fault = into(raw)
		}
		if fault != nil {
			err = fmt.Errorf("%s: %w", name, fault)
		}
	}
	read(ElementsFile, func(raw []byte) error {
		d.Elements = &elements.Table{}
		if err := json.Unmarshal(raw, &d.Elements.All); err != nil {
			return err
		}
		if len(d.Elements.All) != elements.Count {
			return fmt.Errorf("%w: %d elements", ErrData, len(d.Elements.All))
		}
		return nil
	})
	read(NuclidesFile, func(raw []byte) (err error) { d.Chart, d.Dated, err = DecodeNuclides(raw); return })
	read(FluidsFile, func(raw []byte) error { return listed(raw, &d.Fluids) })
	read(MaterialsFile, func(raw []byte) error { return listed(raw, &d.Materials) })
	read(WordsFile, func(raw []byte) error { return json.Unmarshal(raw, &d.Book) })
	read(SuperconductorsFile, func(raw []byte) (err error) { d.Superconductors, err = readSuperconductors(raw); return })
	read(SpectraFile, func(raw []byte) (err error) { d.Spectra, err = readSpectra(raw); return })
	read(CrystalsFile, func(raw []byte) (err error) { d.Crystals, err = readCrystals(raw); return })
	read(ElectromagnetismFile, func(raw []byte) (err error) { d.Electromagnetism, err = readElectromagnetism(raw); return })
	read(ExtremesFile, func(raw []byte) (err error) { d.Extremes, err = readExtremes(raw); return })
	read(MoleculesFile, func(raw []byte) (err error) { d.Molecules, err = readMolecules(raw); return })
	return d, err
}

// listed reads a list that may not be empty.
func listed[T any](raw []byte, into *[]T) error {
	if err := json.Unmarshal(raw, into); err != nil {
		return err
	}
	if len(*into) == 0 {
		return fmt.Errorf("%w: an empty list", ErrData)
	}
	return nil
}

// magic is the first line of the packed nuclides, which names the format.
const magic = "InkMatter nuclides 2\n"

// More than any one number of the file is.
const (
	mostEach  = 200 // protons or neutrons
	mostWays  = 9
	mostYear  = 2100
	mostPlace = 60 // powers of ten either way of a figure's last digit
)

// The parts a measure may have, as bits of the number written before it.
const (
	known = 1 << iota
	guessed
	off
	uneven
	parts
)

func number(w *packing.Writer, d figures.Decimal) {
	w.Signed(int(d.Digits))
	w.Signed(d.Places)
}

func readNumber(r *packing.Reader) figures.Decimal {
	d := figures.Decimal{Digits: int64(r.Signed()), Places: r.Signed()}
	if d.Places > mostPlace || d.Places < -mostPlace {
		r.Fail(fmt.Errorf("a figure with %d places", d.Places))
	}
	return d
}

func measure(w *packing.Writer, m nuclides.Measure) {
	has := 0
	for bit, is := range map[int]bool{known: m.Known, guessed: m.Guessed, off: m.Up != figures.Decimal{}, uneven: m.Up != m.Down} {
		if is {
			has |= bit
		}
	}
	w.Count(has)
	if !m.Known {
		return
	}
	number(w, m.Of)
	if has&off != 0 {
		number(w, m.Up)
	}
	if has&uneven != 0 {
		number(w, m.Down)
	}
}

func readMeasure(r *packing.Reader) nuclides.Measure {
	has := r.Count(parts - 1)
	m := nuclides.Measure{Known: has&known != 0, Guessed: has&guessed != 0}
	if !m.Known {
		return m
	}
	m.Of = readNumber(r)
	if has&off != 0 {
		m.Up = readNumber(r)
	}
	m.Down = m.Up
	if has&uneven != 0 {
		m.Down = readNumber(r)
	}
	return m
}

// EncodeNuclides packs the nuclides as they were on a day, given in words.
func EncodeNuclides(dated string, all []nuclides.Nuclide) ([]byte, error) {
	var w packing.Writer
	w.Text(dated)
	w.Count(len(all))
	for _, n := range all {
		for _, c := range []int{n.Z, n.N, int(n.Life.Kind), int(n.Life.Mark), int(n.Life.Unit)} {
			w.Count(c)
		}
		measure(&w, n.Life.Of)
		if bits := math.Float64bits(n.Life.Lasts); n.Life.Of.Known {
			w.Signed(int(bits))
		}
		w.Text(n.Spin)
		measure(&w, n.Mass)
		measure(&w, n.Share)
		for _, m := range n.More {
			measure(&w, m)
		}
		w.Count(n.Found)
		w.Count(len(n.Decays))
		for _, d := range n.Decays {
			w.Text(d.Code)
			measure(&w, d.Share)
		}
	}
	return w.Packed(magic)
}

// DecodeNuclides reads a file EncodeNuclides wrote.
func DecodeNuclides(file []byte) (*nuclides.Chart, string, error) {
	r, err := packing.Open(file, magic)
	if err != nil {
		return nil, "", err
	}
	dated := r.Text()
	all := make([]nuclides.Nuclide, r.Count(r.Left()))
	for i := range all {
		n := nuclides.Nuclide{Z: r.Count(mostEach), N: r.Count(mostEach)}
		n.Life = nuclides.Life{
			Kind: nuclides.Kind(r.Count(int(nuclides.Kinds) - 1)), Mark: nuclides.Mark(r.Count(int(nuclides.Marks) - 1)),
			Unit: nuclides.Unit(r.Count(int(nuclides.Units) - 1)), Of: readMeasure(r),
		}
		if n.Life.Of.Known {
			n.Life.Lasts = math.Float64frombits(uint64(r.Signed()))
		}
		n.Spin, n.Mass, n.Share = r.Text(), readMeasure(r), readMeasure(r)
		for f := range n.More {
			n.More[f] = readMeasure(r)
		}
		n.Found = r.Count(mostYear)
		for range r.Count(mostWays) {
			d := nuclides.Decay{Code: r.Text(), Share: readMeasure(r)}
			if !nuclides.KnownWay(d.Code) {
				r.Fail(fmt.Errorf("a decay called %q", d.Code))
			}
			n.Decays = append(n.Decays, d)
		}
		all[i] = n
	}
	if len(all) == 0 {
		r.Fail(errors.New("no nuclide"))
	}
	if err := r.Done(); err != nil {
		return nil, "", err
	}
	return nuclides.NewChart(all), dated, nil
}
