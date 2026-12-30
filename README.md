# InkMatter

![The periodic table in landscape, each element coloured by its family with the family's letter, iron ringed with its figures below](cmd/screenshot/testdata/inkmatter-table-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkmatter-table-portrait.png).
The others are [one element](cmd/screenshot/testdata/inkmatter-element-landscape.png),
[two compared](cmd/screenshot/testdata/inkmatter-compare-landscape.png),
[the towers of nuclides](cmd/screenshot/testdata/inkmatter-towers-landscape.png),
[one tower](cmd/screenshot/testdata/inkmatter-tower-landscape.png),
[the whole chart](cmd/screenshot/testdata/inkmatter-chart-landscape.png),
[a closer look](cmd/screenshot/testdata/inkmatter-region-landscape.png),
[one nuclide](cmd/screenshot/testdata/inkmatter-nuclide-landscape.png),
[six of the substances](cmd/screenshot/testdata/inkmatter-phases-landscape.png),
[one of them](cmd/screenshot/testdata/inkmatter-substance-landscape.png),
[its every figure](cmd/screenshot/testdata/inkmatter-substance-figures-landscape.png),
[its density as it boils](cmd/screenshot/testdata/inkmatter-path-landscape.png),
[the materials](cmd/screenshot/testdata/inkmatter-materials-landscape.png),
[semiconductors by band gap](cmd/screenshot/testdata/inkmatter-materials-ranked-landscape.png),
[one material](cmd/screenshot/testdata/inkmatter-material-landscape.png),
[what uranium-238 becomes](cmd/screenshot/testdata/inkmatter-nuclide-chain-landscape.png),
[the superconductors](cmd/screenshot/testdata/inkmatter-superconductors-landscape.png),
[their reports by year](cmd/screenshot/testdata/inkmatter-superconductor-years-landscape.png),
[the light each element gives](cmd/screenshot/testdata/inkmatter-spectra-landscape.png),
[calcium's lines](cmd/screenshot/testdata/inkmatter-spectrum-landscape.png),
[carbon's forms](cmd/screenshot/testdata/inkmatter-crystals-beside-landscape.png),
[the magnets](cmd/screenshot/testdata/inkmatter-magnets-landscape.png),
[the phases of ice](cmd/screenshot/testdata/inkmatter-extremes-ice-landscape.png),
[the molecules](cmd/screenshot/testdata/inkmatter-molecules-landscape.png),
[caffeine](cmd/screenshot/testdata/inkmatter-molecule-landscape.png) and
[a page of notes](cmd/screenshot/testdata/inkmatter-notes-landscape.png).*

Explore the fundamental properties of matter on the reMarkable Paper
Pro. Its figures are built in, so they need no network.
A full Wikipedia article needs Wi-Fi the first time you open it.

> **Commercial licences available.** InkMatter is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the figures and Wikipedia's words
> keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to wander through chemistry and physics.

## Who it is not for

- An unmodified tablet.
- Anyone who needs a figure for engineering, laboratory safety or medical use.
- Anyone who wants handwriting turned into typed text: notes stay as ink.

## What it does

- **Elements:** the periodic table of all 118. Colour it by family, block or any of 11
  more properties, from atomic weight to the year of discovery. Tap an element for its
  figures, the electrons in its shells and the nuclides found in nature. Every figure its
  source gives is a button away, from its crystal to its hardness.
- **Compare** puts two elements side by side.
- **Nuclides:** 3,383 nuclides standing as towers on the periodic table, coloured by
  half-life. Tap a tower to see it on its own, each slab named with its half-life. The flat
  chart of all 3,386 is a button away; three of them have no proton, so they belong to no
  element.
- **One nuclide:** its half-life, how it decays and what that leaves, with a curve of how
  much is left as time passes. Its figures show how firmly it is held together; another
  page follows its decay step by step down to a stable nuclide.
- **Phases:** 24 substances, from water and ammonia to methane and xenon, listed by where
  each can be a liquid and each drawn by temperature and pressure. Set any two of temperature, pressure and volume: the app works
  out the third with the phase, density, enthalpy, entropy and heat capacities. Follow a
  figure as the substance is heated or squeezed. A page of every figure adds the speed of
  sound; where a published equation gives them it has viscosity, conduction of heat and
  surface tension too.
- **Materials:** 250 solids in eight families, from diamond and copper to quartz and ice,
  with their figures and the conditions they hold under. The atoms of 101 are drawn from two
  sides; the others say that their structure was not checked. Sort a family by a figure such
  as density or band gap; put two side by side.
- **Superconductors:** 111 by the temperature below which their resistance is gone, whole or by
  family, with 26,171 reports drawn by year. A claim that was retracted says so.
- **Spectra:** the lines of light 76 elements give, their brightness where it is known and every
  line held. Type a wavelength to see which elements have a line there.
- **Crystals:** nine recipes that make several crystals, such as diamond and graphite, side by
  side. The atoms of 24 of their 26 forms are drawn; the other two say why not.
- **Electromagnetism:** how much 110 materials resist, from silver to PTFE; how warm the
  magnetic order of 43 lasts.
- **Extreme phases:** the ices, superfluid helium, diamond and graphite and the forms of silica by
  temperature and pressure. A dashed edge is only a sketch; where sources differ, each is drawn.
- **Molecules:** 170 in 13 families, from water to penicillin, each with its shape from two
  sides, its structural formula and the lengths of its joins.
- **Notes by hand:** write with the marker about any one thing in the app: nine pens, a highlighter's colours, layers, undo and a selection to move or copy.
- **Find** anything in the app by name, symbol or number: "iron", "Fe", "26", "carbon-14",
  "14C" or "caffeine".
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what kind of figure it shows, such as measured or evaluated. A figure
the source does not have is written "not known"; a cell of the table shows "?". About these figures, in the
corner menu, gives the sources and what they leave out.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Elements | the data boxes of [Wikipedia](https://en.wikipedia.org), each at a recorded revision |
| Nuclides | the International Atomic Energy Agency's [LiveChart of Nuclides](https://www-nds.iaea.org/relnsd/vcharthtml/VChartHTML.html) |
| Phases | the published equation of state of each substance, with [CoolProp](https://github.com/CoolProp/CoolProp)'s coefficients; IAPWS's borders of ice |
| Materials | Wikipedia's articles and data boxes; three structures from the [Crystallography Open Database](https://www.crystallography.net/cod/) |
| Superconductors | the [SuperCon Datasheet](https://doi.org/10.48505/nims.4487) of Japan's National Institute for Materials Science; Wikipedia's list |
| Spectra | the published tables of the United States National Bureau of Standards; hydrogen worked out |
| Crystals | the Crystallography Open Database; Wikipedia's data boxes |
| Electromagnetism | Wikipedia's tables |
| Extreme phases | IAPWS, the National Bureau of Standards and the papers About these figures names |
| Molecules | shapes and drawings by [PubChem](https://pubchem.ncbi.nlm.nih.gov), of the National Library of Medicine; Wikipedia's data boxes |
| Words and articles | Wikipedia's own sentences; its MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkMatter/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkMatter and press Install.
4. Open AppLoad on the tablet and start InkMatter.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkMatter.git
Set-Location InkMatter
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkMatter.git
cd InkMatter
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkMatter takes about 16 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkMatter is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkMatter" width="120"></a>

## Licence

© Oliver Ernster. InkMatter's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The figures and the words built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
