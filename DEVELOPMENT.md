# Development

How to work on InkMatter from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkMatter.git
```

```powershell
Set-Location InkMatter
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkmatter`.
4. Builds `cmd/inkmatter` for `linux/arm64` with no C code into
   `build\inkmatter\inkmatter`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkMatter first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkmatter/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkmatter\inkmatter).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkmatter/inkmatter"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/inkmatter/` |
| The log | `/home/root/.cache/inkmatter/inkmatter.log` |
| The bookmarks | `/home/root/.config/inkmatter/state.json` |
| The notes, one file for each thing written about | `/home/root/.config/inkmatter/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkmatter/inkmatter.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## The data

`internal/infrastructure/packed/data` is made by a command, never by hand. It reads
Wikipedia's pages at the revisions of `cmd/packmatter/pages.json`, downloads the IAEA's
table of ground states, CoolProp's files of 24 fluids, the NIMS datasheet of superconductors,
the papers of the extreme phases and files of the Crystallography Open Database, checks each
against the SHA-256 written down for it, then checks every sentence against its article's
revision:

```powershell
go run ./cmd/packmatter
```

Wikipedia's answers are kept in `build\sources`, so a second run asks for nothing twice.

The IAEA serves only its table of today, so its SHA-256 differs once the table changes.
Keep the file. `-from <folder>` reads `iaea.csv` from a folder:

```powershell
go run ./cmd/packmatter -from build\sources
```

To take a newer table:

```powershell
go run ./cmd/packmatter -newer
```

It prints the new SHA-256. Write that and the day into `cmd/packmatter/main.go`. The
counts in the tests belong to the table they were made from, so they fail over another
until they are brought up to date.

Most materials are read from the data boxes `cmd/packmatter/boxed.json` names. The others
are written by hand in `cmd/packmatter/materials.json`, each figure with the words of its
source. The command stops at one whose words are not in the page it names. What a box says
in a way the command cannot read is told and left out.

PubChem serves only today's shapes, so those used are kept in
`cmd/packmatter/molecules-shapes.json`. The lines of the spectra are in `spectra.txt` beside it,
which names its sources and their SHA-256 at its head.

One part can be made alone: `elements`, `nuclides`, `fluids`, `materials`, `words`,
`superconductors`, `spectra`, `crystals`, `electromagnetism`, `extremes` or `molecules`:

```powershell
go run ./cmd/packmatter -only elements
```

To pick sentences for `words.json`, see an article's at a revision:

```powershell
go run ./cmd/packmatter -tell "Iron" -revision 1392980686
```

## Removing it

These delete the app, then everything it kept, bookmarks and notes included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkmatter"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkmatter /home/root/.cache/inkmatter"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the rest of the app is not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkMatter, deploy again |
| "The old pages are unreadable; they are kept." | a file of notes is damaged | the old file is in `notes`, its name ending in `.unread` |
| "Not saved yet. Done twice leaves it unsaved." | a file of notes could not be written | the log says why; it is tried again at each change |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- A figure the source does not have is "not known"; nothing is filled in from its
  neighbours.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
