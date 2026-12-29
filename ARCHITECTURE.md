# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md), the rules of the game with their sources in [RULES.md](RULES.md). The
approved screens are the golden images in `tests/fit/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | Marks take their colours from the shared `ui/theme`, pure hues, black and white; the few colours of the plain board stand in `internal/ui/theme`. The wooden board is made of pictures that keep their own | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Only a complete turn is taken: as many dice as can be used, the larger where only one can | `TestTheWorkedPositions` in `internal/domain/gammon`; `TestTheTwoMakingsAgree` in `tests/rules`, against rules written apart |
| I-7 | Dice for a match come from one place, the system's source of chance for secrets, handed in by the command | `TestOneSourceOfDice` in `tests/structural` |
| I-8 | A roll is saved before it is shown and is never thrown again | `TestStoppedBetweenDrawAndFrame` in `internal/infrastructure/kept`; `TestARollThatCannotBeSaved` in `internal/application` |
| I-9 | The nth roll of a game belongs to its nth turn, whatever is taken back | `TestTheSameRollsAgain` in `internal/domain/match` |
| I-10 | The computer chooses among turns the rules found and sees no roll but that of its turn | `TestTheComputersTurn`, `TestAnEngineThatFails` in `internal/application` |
| I-11 | An answer of the computer that belongs to a state no longer there is dropped | `TestAnEngineThatFails`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| I-12 | An action is saved before it is shown; one that cannot be saved did not happen | `TestSavedBeforeShown`; the shared `application/sitting` tests |
| I-13 | A match kept is replayed by the rules when it is read; one they refuse is set aside | `TestMatchesTheRulesDoNotKnow`, `TestADamagedGameIsSetAside` |
| I-14 | Ratings and results are worked out from the matches kept, never stored beside them | the shared `application/gamebook` tests |
| I-15 | Every page draws as its golden image; no word is cut; every place that answers a tap is large enough and lies on no other | `tests/fit` |
| I-16 | The two sides differ without their colours | `TestToldApartWithoutColour` in `internal/ui/look` |
| I-17 | InkGammon opens no network connection | `TestNoNetwork` in `tests/structural`, over everything the binary is built from |
| I-18 | No trade name of a commercial game or program is in the source or a document | `TestNoTradeName` in `tests/structural` |
| I-19 | The log names no player | `TestTheLogNamesNobody` in `internal/infrastructure/kept` |

## 2. Layers

```
internal/domain/
  gammon                    positions, rolls, steps, complete turns, why a step is not one, how a game ends
  match                     games, cube, Crawford game, points, resigning, taking back; every action as a text
  judge                     the six chances of a game; the plain count that needs no file
  network                   the network: its file, its inputs, its answers, how it learns
  cube                      chances to win a match from every score; doubling, taking, passing
  opponent                  the four levels: which turn, whether to double, take or accept
internal/application        what the app does: the Desk, which answers a tap and gives each page as a view
  sample                    the desk over stores in memory, for the tests and the pictures
  training                  the network taught by games against itself; one judge measured against another
  versus                    the levels against each other over whole matches
internal/infrastructure/
  dice                      two dice from a source of bytes
  weights                   the network that is built in
  kept                      where matches, players, notes and state are kept
internal/ui/
  look                      the three looks: board, checkers, dice and cube at any size
  theme                     the colours of the plain board
  paint                     the board and the pages that are this game's own, in both layouts, on the shared pages
  shot                      one of each kind of page, for the golden images and the pictures
cmd/inkgammon               the composition root
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the pages as pictures
cmd/train                   teaches a network
cmd/strength                plays each level against the one below it; a network against the plain count
tools/looks.py              makes the pictures of the wooden look
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/fit                   every page in both layouts, held to its golden image
tests/rules                 the rules against others written apart from them
tests/run                   the whole app on a screen that a test taps
tests/structural            the shared guards over this tree, with the trade names, the dice and the network
tests/speed                 the pages, the turns and the computer timed, to be run on the tablet
```

## 3. How it runs

### 3.1 A match as a list of texts

A match is what was done in it, each action a line: `opening 3-1`, `8/5 6/5`, `double`, `take`, `6-4`. The dice stand in the texts,
so `match.Replay` makes the same match again and throws nothing. A turn taken back stays in the list with `back to turn 12` after it;
the rolls thrown since stay in the book of their game and are given to the same turns once more. Values are never changed in place:
an action gives a new match.

### 3.2 A turn

`gammon.Begin` works out every complete turn of a roll once. A step may be made only if a complete turn goes on from it. That
answers what can move, where to, whether Done is there and which single sentence tells why not. Steps not yet confirmed are part of the state
the app keeps, not of the match; they are texts as well.

### 3.3 A roll

A tap on Roll asks the source of dice that the command handed in, the one place that reads `crypto/rand`. The numbers go into the list as an
action. The shared `sitting` writes the file and only then does the desk hold them where a page could show them. Where the file cannot be
written, the page says so and shows no number; the same numbers are written at the next tap.

### 3.4 A tap

One goroutine, the shared `ui/gameloop`, owns the desk and the screen. A frame records the places on it that answer as it is drawn, so what is
drawn and what answers cannot differ. `Desk.Do` takes the act, what came of it is saved, then the page is drawn from a fresh view. After a
step only the parts of the page that changed are shown again.

### 3.5 The computer

When it is the computer's turn the loop asks the desk for a `Job`: the position, the roll of this turn, the score and the cube. It is
decided on a goroutine of its own. The answer comes back through a channel with the job it belongs to.

`judge.Judge` is all that a judge has to be: positions in, the six chances of each out. There are two. The plain count adds up pips, points
held, walls and single checkers within reach. The network has 237 inputs, one hidden layer of 128 and six outputs. A judge that
fails, answers what cannot be or takes longer than 30 seconds gives way to the plain count; the page says so.

The Expert takes up to eight of the best turns, throws each of the 21 rolls for the other side in thought, answers it with the other's best turn
and takes the mean. Whether to double or take comes from the chances and from a table of chances to win a match at every score, which
the `cube` package works out when the app starts.

### 3.6 The network and where it came from

`cmd/train` starts from weights of chance. In each round every core plays games of the network against itself by the app's own rules and
learns from them (temporal difference learning); then all go on from the mean. Nothing of another program went into it. Its file
is plain: two lines of text, then the weights. The `network` package tells the form.

### 3.7 Clocks

A clock is worked out from the time a turn began; nothing counts down. The loop looks at it now and then and redraws the page where the
figure changed. The tablet is held awake only while a clock runs or the computer thinks. After five minutes without a touch the match
pauses.

### 3.8 What is kept

| File | Holds |
|---|---|
| `~/.config/inkgammon/state.json` | the page showing, the choices for a new match, the look, the steps not yet confirmed, the pens as they were last left |
| `~/.config/inkgammon/players.json` | the players with their names, handwriting included |
| `~/.config/inkgammon/games/` | a file for each match: who sat where, what was chosen, every action with the clocks after it, how it ended |
| `~/.config/inkgammon/notes/` | one file for the notes on each match |

Every file is written whole or not at all. One that cannot be read or that holds what the rules refuse is moved aside and
kept, its name ending in `.unread`; the front page says so.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/played`, `infrastructure/gamefiles` | a match as it is kept, whatever its rules; the files of matches and players |
| `application/gamebook`, `domain/rating` | the players with their figures and ratings, worked out from the matches |
| `application/sitting`, `domain/gameclock` | a match being played: clocks, going back, pausing, every action saved first |
| `application/gamedesk` | what every board game's app does the same: its pages, players, names, lists, questions and what it remembers |
| `ui/gameroom`, `ui/gamepage`, `ui/spots` | every page that is the same in such an app; the head and foot of a page, buttons, signs, the menu; what is drawn is what answers |
| `ui/gameloop` | the run: turns, taps, the pen, the clock and the computer beside them |
| `application/notebook`, `ui/writing`, `domain/ink`, `infrastructure/notebooks` | notes by hand; names written by hand |
| `ui/keys`, `domain/letters` | a name typed |
| `infrastructure/launch`, `statefile`, `awake`, `genicon`, `pngfile` | the start, the state kept, staying awake, the launcher icon, the pictures |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, About and the licence |
| `testkit`, `testkit/deskkit`, `archtest` | golden images, the fake screen with a whole app on it, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| What a match is kept as | the texts of its actions | positions | the dice and all that was taken back stay in the record; a reader can check it |
| What is legal | worked out as whole turns before the first step | checked step by step | a step that would waste a number has to be refused at once |
| Where dice come from | a source handed in by the command | a call where they are needed | a test hands in its own; nothing else can throw |
| The computer's judgement | a network of the app's own, run in Go | GNU Backgammon beside the app; a network of others | one binary, no second program, no socket, no terms of others |
| Look ahead | one roll, for the Expert alone | two rolls | a second one multiplies the positions to judge by several hundred |
| Threads of the computer | one | three of the four cores | taps and drawing keep the others |
| The chances to win a match | a table worked out at the start | a printed table | nothing is copied; it holds for the network that plays |
| The computer's matches | change no rating | rated | its strength has not been measured against people |
| A rating | worked out from the matches each time | a figure kept with the player | the two could come to disagree |
| The wooden look | pictures made by a script | drawn as the app runs | wood takes the tablet too long to work out |
| A look whose picture is missing | high contrast stands in | the app stops | a match can go on without wood |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
