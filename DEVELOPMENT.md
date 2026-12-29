# Development

How to work on InkGammon from source and put it on the tablet. Every command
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
git clone https://github.com/oernster/InkGammon.git
```

```powershell
Set-Location InkGammon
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
3. Empties `build\inkgammon`.
4. Builds `cmd/inkgammon` for `linux/arm64` with no C code into
   `build\inkgammon\inkgammon`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkGammon first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkgammon/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkgammon\inkgammon).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkgammon/inkgammon"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| The log | `/home/root/.cache/inkgammon/inkgammon.log` |
| The page showing, the look, the steps not yet confirmed, the choices for a new match | `/home/root/.config/inkgammon/state.json` |
| The players | `/home/root/.config/inkgammon/players.json` |
| The matches, a file each | `/home/root/.config/inkgammon/games/` |
| The notes, one file for each match written about | `/home/root/.config/inkgammon/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkgammon/inkgammon.log"
```

Its pages can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Changing the looks

The pictures of the wooden look are made from numbers alone by a script, which needs Python with numpy and
Pillow:

```powershell
python tools\looks.py
```

It writes the pictures of `internal\ui\look\art`. Put their new checksums into [SOURCES.md](SOURCES.md); a test holds each
file to its line there. The two other looks are drawn by `internal/ui/look` as the app runs.

## Teaching the network

The network that is built in is `internal\infrastructure\weights\gammon.net`. This teaches a new one for 40 minutes with every core it is
given and says now and then how it fares against the plain count:

```powershell
go run ./cmd/train -for 40m -out build\gammon.net
```

`-from` goes on from a network there is. Measure the new one before it takes the place of the old one:

```powershell
go run ./cmd/strength -net build\gammon.net -judge -matches 10000
```

```powershell
go run ./cmd/strength -net build\gammon.net -matches 5000
```

The second ends with an error where a level is not stronger than the one below it beyond doubt. `go run` shows that as `exit status 1`.
A new network changes the shares told in About (`internal/ui/look/credits.go`), in README.md, in TESTING.md and the share of gammons in
`internal/domain/cube`, which `-self` counts.

## Removing it

These delete the app, then everything it kept: matches, players and notes included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkgammon"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkgammon /home/root/.cache/inkgammon"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkGammon, deploy again |
| "That could not be saved, so nothing was changed." | the file of the match could not be written | the log says why; the match stands as it was before the tap |
| "The dice could not be written down, so nobody has seen them. Roll again." | the same, for a roll | tap Roll again; the numbers are those thrown the first time, unless the app was closed |
| "The clocks stand as they were last saved." | the app was closed or the tablet slept in a match with clocks | tap Go on |
| "The computer's judge failed: pips and single checkers alone decided." | the network could not be used or took over 30 seconds | play on; the log says why |
| A file whose name ends in `.unread` | it was damaged and was moved aside | the rest goes on without it; the file is kept |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About and the log; the
build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of the site's list of releases, with no date.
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
- No level is called stronger than another before `cmd/strength` has shown it.
- No trade name of a commercial game or program is written anywhere; a test looks for them.
- Dice for a match are thrown in one place alone; a test looks for others.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
