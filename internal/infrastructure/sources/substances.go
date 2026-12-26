package sources

import "inkmatter/internal/domain/fluids"

// Fluid is what a fluid's file does not say: its paper, the range that paper
// gives its equation and the line along which its solid turns to vapour.
type Fluid struct {
	File, Name, Formula, Paper string
	// Listed is its place among them all as they are shown at first; Range is the
	// file's own where it is left out.
	Listed     int
	Range      fluids.Range
	Superfluid bool
	Frosts     []fluids.Term
	FrostFrom  float64
	FrostRatio bool
	// OwnZero leaves out what the file adds to move the zero of enthalpy and
	// entropy from where the paper has it, so that both agree with its tables.
	OwnZero bool
	// Meets puts right a pressure at which parts of the melting line meet: the
	// paper's by the file's.
	Meets map[float64]float64
	// NoMelting leaves out a melting line that misses the triple point.
	NoMelting bool
}

// Fluids are the substances. A bookmark keeps one by its place here, so a new one goes
// last. The ranges written are those of the papers named; the lines of frost are Lemmon's for nitrogen (1999) and
// oxygen (2003), Tegeler, Span and Wagner's for argon (1999), Span and Wagner's
// for carbon dioxide (1996) and the IAPWS's for water (R14-08, 2011, equation 6).
var Fluids = []Fluid{
	{
		File: "Water", Listed: 0, Name: "Water", Formula: "H₂O", Paper: "Wagner and Pruß, 2002", Range: fluids.Range{Least: 251.165, Most: 1273, Pressure: 1e9},
		Frosts: []fluids.Term{{N: -21.2144006, T: 0.00333333333}, {N: 27.3203819, T: 1.20666667}, {N: -6.10598130, T: 1.70333333}}, FrostFrom: 611.657, FrostRatio: true,
		// Two figures of the file are the wrong way round: R14-08 has 632.4 MPa,
		// which its check value at 320 K needs.
		Meets: map[float64]float64{623.4e6: 632.4e6},
	},
	{
		File: "Nitrogen", Listed: 13, Name: "Nitrogen", Formula: "N₂", Paper: "Span and others, 2000", Range: fluids.Range{Least: 63.151, Most: 1000, Pressure: 2.2e9},
		Frosts: []fluids.Term{{N: -13.088692, T: 1}}, FrostFrom: 12523,
	},
	{
		File: "Oxygen", Listed: 14, Name: "Oxygen", Formula: "O₂", Paper: "Schmidt and Wagner, 1985", Range: fluids.Range{Least: 54.361, Most: 300, Pressure: 8e7},
		Frosts: []fluids.Term{{N: -20.714, T: 1.06}}, FrostFrom: 146.28,
	},
	{
		File: "Argon", Listed: 10, Name: "Argon", Formula: "Ar", Paper: "Tegeler, Span and Wagner, 1999", Range: fluids.Range{Least: 83.8058, Most: 700, Pressure: 1e9},
		Frosts: []fluids.Term{{N: -11.391604, T: 1}, {N: -0.39513431, T: 2.7}}, FrostFrom: 68891, OwnZero: true,
	},
	{
		File: "CarbonDioxide", Listed: 3, Name: "Carbon dioxide", Formula: "CO₂", Paper: "Span and Wagner, 1996", Range: fluids.Range{Least: 216.592, Most: 1100, Pressure: 8e8},
		Frosts: []fluids.Term{{N: -14.740846, T: 1}, {N: 2.4327015, T: 1.9}, {N: -5.3061778, T: 2.9}}, FrostFrom: 517950, OwnZero: true,
	},
	{
		File: "Helium", Listed: 8, Name: "Helium-4", Formula: "He", Paper: "Ortiz Vega and others, 2023", Range: fluids.Range{Least: 2.1768, Most: 1500, Pressure: 2e9},
		Superfluid: true,
	},
	// Of these the files hold no line along which the solid turns to vapour; of some
	// no melting line either.
	{File: "HeavyWater", Listed: 1, Name: "Heavy water", Formula: "D₂O", Paper: "Herrig and others, 2018", Range: fluids.Range{Least: 254.415, Most: 825, Pressure: 1.2e9}},
	{File: "Ammonia", Listed: 2, Name: "Ammonia", Formula: "NH₃", Paper: "Gao and others, 2023"},
	{File: "CarbonMonoxide", Listed: 4, Name: "Carbon monoxide", Formula: "CO", Paper: "Lemmon and Span, 2006"},
	{File: "SulfurDioxide", Listed: 5, Name: "Sulfur dioxide", Formula: "SO₂", Paper: "Gao and others, 2016"},
	{File: "NitrousOxide", Listed: 6, Name: "Nitrous oxide", Formula: "N₂O", Paper: "Lemmon and Span, 2006"},
	{File: "Hydrogen", Listed: 7, Name: "Hydrogen", Formula: "H₂", Paper: "Leachman and others, 2009", NoMelting: true},
	{File: "Neon", Listed: 9, Name: "Neon", Formula: "Ne", Paper: "Thol and others, 2019"},
	{File: "Krypton", Listed: 11, Name: "Krypton", Formula: "Kr", Paper: "Lemmon and Span, 2006"},
	{File: "Xenon", Listed: 12, Name: "Xenon", Formula: "Xe", Paper: "Lemmon and Span, 2006"},
	{File: "Fluorine", Listed: 15, Name: "Fluorine", Formula: "F₂", Paper: "de Reuck, 1990"},
	{File: "Chlorine", Listed: 16, Name: "Chlorine", Formula: "Cl₂", Paper: "Thol and others, 2021"},
	{File: "Methane", Listed: 17, Name: "Methane", Formula: "CH₄", Paper: "Setzmann and Wagner, 1991"},
	{File: "Ethane", Listed: 18, Name: "Ethane", Formula: "C₂H₆", Paper: "Bücker and Wagner, 2006"},
	{File: "n-Propane", Listed: 19, Name: "Propane", Formula: "C₃H₈", Paper: "Lemmon, McLinden and Wagner, 2009"},
	{File: "Methanol", Listed: 20, Name: "Methanol", Formula: "CH₃OH", Paper: "de Reuck and Craven, 1993"},
	{File: "Ethanol", Listed: 21, Name: "Ethanol", Formula: "C₂H₅OH", Paper: "Schroeder and others, 2014"},
	{File: "Benzene", Listed: 22, Name: "Benzene", Formula: "C₆H₆", Paper: "Thol and others, 2012"},
	{File: "R134a", Listed: 23, Name: "R-134a", Formula: "CH₂FCF₃", Paper: "Tillner-Roth and Baehr, 1994"},
}
