# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The data is made only from files whose SHA-256 is written in `cmd/packmatter` and from the page revisions written beside it | the shared `pinned` tests; `internal/infrastructure/sources/sources_test.go` (`TestPagesAtTheirRevisions`) |
| I-7 | A figure is written with the digits its source gives and no more | the shared `domain/figures` (`TestANumberKeepsItsDigits`) |
| I-8 | Every built-in sentence is in its article's recorded revision word for word | `cmd/packmatter` refuses any other; the shared `infrastructure/wikibox` (`TestSentencesAreHeldToTheirArticles`) |
| I-9 | A figure its source does not have is "not known" or "?", never 0 | `internal/application/elements_test.go` (`TestAnElement`), `nuclides_test.go` (`TestEveryHalfLifeSaysWhatItsSourceDoes`) |
| I-10 | Nothing is fetched until the reader asks for an article | `internal/ui/app/reading_test.go` (`TestReading`) |
| I-11 | An article that comes once the reader has moved on never takes the screen | `reading_test.go` (`TestAnArticleThatComesLate`) |
| I-12 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `reading_test.go` (`TestReadingFaults`), `app_test.go` (`TestAFault`) |
| I-13 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-14 | A state outside its equation's range has no figures, only the range | `phases_test.go` (`TestWhyThereAreNoFigures`) |
| I-15 | A sheet's figures never stand beside a solid's as if alike | `materials_test.go` (`TestTwoMaterials`) |
| I-16 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-17 | A line of a spectrum that was not confirmed a second way is never built in | `internal/infrastructure/sources/spectra_test.go` (`TestNoLineNotConfirmedIsPacked`) |
| I-18 | An edge between phases is solid only where a source gives it | `internal/domain/extremes/extremes_test.go` (`TestEverySolidEdgeHasASource`) |

## 2. Layers

```
internal/domain/
  elements                  the 118 elements: their cells, families, blocks and shells;
                            a property spread over seven bands
  nuclides                  the nuclides, their half-lives and bands, what a decay
                            leaves, how much is left after a time, what it becomes in the end
  facts                     a figure of any thing with its unit and what is said beside it
  formula                   a written equation worked out, for viscosity and conduction
  fluids                    equations of state: a substance's phase and figures from two
                            of temperature, pressure and volume; its borders, paths and flow
  materials                 a solid's figures with their conditions; its cell, sheet or
                            molecule laid out as balls and joins
  superconductors           the list, the reports by year, the field each bears
  spectra                   an element's lines, the hue of a wavelength, hydrogen worked
                            out, a wavelength matched
  crystals                  one composition's forms, the neighbours of an atom
  electromagnetism          how much each resists, how warm a magnetic order lasts
  extremes                  the edges and points between phases at high pressure and deep cold
  molecules                 a shape turned, its joins and lengths, its structural formula
  words                     the passages of what the app tells of, by what each is about
internal/application        what the app does: Desk (the page of each subject, the lists
                            and every word a page shows) over the shared atlas's desk,
                            which each subject's topic is handed to
internal/infrastructure/
  packed                    the data built in and the format it is written and read in
  sources                   the published pages and table made into that data
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout; the type sizes
  paint                     the app's own pages, on the shared atlas's painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/inkmatter               the composition root
cmd/packmatter              makes the data from the published sources
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page over the real data: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

`cmd/packmatter` reads Wikipedia's data box for each element and its element tables at
the revisions `pages.json` names. The forms and conditions written beside a figure are
kept with it, as are the words predicted, calculated and extrapolated. The IAEA's table
of ground states is checked against its SHA-256; its limits, estimates and missing values
are kept as they are. The sentences are read against the articles they name.

Phase 3's sources are read likewise. The datasheet of superconductors, the scanned tables of
spectral lines and the files of crystals are checked against their SHA-256. The lines were read
from the scans once; `spectra.txt` holds those confirmed a second way, in the book's other table
or by the atom's own energy levels. The molecules' shapes are kept in `molecules-shapes.json`, since
PubChem serves only today's. `extremes.json` holds each equation and point beside its source.

The equations are CoolProp's files of one release, each checked by its SHA-256. A term this
app does not know stops the command. Its equations of viscosity and
conduction are written out in `cmd/packmatter/flows.json` where CoolProp has them in its
program only. Most materials come from Wikipedia's data boxes, at the revisions
`cmd/packmatter/boxed.json` names; 64 metals take their element's figures; 16 are written by hand in `cmd/packmatter/materials.json`,
each figure with the source's own words, which the command looks for in the page before it
takes the figure. A cell is drawn only where its atoms give the material's own density. Three crystals are read from files of the
Crystallography Open Database, checked likewise.

| File | Holds | Size |
|---|---|---|
| `elements.json` | 118 elements | 0.46 MB |
| `nuclides.bin` | 3,386 nuclides with the day the table was taken | 0.27 MB |
| `words.json` | 175 passages: 118 of elements, 57 of nuclides | 0.04 MB |
| `fluids.json` | the equations of 24 substances | 0.18 MB |
| `materials.json` | 250 materials with their words, 101 of them with the places of their atoms | 0.60 MB |
| `superconductors.json` | 111 superconductors and the reports by year | 0.33 MB |
| `spectra.bin` | the lines of 76 elements | 0.14 MB |
| `crystals.json` | 9 compositions in 26 forms | 0.10 MB |
| `electromagnetism.json` | 110 resistivities, 43 magnetic materials | 0.04 MB |
| `extremes.json` | the phases of 4 substances | 0.06 MB |
| `molecules.json` | 170 molecules | 0.45 MB |

`packed.Load` reads them at the start and trusts nothing in them: every count is
capped before memory is set aside.

### 3.2 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A subject's page is at the
bottom; a list, a question or an article opens over it and Back returns to it. Choosing
an element for a comparison asks the question over the periodic table itself. A page
records the places on it that answer a tap as it draws them, so what is drawn and
what answers cannot differ.

An article is fetched beside the loop, the tablet held awake until it ends.
Asking for another gives the first up.

### 3.3 What is kept

| File | Holds |
|---|---|
| `~/.config/inkmatter/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkmatter/notes/` | one file for each thing written about |
| `~/.cache/inkmatter/articles/` | one file an article, with an index |
| `~/.cache/inkmatter/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/figures`, `passage`, `solid`, `hues` | numbers as their sources write them, quoted sentences, the places of atoms, the colours of light |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | everything that is not of matter: the desk's bookmarks, notes and moves, the head and foot of a page, the lists, the search, every figure of a thing, the run loop |
| `domain/article`, `application/reading`, `infrastructure/shelf`, `ui/reader` | fetching, keeping and showing a Wikipedia article |
| `domain/letters`, `ui/keys` | finding by letters, the keys |
| `infrastructure/packing`, `pinned`, `answers`, `wikipedia` | the data's format, its table by SHA-256, the pages' answers kept, checking the sentences |
| `infrastructure/wikibox`, `cif`, `pace` | while the data is made: Wikipedia's boxes of figures and its sentences, the files of crystals, one request at a time to a host |
| `infrastructure/launch`, `statefile`, `awake`, `genicon` | the start, the state file, staying awake while fetching, the launcher icon |
| `domain/ink`, `application/notebook`, `infrastructure/notebooks`, `ui/writing` | the notes: strokes, tools, undo, saving, the page written on and its loop |
| `infrastructure/marker` | the pen's pressure and tilt |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/spots` | drawing, the pure hues, the places that answer a tap |
| `ui/screens` | the menu, About, Licence, messages, the controls along the foot, the paged story that an article is |
| `ui/solids` | atoms drawn as balls with their joins |
| `testkit`, `testkit/atlaskit`, `ui/scrawl`, `archtest` | golden images, the fake screen, the stand-in Wikipedia, the checks that a page holds its words, sample handwriting for the pictures, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says in plain words what was chosen and what each
choice costs.

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Elements' figures | Wikipedia's data boxes at named revisions | PubChem | part of PubChem's element pages is under CC BY-NC-ND |
| A missing figure | "not known" or "?" | a value from the neighbours | a guess would look as exact as the rest |
| A property's colours | bands holding equal numbers of elements | bands of equal width | one or two extreme values would put nearly every element in one colour |
| Families | a letter in each cell beside the colour | colour alone | nothing is told by colour alone |
| Nuclides open on | towers standing on the periodic table | the flat chart, a button away | an element's nuclides are found where the element is |
| A tower tapped | the same tower drawn large, cut into pieces side by side when it is tall | the flat chart round the element | the page inside looks like the one that led to it; no element needs a second page |
| A half-life known only to be over some time under a second | the colour of one not known, the limit written beside it | the colour of the shortest | the source does not say that it is short |
| The towers together | drawn in strips on every core at once, through the shared canvas's `Shared` | one tower after another | one after another took up to 2.42 seconds on the tablet, over the limit |
| A tile on the front page | the page its subject opens on | the page where the subject was left | the way in is always the same |
| A figure's digits | kept as text and as whole numbers with a power of ten | floating point alone | 12.0 and 12 are not the same measurement |
| Very short half-lives | worked out from the width, with the width told | left out | the source gives the width alone |
| Words | Wikipedia's sentences, unchanged | text written for the app | each can be checked against its article |
| Fluids' figures | the published equations solved on the tablet | tables made beforehand | no error from reading between points; any state in range can be asked for |
| The nearest digits to the critical point | said to be too near to tell | what the solver last reached | density changes there without end; a figure would look exact |
| Paths and borders | worked out once and kept while the app runs | again at each page | a path of 2,000 states takes up to half a second on the tablet |
| Atoms' balls | one size for all of a drawing | sizes by element | the drawing shows where atoms are; the page says so |
| What is written about | a thing, by its key | a page | a note on water is there whatever state it is set to |
| A report nobody upheld | left out of the drawing, the number left out told on the page | drawn with the rest | the datasheet does not mark withdrawn reports; one holds 323 K |
| A line that could not be checked | left out, the page says so | shown with a mark | a misread digit looks like a line of another element |
| An edge no source gives | dashed, called a sketch | left out | the phases would have no shape; the words say what is known |
| A molecule's joins and figures | every join drawn, single or double, with its length worked out | a flat drawing alone | the shape is what a molecule is |
| Kind of figure | a word on every page | one note in About | a measurement and an estimate look alike |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
