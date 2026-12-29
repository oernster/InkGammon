# InkGammon

Backgammon for the eInk reMarkable Paper Pro device

![A turn in landscape: a wooden board with dark and pale checkers; the checker chosen has a yellow ring, the point it can go to a green mark, the checker it can hit a red one](docs/inkgammon-choose-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkgammon-trying-portrait.png).*

Backgammon by the whole rules, for two people at one tablet or for one against the computer. The board fills the screen and looks
like an object. The app knows every turn a roll allows, keeps the score and waits for as long as you like: put the tablet down in the
middle of a turn and go on another day.

> **Commercial licences available.** InkGammon is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes a quiet game with no sound, no advert and no clock they did not ask for.

![The front page in landscape: a match to go on with beside New game, Saved games, Players, Looks and How to play](docs/inkgammon-front-landscape.png)

## Who it is not for

- An unmodified tablet.
- Anyone who wants to play somebody on another tablet: both players sit at this one.
- Anyone who wants to throw dice of their own. The app throws them; numbers cannot be typed in.
- Anyone who wants to be told which turn was best. This release does not analyse a match.
- Anyone who plays for money. There are no stakes, no session without a length and no Jacoby rule.
- Anyone who wants to see checkers slide or dice roll. The panel is slow, so what changed simply appears in its place.

## What it does

- **Whole turns only:** a checker that can move is marked, then where it can go and what it would hit. A turn that wastes a number you
  could have played is not taken; the app says why.
- **Dice** from the tablet's own source of chance for secrets. A roll is saved before it is shown and is never thrown again. The
  Turns page lists every roll of the game.
- **Matches** to any length from 1 to 25 points with the doubling cube, gammons, backgammons and the Crawford game. One
  single game without the cube is there too.
- **The computer** at four levels, with the same dice as you. It plays, doubles and answers a double. It never resigns; it accepts a
  resignation only where nothing worse can still happen.
- **Taking back:** a step at any time before Done. A whole turn goes back when the other player agrees; its roll stays and so do
  those that came after it.
- **Try a turn:** lay up to three turns with the same roll beside each other. The match itself stays as it is.
- **Clocks,** if you want them: a time for each point of the match with some seconds free in each turn. They start at none.
- **Casual or rated.** A rated match is for two named players and allows neither taking back nor trying.
- **Players** with names written by hand or typed, their results against people and against each level, a local rating.
- **Saved games** all kept, found by player, opponent, length and kind, played through turn by turn. An unfinished match can be deleted; a
  finished one stays.
- **Three looks:** wood, a plain one in cream and green, one with blue and yellow checkers. One side has a ring and the other a dot, so nobody
  needs the colours. The dice can show figures in place of spots.
- **Notes by hand** on a game that is over.
- **How to play** in eight short pages.
- **Turns with the tablet** between a landscape and a portrait layout. If you sit facing each other, the page can turn to whoever moves.

![The computer thinking: its roll lies on the board and a button lets you have it play now](docs/inkgammon-computer-landscape.png)

Every action is saved before it is shown. A clock is drawn again once a minute, more often near its end, so the figure on the page
lags behind; the time that counts does not. When nobody has touched the tablet for five minutes a match with clocks pauses.

A rating is worked out on this tablet from its own matches. It says nothing beyond them. Matches against the computer change no rating.

It asks for no account, uses no AI service and never opens a network connection.

## How strong the computer is

| Matches to 1 point, 5,000 for each pair | Won by the stronger |
|---|---|
| Intermediate against Beginner | 85.4% |
| Advanced against Intermediate | 67.7% |
| Expert against Advanced | 60.6% |

That is how the levels stand to each other. How any of them does against people or against other programs was not measured. Beginner and
Intermediate count pips, points and single checkers; Advanced and Expert judge with a small network that learned from games against
itself alone. It was made for this app, is built in and works on the tablet with nothing else running.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| The computer's judgement | a network taught by the app's own rules; `cmd/train` teaches it, `cmd/strength` measures it |
| The rules | the pages of the U.S. Backgammon Federation and others; [RULES.md](RULES.md) names each |
| Board, checkers and dice | drawn for InkGammon; [SOURCES.md](SOURCES.md) lists every picture |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkGammon/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkGammon and press Install.
4. Open AppLoad on the tablet and start InkGammon.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkGammon.git
Set-Location InkGammon
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkGammon.git
cd InkGammon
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
- [RULES.md](RULES.md): the rules of the game, each with the page it was read on
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkGammon takes about 10 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Your matches and notes are kept as well and grow slowly: a match to 5 points without clocks took 8 to 24 kB when measured. Notes by hand
come on top. It does not watch the room left, so about 50 MB free is a sensible amount.

## Supporting the project

InkGammon is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkGammon" width="120"></a>

## Licence

© Oliver Ernster. InkGammon is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts keep their own terms.
[NOTICE.md](NOTICE.md) says what each licence covers. InkGammon is not connected with any federation or any other backgammon program.
