# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through a hand-written store |
| `internal/infrastructure` | none | `packed` measures 98%, `sources` 89%; the lines left in `packed` are failures that files built into the binary do not give |
| `internal/ui` | none | `internal/ui/app` measures 99%; the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: a figure keeps the digits it was read with; every element has one
cell of the table with its group, block and shells; a property's bands hold equal
numbers; a half-life has its band; a decay leaves what it should; a quarter is left
after two half-lives. Water's figures agree with the check values its authors print and every
substance boils where its paper says; each structure has the joins and distances it should.
Hydrogen's lines come out where they are measured; the edges between phases agree with the
tables their sources print, join where they should and are solid only where a source gives them.

`internal/application`: every way each page changes, its words and what it saves; every
mark of the source ("more than", "about") is in words on every nuclide; a value the
source lacks is told as such; a bookmark that cannot be saved is said to be. Every state of every substance has a page that
says what is known; a sheet is never compared with a solid; a note is found again by what it
is about.

`internal/infrastructure/packed` reads the data built in: how many nuclides there are
of each half-life, how many materials and substances at least; every element's shells hold as many electrons as it has protons. A
damaged file is refused.

`internal/infrastructure/sources` makes the data from small made-up sources, whole
and broken: every way a data box writes a figure, with its form and conditions. A material's
figure that its page does not hold is refused, as is an equation with a term not known here.

`internal/ui/layout`: nothing overlaps on any screen in either layout, every key
does something of its own, no text is under its size. A tower of every height stands clear
of the buttons and each of its slabs answers a tap where it is drawn.

`internal/ui/theme`: every colour is a pure hue, black, white or a grey; no two sets of
a key share one.

`cmd/inkmatter` reads a state file as version 1.2 wrote it and writes it again byte for byte.

`internal/ui/app` runs the real loop on a fake screen that taps, turns and closes:
every control, each screen turned and then tapped, a restart, an article fetched,
kept, late or refused, faults in drawing and beside the loop. A note is written with a pen
and is there after a restart. It counts the requests: none before an article is asked for.

`tests/fit` draws every element, each beside the next, the table by every property, all
3,386 nuclides with the region round them, their figures and what they become, the towers together, each of the 118 on its own,
the chart, the lists, every substance with its states, figures and paths, every material with its
figures, the families with their rankings and the notes, in both layouts: nothing may be cut.
So with phase 3: every superconductor, spectrum, crystal, molecule and extreme phase with
their lists.
Of the substances drawn by one rule only some of the places on the diagram are taken. The font must hold every letter.

`cmd/screenshot` compares 91 screens in both layouts with their golden images.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up.

`cmd/packmatter` does reach the network. It is run by hand when a source or a
sentence changes ([DEVELOPMENT.md](DEVELOPMENT.md#the-data)) and is not part of the
gate. Run over unchanged sources it writes the same files again, byte for byte. How the
colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept. The README shows
some of them:

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times each page and the loading of the data. It holds no checks, so read
the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/domain/...
```

```powershell
go test -run TestTurning ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
