# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the `LAYOUT` and `PORTRAIT` mock-ups at the root, one for each layout.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The data is made only from the table whose SHA-256 is written in `cmd/packmatter` and from the page revisions in its `pages.json` | the shared `pinned` tests; `sources_test.go` (`TestPagesAtTheirRevisions`) |
| I-7 | A figure is written with the digits its source gives and no more | `figures_test.go` (`TestANumberKeepsItsDigits`) |
| I-8 | Every built-in sentence is in its article's recorded revision word for word | `cmd/packmatter` refuses any other; `sources_test.go` (`TestSentencesAreHeldToTheirArticles`) |
| I-9 | A figure its source does not have is "not known" or "?", never 0 | `internal/application/elements_test.go` (`TestAnElement`), `nuclides_test.go` (`TestEveryHalfLifeSaysWhatItsSourceDoes`) |
| I-10 | Nothing is fetched until the reader asks for an article | `internal/ui/app/reading_test.go` (`TestReading`) |
| I-11 | An article that comes once the reader has moved on never takes the screen | `reading_test.go` (`TestAnArticleThatComesLate`) |
| I-12 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `reading_test.go` (`TestReadingFaults`), `app_test.go` (`TestAFault`) |
| I-13 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |

## 2. Layers

```
internal/domain/
  figures                   a number with the digits it was given to
  elements                  the 118 elements: their cells, families, blocks and shells;
                            a property spread over seven bands
  nuclides                  the nuclides, their half-lives and bands, what a decay
                            leaves, how much is left after a time
  passage                   sentences of an article with its revision
internal/application        what the app does: Desk (the page of each subject, the
                            bookmarks, saved at every change), the lists and every word a
                            page shows
internal/infrastructure/
  packed                    the data built in and the format it is written and read in
  sources                   the published pages and table made into that data
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout; the type sizes
  paint                     every page and list
  app                       the run loop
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

| File | Holds | Size |
|---|---|---|
| `elements.json` | 118 elements | 0.20 MB |
| `nuclides.bin` | 3,386 nuclides with the day the table was taken | 0.08 MB |
| `words.json` | 175 passages: 118 of elements, 57 of nuclides | 0.04 MB |

`packed.Load` reads them at the start and trusts nothing in them: every count is
capped before memory is set aside.

### 3.2 The loop

One goroutine, `app.Run`, owns the desk and the screen. A subject's page is at the
bottom; a list, a question or an article opens over it and Back returns to it. Choosing
an element for a comparison asks the question over the periodic table itself. A page
records the places on it that answer a tap as it draws them, so what is drawn and
what answers cannot differ.

An article is fetched beside the loop, the tablet held awake until it ends.
Asking for another gives the first up.

### 3.3 What is kept

| File | Holds |
|---|---|
| `~/.config/inkmatter/state.json` | the bookmarks |
| `~/.cache/inkmatter/articles/` | one file an article, with an index |
| `~/.cache/inkmatter/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/article`, `application/reading`, `infrastructure/shelf`, `ui/reader` | fetching, keeping and showing a Wikipedia article |
| `domain/letters`, `ui/keys` | finding by letters, the keys |
| `infrastructure/packing`, `pinned`, `answers`, `wikipedia` | the data's format, its table by SHA-256, the pages' answers kept, checking the sentences |
| `infrastructure/launch`, `statefile`, `awake`, `genicon` | the start, the state file, staying awake while fetching, the launcher icon |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns and taps |
| `ui/canvas`, `ui/theme`, `ui/spots` | drawing, the pure hues, the places that answer a tap |
| `ui/screens` | the menu, About, Licence, messages, the controls along the foot, the paged story that an article is |
| `testkit`, `archtest` | golden images, the fake screen, the stand-in Wikipedia, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Elements' figures | Wikipedia's data boxes at named revisions | PubChem | part of PubChem's element pages is under CC BY-NC-ND |
| A missing figure | "not known" or "?" | a value from the neighbours | a guess would look as exact as the rest |
| A property's colours | bands holding equal numbers of elements | bands of equal width | one or two extreme values would put nearly every element in one colour |
| Families | a letter in each cell beside the colour | colour alone | nothing is told by colour alone |
| Nuclides open on | towers standing on the periodic table | the flat chart, a button away | an element's nuclides are found where the element is |
| A tower tapped | the same tower drawn large, cut into pieces side by side when it is tall | the flat chart round the element | the page inside looks like the one that led to it; no element needs a second page |
| A half-life known only to be over some time under a second | the colour of one not known, the limit written beside it | the colour of the shortest | the source does not say that it is short |
| A tile on the front page | the page its subject opens on | the page where the subject was left | the way in is always the same |
| A figure's digits | kept as text and as whole numbers with a power of ten | floating point alone | 12.0 and 12 are not the same measurement |
| Very short half-lives | worked out from the width, with the width told | left out | the source gives the width alone |
| Words | Wikipedia's sentences, unchanged | text written for the app | each can be checked against its article |
| Kind of figure | a word on every page | one note in About | a measurement and an estimate look alike |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
