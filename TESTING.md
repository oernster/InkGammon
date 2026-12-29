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

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no device, no disk and no clock |
| `internal/infrastructure` | none | it joins the shared stores to the app; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images in `tests/fit`, the run by `tests/run` and by the shared `ui/gameloop` tests |

## What each suite proves

`internal/domain/gammon`: the 28 worked positions of REQUIREMENTS.md with every final position and every barred step; the number of
turns for each of the 21 rolls from the start; how games end; every reason why a step is not allowed.

`internal/domain/match`: the opening roll, the cube, the Crawford game, points, resigning, going back with the same rolls; games of
chance in which no checker is lost; a match made again from its texts; texts that are refused.

`internal/domain/judge`, `network`, `cube`, `opponent`: chances that hold together; a small network worked out by hand, damaged files, a network
that learns; the table of chances to win a match against itself; doubling and taking at scores whose answer is known; what each
level chooses, a search halted, a judge that fails.

`internal/application`: every page and every act on it through the desk, over stores in memory with dice and a clock that a test sets. Steps
and why not, rolls that cannot be saved, going back, trying, clocks, time running out, whole matches against every level, answers of
the computer that come late, fail or cannot be, the figures, the list with each of its choices.

`internal/application/training`, `versus`: a small network taught for a moment; a few games and matches between two players.

`internal/infrastructure/dice`: every byte of the source counted. `kept`: the app ended after every kind of action and opened again;
damaged files set aside; the files of every release so far opened; a log that names nobody.

`internal/ui/look`: checkers told apart by grey alone; a picture that is missing; a tap that finds the checker it means; every picture in
SOURCES.md with its checksum.

`tests/rules`: the final positions of 10,000 positions of chance against rules written apart from the app's, which try every order of
every step; on a tenth of them the turns step by step as well.

`tests/run`: the whole app on a fake screen: a turn, the computer's answer, the tablet turned in the middle of a turn, the menu. The pen, the
clock's pace and a search that fails are proved by the shared `ui/gameloop` tests, on a small game made up for them.

`tests/fit`: every kind of page in both layouts is held to its golden image, with no word cut and every place that answers large enough
for a finger and clear of the others; the whole of a column answers; every state has its buttons; About has room for all it says.

`tests/structural` runs the shared guards over this tree and three of its own: no trade name, one source of dice, no network. Each of
the three is proved by a planted violation; the shared ones by tests of their own.

## What the tests never do

They never reach the network, the tablet or the wall clock. They do not say how a level fares against a person or another program.

How the colours, the wood and the text read on the panel is checked by hand on a real tablet.

## Long runs by hand

The first compares the rules with those written apart over a million positions. The second plays each level against the one below it
in matches to 1 point; `-length 5` does so to 5. The third plays the network against the plain count without a cube, the fourth
against itself:

```powershell
go test ./tests/rules -long -timeout 30m
```

```powershell
go run ./cmd/strength -matches 5000
```

```powershell
go run ./cmd/strength -judge -matches 10000
```

```powershell
go run ./cmd/strength -self -matches 20000
```

`go test ./tests/rules -against <file>` compares the rules with what another program found, a position a line. The form is told beside
the test. No such file comes with the app and the comparison with GNU Backgammon was not run.

### What they gave

| Run | Result |
|---|---|
| The rules against those written apart, 1,000,000 positions | no difference |
| The network against the plain count, 10,000 games by the same dice | 7,342 won; +0.700 points a game, standard error 0.013 |
| The network against itself, 20,000 games | 27.6% end in a gammon or more, the figure the `cube` package uses |

| Level against the one below | To 1 point, 5,000 matches | To 5 points, 2,000 matches |
|---|---|---|
| Intermediate against Beginner | 85.4% (0.5) | 98.7% (0.3) |
| Advanced against Intermediate | 67.7% (0.7) | 64.4% (1.1) |
| Expert against Advanced | 60.6% (0.7) | 77.4% (0.9) |

The standard error in points of percent stands in brackets. Both players of a pair have the same dice in turn.

## Golden images

A deliberate change to a page is drawn again with `-update`, then each image
in `tests/fit/testdata` is looked at before it is kept. They are a fifth of the page's size.

```powershell
go test ./tests/fit/ -update
```

## Timing on the tablet

`tests/speed` times each page, all turns of a roll over 1,000 positions and a decision of each level. It holds no checks: read the times
against the NFR-SPEED lines of REQUIREMENTS.md. Close every other app first. Now and then the tablet runs up to five times slower for two or
three seconds, whatever it is asked, so run it several times and tell a slow moment from a slow page.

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
go test ./internal/application/...
```

```powershell
go test -run TestTheWorkedPositions ./internal/domain/gammon/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
