# InkGammon: Requirements

What InkGammon does, rule by rule. Phase 1 is built except where a rule says that it is not; Appendix C names the test behind each of
its rules. Phases 2 and 3 are written down but not built, so nothing in the app does what they say. The rules of play stand in
[RULES.md](RULES.md) with the page each was read on; `R-12` means a line there. `P-02` means a worked position in Appendix A.

## 1. Introduction

### 1.1 Purpose

A backgammon board for the reMarkable Paper Pro: two people at one tablet or one person against the computer, by the whole rules, with
matches, the doubling cube and dice that are fair and can be shown to be. Later releases add analysis, a review of finished matches, the
sums behind the dice and lessons. The rules, the computer opponent and all pictures are built in.

### 1.2 Intended audience

Whoever plays on the tablet and whoever builds and maintains the app.

### 1.3 Scope

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | The whole game for two people and against the computer: complete legal turns, saved dice, cube, matches with the Crawford game, clocks, taking back, trying a turn, players with results and a local rating, saved games, three looks, how to play |
| 2 | 1.1.0 | Analysis of a position, positions set up by hand, review of a finished match, dice statistics, copies out and in |
| 3 | 1.2.0 | The laboratory of chances, lessons, puzzles, opening rolls, words, history |

Won't this time:

- A playable variant from another country (tavla, portes, plakoto, fevga, long backgammon): no rules page for any was read yet (Q-7).
- Automatic doubles, beavers and raccoons: optional and never used in a match (R-44).
- A second bank of clock time.
- A session, games without a length to reach, with or without the Jacoby rule (FR-061).
- Board and checkers chosen apart from each other (FR-092).
- Deleting a finished match: results and ratings are worked out from it (FR-087).
- A rating that counts the length of a match: the plan leaves it for later.
- A performance rating like that of other programs: a formula has to be found that may be used and can be explained.
- Drag and drop: two taps do the same; the panel cannot follow a finger.

Out of scope (decided, not deferred):

- Money, stakes, betting, payments; advice on any of them.
- Play over a network, accounts, telemetry, help from a server.
- Typing in the numbers of real dice during a match: a rolled number then has no record behind it.
- A draw: backgammon has none. A game two people stop is abandoned and scores nothing (FR-063).
- A second chance at a roll of any kind (section 3.4).
- Animation of dice, checkers or cube; sound.
- Choosing the layout by hand: it follows the way the tablet is held (FR-006).
- Any claim that the dice favoured someone.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro |
| Point | One of the 24 triangles, numbered from the side of the player named: 1 is deepest in that player's home board. Point p of one player is point 25 - p of the other |
| Checker | One of the 15 pieces of a player |
| Blot | One checker alone on a point |
| Bar | Where a checker that was hit waits to enter |
| Off | Borne off the board for good |
| Step | One checker moved by one die |
| Turn | All the steps one player makes with one roll |
| Complete turn | A turn the rules allow as a whole: as many dice as can be used, by R-12 to R-14 |
| Final position | Where all checkers stand after a complete turn. Two orders of the same steps may end in one |
| Roll | Two numbers thrown for one turn; for the first turn of a game, one by each player |
| Book of rolls | The numbered list of every roll of one game: the nth roll belongs to the nth turn |
| Cube | The doubling cube. Its value is 1 while it shows 64 in the middle |
| Dead cube | A cube that can bring its player nothing more: winning at its present value already wins the match |
| Contact | Some checker of each player still has to pass one of the other's: the highest points held by the two add up to more than 25, the bar counting as 25 |
| Match | Games played until a player has the points agreed |
| Rated | A match whose result changes the local ratings |
| Casual | Any other game |
| Pips | Points still to go; the count of a side is the sum over its checkers, 25 for one on the bar |
| Engine | The part that judges positions for the computer opponent, later for the analysis as well. It never judges what is legal |
| Plain count | The engine that adds up pips, points and single checkers and needs no file |
| Network | The engine that was taught by games against itself |
| Yardstick | GNU Backgammon run on a computer, to measure the engine and check the rules. It was not run so far |
| Equity | Expected points of a game for the player named, from -3 to 3 times the cube |

### 1.5 References

- RULES.md beside this file, with the editions chosen
- GNU Backgammon manual, read in the copy of the Internet Archive: <https://www.gnu.org/software/gnubg/>
- InkBoard: REQUIREMENTS.md section 2.3 (the tablet), FR-030 (turning), NFR-COLOUR-002
- reMarkablePro-common: ARCHITECTURE.md section 2
- ISO/IEC/IEEE 29148:2018

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through `reMarkablePro-common`. These shared pieces are used as they
are and not specified here: players, game clocks, taking back with the other player's agreement, trying a move in a branch, saved games with
their list, the page for a new game, the corner menu, turning, keys, the notebook, atomic saving, the awake lock, About and Licence. What
follows says only what InkGammon needs of them.

### 2.2 User classes

| Class | Needs |
|---|---|
| Two people at one tablet | A board both can read, a turn nobody can get wrong, dice nobody doubts |
| One person against the computer | An opponent of a chosen strength that uses the same dice |
| A learner | Why a step is not allowed, how the rules go |

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one surface of 1620 x 2160, four Cortex-A53 cores at up
to 1.8 GHz, about 1.4 GB of free memory. A full redraw takes about half a second. The tablet sleeps seconds after the last touch and every
program stands still until it wakes.

The engine is part of the app (section 3.7): one binary, no second program, no socket.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkGammon"; its folder is
  `/home/root/xovi/exthome/appload/inkgammon`.
- C-2: All application files live under `/home`.
- C-3: ui → application → domain ← infrastructure, held by structural tests; domain and application at 100% coverage.
- C-4: The application is written in Go, the engine included.
- C-5: The rules are pure domain code with no clock, no chance and no file in them. No engine decides what is legal.
- C-6: Code a second app needs lives in `reMarkablePro-common`.
- C-7: No user-specific data in source, documents or tests.
- C-8: No picture, network, table or text is released until its terms allow it to be passed on, commercially as well.

### 2.5 Assumptions and dependencies

| ID | Assumption | State |
|---|---|---|
| A-1 | Two shades of checker on wood can be told apart on the panel | Not checked on a tablet. The marks, a ring and a dot, tell them apart without it |
| A-2 | Redrawing a few points of the board alone takes less than the half second of a full redraw | Not timed for this board |
| A-3 | A clock that runs on in sleep can be read by an app on the tablet | The app counts by the wall clock, which does. Not tried asleep with this app |
| A-4 | After the rename, syncing the folder makes a saved roll outlast a power cut | The shared write does both. No power cut was tried |

## 3. Requirements

Priorities use MoSCoW. A Must is what the release cannot be made without. "The other player" is the computer in a game against it. Every
requirement that keeps something has FR-004 as its failure path.

### 3.1 Phase 1: the whole app

**FR-001 Front page** (Must, phase 1)
InkGammon shall show a front page with one tile for each part in that release.
Acceptance: 1.0.0 shows New game, Continue, Saved games, Players, Looks and How to play; Continue is missing while no match is unfinished, Saved
games while none is kept.

**FR-002 Open where it was** (Must, phase 1)
When InkGammon starts while a game is unfinished, it shall open on that game in the state last saved.
Acceptance: stopped after a roll of 6-4 with one step tried, it opens showing 6-4 and that step.

**FR-003 Save each action** (Must, phase 1)
When a player rolls, moves a step, takes a step back, confirms a turn, offers, takes, passes, resigns or answers a request, InkGammon shall
save the game before it shows the result.
Acceptance: a store that records its order shows a save before each frame, for each action named.

**FR-004 An action that cannot be saved** (Must, phase 1; the failure path of FR-003)
If a save fails, then InkGammon shall say so on the board and stay in the state before the action.
Acceptance: with the folder read-only, a confirmed turn leaves the turn unconfirmed and the words are shown.

**FR-005 A saved game that cannot be read** (Should, phase 1; the failure path of FR-002)
If a saved match cannot be read or holds what the rules refuse, then InkGammon shall set its file aside, say so on the front page and offer the rest.
Acceptance: a file cut in half is still in the folder under another name; the other matches open. The match cannot be named: its names are in the file.

**FR-006 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkGammon shall draw what is showing again in the landscape or portrait layout with its state unchanged.
Acceptance: a test per screen turns a fake screen in the middle of a turn, then taps a point of the new layout.

**FR-007 Corner menu** (Must, phase 1)
InkGammon shall offer About, Licence, Close InkGammon and Back in the shared corner menu.
Acceptance: Close during a turn, then a start, shows the same turn.

**FR-008 No way to nowhere** (Should, phase 1)
If a button would do nothing in the present state, then InkGammon shall leave it out.
Acceptance: a test taps each button of the pages of a match and of the others and finds that something changes. Arrows and steppers at their end stay, in grey.

**FR-009 How to play** (Must, phase 1)
InkGammon shall explain on pages with drawn boards the start, the way each side goes, hitting, entering, using both dice, the larger number,
bearing off, gammon and backgammon, the cube and the Crawford game.
Acceptance: each page's board is a worked position of Appendix A that the rules code plays.

**FR-010 Notes by hand** (Could, phase 1)
When a player taps Notes at the end of a game or while playing one through, InkGammon shall open the shared notebook for that match.
Acceptance: a note is there after a restart; a list of matches has no Notes.

**FR-011 Signs with their key** (Should, phase 1)
InkGammon shall explain on the same page every mark and number drawn on a board.
Acceptance: a test finds words for each sign that the frame holds.

### 3.2 Phase 1: a new game

**FR-012 New game** (Must, phase 1)
When a player taps New game, InkGammon shall show one page that asks who plays, for how many points and with which options, filled in as last chosen.
Acceptance: after a match to 5 the page opens on 5; one tap on Start begins.

**FR-013 Who plays** (Must, phase 1)
InkGammon shall offer two people at the tablet or one person against the computer.
Acceptance: either starts without a name being written; the names are then Player 1 and Player 2, Guest or Computer.

**FR-014 Length** (Must, phase 1)
InkGammon shall offer a match to 1, 3, 5, 7, 9 or 11 points and any other whole number from 1 to 25.
Acceptance: 25 is taken; at 25 the arrow up is grey.

**FR-015 One game without the cube** (Should, phase 1)
Where a player chooses One game, InkGammon shall play a single game with no cube.
Acceptance: no Double is ever shown; the result still names a gammon.

**FR-016 Colours** (Must, phase 1)
InkGammon shall let the players choose the colours, have them drawn by chance or swap those of the last game, beside a line which says that the
dice decide who starts, not the colour.
Acceptance: with colours swapped, the opening roll still decides.

**FR-017 Rated or casual** (Should, phase 1)
InkGammon shall ask whether a match is rated and show beside the choice what a rated match leaves out: taking back turns, trying turns.
Acceptance: Rated is offered only for a match between two named players.

**FR-018 Unfinished games stay** (Should, phase 1)
When a new game starts while another is unfinished, InkGammon shall keep the other in Saved games.
Acceptance: three unfinished games are each opened again at their own state.

### 3.3 Phase 1: the rules

**FR-020 The start** (Must, phase 1)
InkGammon shall start each game with the 15 checkers of each player as in R-01.
Acceptance: each side counts 167 pips; the position's ID in the form of GNU Backgammon is `4HPwATDgc/ABMA`.

**FR-021 The opening roll** (Must, phase 1)
When a game starts, InkGammon shall throw one die for each player; the player with the higher one makes the first turn with those two numbers.
Acceptance: Player 1 throws 3 and Player 2 throws 5: Player 2 plays 5-3 with no further roll.

**FR-022 Equal opening dice** (Must, phase 1; the other path of FR-021)
If the opening dice are equal, then InkGammon shall throw both again and keep every throw in the record.
Acceptance: 4-4, 2-2, 6-1 gives one first turn with 6-1 and three throws in the record.

**FR-023 Steps** (Must, phase 1)
InkGammon shall allow a step only by one die, towards the player's own lower points, onto a point with fewer than two opposing checkers.
Acceptance: P-12 and P-13.

**FR-024 Hitting** (Must, phase 1)
When a step lands on a blot, InkGammon shall put that checker on the bar.
Acceptance: P-14; the hit stays when the hitter moves on.

**FR-025 Entering** (Must, phase 1)
While a player has a checker on the bar, InkGammon shall allow that player no other step than entering.
Acceptance: P-07 to P-11.

**FR-026 Complete turns only** (Must, phase 1)
InkGammon shall accept as a turn only one that uses as many dice as any legal order of steps could use.
Acceptance: P-02, P-05 and P-18; the turns found equal those of Appendix A for all 28 positions and all 21 rolls from the start.

**FR-027 The larger number** (Must, phase 1)
Where either of two different numbers can be played but not both, InkGammon shall accept only the larger.
Acceptance: P-03 and P-28 allow 24/18 alone; P-04 allows the 4 because the 6 has no step.

**FR-028 Bearing off** (Must, phase 1)
While all of a player's checkers in play are in the home board, InkGammon shall allow bearing off by R-19 to R-21.
Acceptance: P-15 to P-21 and P-25.

**FR-029 No step possible** (Must, phase 1)
If a roll allows no step, then InkGammon shall say why and offer Go on as the only action of the turn.
Acceptance: P-10 shows "No step: every point of the home board is closed."; P-06 shows "No step: neither the 6 nor the 4 can be played."

**FR-030 The end of a game** (Must, phase 1)
When the last checker of a player is borne off, InkGammon shall end the game with no further step asked for and name it single game, gammon or
backgammon by R-30 to R-32.
Acceptance: P-22 to P-24 end with dice unused; the results of table A.3 hold.

**FR-031 No impossible board** (Must, phase 1)
InkGammon shall refuse any position in which a side's checkers on the board, on the bar and off are not 15 or both sides hold one point.
Acceptance: 10,000 games of random legal turns, each position checked after each step.

### 3.4 Phase 1: the dice

The order is fixed: a player taps Roll, two numbers are drawn, they are written into the book of rolls and the write is made to last. Only
then does a frame with them exist. Nothing else in the app can draw a number for a game.

**FR-032 Where the numbers come from** (Must, phase 1)
InkGammon shall draw each die of a game on its own from the system's random source for secrets, each of the numbers 1 to 6 equally likely, with
nothing else having a say: no score, no strength, no earlier roll.
Acceptance: given each of the 256 values of one byte in turn, the mapping gives each number 32 times and draws again for the other 64. (Go's
`crypto/rand.Int` was read to do this.) A source test finds no other random package in the match code.

**FR-033 Saved before it is seen** (Must, phase 1)
When a player taps Roll, InkGammon shall save the roll in its place in the match before any frame holds it.
Acceptance: the app is stopped after each action and started again; the roll last shown is there and no die is thrown for it once more.

**FR-034 A roll that cannot be saved** (Must, phase 1; the failure path of FR-033)
If the roll cannot be saved, then InkGammon shall show no number of it, say that the dice could not be written down and offer Roll again.
Acceptance: with a store that fails, neither the page nor its words hold the numbers.

**FR-035 A save that answers badly** (Must, phase 1; the second failure path of FR-033)
If a save reports an error, then InkGammon shall keep the numbers thrown, unseen, for the next tap on Roll in that turn. Started again, it goes by the file.
Acceptance: after an error the next Roll gives the first numbers and a counting source shows one draw.

**FR-036 Never thrown again** (Must, phase 1)
InkGammon shall keep one roll for each turn of a game, unchanged by taking back a step, starting the app again, turning the tablet, trying a turn
or opening a saved game.
Acceptance: a counting source shows one draw for a turn in which all five are done.

**FR-037 One roll for every turn** (Must, phase 1)
When a turn begins, InkGammon shall have dice thrown for it also when the player is shut out and can use none, so that the nth roll always
belongs to the nth turn.
Acceptance: P-10 takes a roll and a tap on Go on; the next player's roll has the next number in the book.

**FR-038 Practice dice are another kind** (Must, phase 1)
InkGammon shall keep dice chosen by hand or simulated as a kind of their own that no game accepts.
Acceptance: phase 1 has no such dice. A source test finds one place alone where dice for a match are thrown.

**FR-039 The book of rolls** (Should, phase 1)
InkGammon shall show the rolls of a game in order, opening ties among them, each with its player; rolls not used say so.
Acceptance: ties stand before the first turn; a turn not yet made says "to be played"; no roll of a turn still to come is listed.

### 3.5 Phase 1: playing a turn

**FR-040 A step in two taps** (Must, phase 1)
When a player taps a point with a checker that can move and then one of the marked points, InkGammon shall move the checker there. A tap
anywhere in the column of a point counts as a tap on it.
Acceptance: in P-14 a tap on 10 marks 8 and 5; a tap on 5 shows the hit.

**FR-041 Marks** (Must, phase 1)
InkGammon shall mark which checkers can move, which one is chosen, where it can go and what would be hit, each by a shape of its own as well as
a colour.
Acceptance: greyscale review of the golden images; in P-02 only the checker on 24 is marked.

**FR-042 Why not** (Should, phase 1; the failure path of FR-040)
If a player taps a checker or a point that cannot be used, then InkGammon shall say why in one sentence and change nothing.
Acceptance: a tap on 13 in P-02 shows "After 13/7 the 4 could not be played. Both numbers have to be used."

**FR-043 Both dice with one checker** (Could, phase 1)
Where one checker can go on with the second die and every way there hits the same, InkGammon shall also mark the point it would reach.
Acceptance: P-28's board without its closed 14 point offers no single tap to 14, since only one way hits.

**FR-044 Taking a step back** (Must, phase 1)
Until the turn is confirmed, InkGammon shall offer Step back and Start again, with the same dice and with every hit undone; neither counts as help.
Acceptance: three steps of a 3-3 and three steps back give the position at the roll, bar and off included.

**FR-045 Confirming** (Must, phase 1)
While the steps made form a complete turn, InkGammon shall offer Done; only Done ends the turn.
Acceptance: Done is missing after one of two playable steps; after Done the other player's side is asked to act.

**FR-046 Only one way** (Could, phase 1)
Where a roll has one final position alone, InkGammon shall offer Play it, which makes all the steps and leaves Done to the player.
Acceptance: P-02 offers it; P-01 with its 16 final positions does not.

**FR-047 The last turn** (Should, phase 1)
InkGammon shall show the last turn of each side in words and mark on the board where its checkers came from and went.
Acceptance: "6-4: 24/18 18/14" reads under the board; a hit has a star, whose key stands on the page of turns. The last turn is that of the side before.

**FR-048 More checkers than fit** (Must, phase 1)
Where more checkers stand in a place than fit there, InkGammon shall draw as many as fit and write their number on the outermost, on a point from six on.
Acceptance: seven on the 6 point show five checkers and 7.

**FR-049 Pips** (Should, phase 1)
InkGammon shall show the pips of each side.
Acceptance: 167 each at the start; a checker on the bar adds 25.

**FR-050 The board turned for the second player** (Should, phase 1)
Where two people choose it, InkGammon shall turn the board to the player whose turn it is after Done; otherwise it stays.
Acceptance: the same tap place means point 6 for either player when turned; the saved position is equal with and without.

**FR-051 Who has to do what** (Must, phase 1)
InkGammon shall say in one line above the buttons which player has to decide and what.
Acceptance: a test finds a line of its own for each state of section 3.15.

**FR-052 Numbers of the points** (Should, phase 1)
InkGammon shall write the numbers of the 24 points as the player to move counts them.
Acceptance: both sides, both layouts and the turned board each show 1 at the player's own deepest point.

### 3.6 Phase 1: cube and match

**FR-053 Offering a double** (Must, phase 1)
When a player who may double taps Double before rolling, InkGammon shall ask the other to take or pass, with the value now and the value offered.
Acceptance: the first offer reads "from 1 to 2".

**FR-054 Taking and passing** (Must, phase 1)
When the other player answers an offer, InkGammon shall give a taker the cube at twice its value with the roll still the offerer's; a pass shall
end the game at the value before the offer.
Acceptance: a cube at 2 offered at 4: passed, it gives 2 points; taken, it stands at 4 with the taker.

**FR-055 When there is no double** (Must, phase 1; the other path of FR-053)
If a die of the turn has been thrown, the other player owns the cube, the game is the Crawford game or the cube is dead for the player, then
InkGammon shall offer no Double.
Acceptance: at 3 points in a match to 5 the owner of a cube at 2 sees no Double; at 2 points the same player does.

**FR-056 The Crawford game** (Must, phase 1)
InkGammon shall play the first game after either player is exactly one point from the match without the cube, once in a match, with the words
"Crawford game" under the title.
Acceptance: table A.4: game 4 has no cube, games 5 and 6 have it. In a match to 1 there is no cube at all.

**FR-057 Points** (Must, phase 1)
When a game ends, InkGammon shall add 1, 2 or 3 times the cube to the winner's score and end the match once the length is reached, showing the
points as won.
Acceptance: a gammon with the cube at 2 at 4 of 5 shows "8 of 5" and the match is over; the record holds 4 points for that game.

**FR-058 The next game** (Must, phase 1)
When a game of an unfinished match ends, InkGammon shall offer the next with the board set anew, the cube in the middle and a new book of rolls.
Acceptance: the score, the Crawford state and the clocks are those saved at the end of the last game.

**FR-059 Resigning** (Should, phase 1)
When a player resigns a single game, a gammon or a backgammon, InkGammon shall ask the other player to accept. In a rated match
resigning is there only without contact (R-45).
Acceptance: accepted at gammon with the cube at 2, the winner gets 4.

**FR-060 A resignation refused** (Should, phase 1; the other path of FR-059)
If the other player refuses, then InkGammon shall go on from the same state with the cube as it was. The computer
refuses a level when a worse loss can still happen.
Acceptance: with none borne off and contact, the computer accepts only a backgammon; with one borne off, a single game.

**FR-061 A session** (Could; not built, no release has it)
Where a player chooses a session, InkGammon shall count points with no length to reach; the Jacoby rule may be turned on and is then written on
the board.
Acceptance: with the rule on, a gammon with the cube untouched gives 1; with a cube taken at 2 it gives 4. A match never offers the rule.

**FR-062 The value on the cube** (Must, phase 1)
InkGammon shall draw the cube on its owner's side with its value in digits and say under the board that the 64 in the middle counts 1.
Acceptance: a cube taken at 2 lies on the taker's side with a 2 and words that say whose it is.

**FR-063 A game abandoned** (Should, phase 1)
When both players agree to stop, InkGammon shall keep the match as stopped with no winner and no rating. It is asked for in the corner menu.
Acceptance: the page asks both; against the computer the player alone decides.

### 3.7 Phase 1: the computer

What the app needs of the engine:

| Given | Answered |
|---|---|
| A position with side to move, cube, owner, score, length, Crawford state | The six chances: win, gammon, backgammon, lost, lost gammon, lost backgammon |
| The same with a saved roll and the list of final positions the rules found | An order of them, each with its value |
| The same before a roll, for a player who may double | Double or roll |
| The same with an offer on the table | Take or pass |
| Stop | An end within 500 ms, with the best so far |

**FR-064 A turn by the computer** (Must, phase 1)
When it is the computer's turn, InkGammon shall draw and save the roll exactly as for a person, then choose among the complete turns that the
rules found and show the turn with its marks.
Acceptance: a source test finds one place alone where dice are thrown; the engine's request for a turn holds that turn's roll alone.

**FR-065 An answer that is not a turn** (Must, phase 1; the failure path of FR-064)
If the network cannot be read, gives chances that cannot be, breaks down or does not answer in 30 seconds, then InkGammon shall decide by the plain
count, say so and log why. A network that could not be read at the start is told in the log alone.
Acceptance: engines that answer rubbish, hang, stop or answer for an older state each leave a legal turn and an unhurt match.

**FR-066 Four strengths** (Should, phase 1)
InkGammon shall offer four strengths, saying beside them that each is approximate, that none is a rating and that all have the same dice.
Acceptance: over at least 1,000 matches to 1 point between neighbours on a computer, with the dice shared both ways, the higher one wins more beyond twice
the standard error; the shares are written in About. Measured over 5,000 each: 85%, 68% and 61%.

**FR-067 The computer and the cube** (Should, phase 1)
When the computer may double or is offered a double, InkGammon shall have it decide from its chances and the score.
Acceptance: it passes at a chance of 5% without gammons in a game where 25% is needed; it takes at 40%.

**FR-068 While it thinks** (Should, phase 1)
While the computer thinks for longer than 2 seconds, InkGammon shall say so and offer Play now, which takes the best turn so far.
Acceptance: a slow engine; the tap leads to a turn within 1 second.

**FR-069 Awake while it thinks** (Must, phase 1)
While an engine search runs, InkGammon shall hold the tablet awake with the shared `awake` and let go when the search ends.
Acceptance: the shared count of holds is 0 after an answer, a stop and a failure.

### 3.8 Phase 1: clocks, taking back, trying

**FR-070 Match clock** (Should, phase 1)
Where the players choose a clock, InkGammon shall give each 2 minutes for every point of the length with 12 seconds free in each turn; both
figures may be changed. A decision on the cube is charged to whoever has to make it.
Acceptance: length 5 gives 10 minutes; a turn of 15 seconds costs 3.

**FR-071 Time is up** (Should, phase 1; the end of FR-070)
If a player's time runs out, then InkGammon shall end a rated match as lost by that player; in a casual one it asks the other whether
to end it so or to go on without clocks.
Acceptance: the record says "lost on time"; between games no clock runs.

**FR-072 Clocks and sleep** (Should, phase 1)
While the tablet sleeps in a game with clocks, InkGammon shall count the time by the clock that runs on in sleep; while the app is closed it
shall stop both clocks and mark the pause in the record.
Acceptance: a fake clock that jumps 40 seconds in sleep costs 28 seconds in a new turn.

**FR-073 Clocks on this panel** (Should, phase 1)
InkGammon shall redraw a clock at each action and once a minute, once every 10 seconds of its last minute. The time of the
computer's search is charged to no person.
Acceptance: a test with a fake clock counts the frames in 5 minutes.

**FR-074 Taking back a turn** (Should, phase 1)
When a player asks to take back a confirmed turn, InkGammon shall ask the other player to agree, naming the turns that would go and
the rolls that will come again. The computer always agrees.
Acceptance: "Back to 6-4. After it come 3-1 and 5-5 again." The page of turns goes further back, to any turn of a person that FR-078 allows.

**FR-075 Not agreed** (Should, phase 1; the other path of FR-074)
If the other player refuses, then InkGammon shall go on from the same state with the clocks as they stood when asked.
Acceptance: position, cube, clocks and book of rolls are equal before and after.

**FR-076 Back to the roll, never before it** (Must, phase 1)
When a turn is taken back, InkGammon shall return to the moment after that turn's roll, with position, cube, bar, off and clocks of that moment.
Acceptance: the player sees the same 6-4 and no Double.

**FR-077 The same rolls again** (Must, phase 1)
While a turn has a roll in the book from before a turn was taken back, InkGammon shall give that turn that roll. Only a turn whose number
the book does not hold has new dice.
Acceptance: rolls 12 to 15 are 6-4, 3-1, 5-5, 2-1; back to turn 12, four turns otherwise played get the same four; turn 16 draws. A counting source shows one draw.

**FR-078 Not past the cube or the end** (Should, phase 1)
If an answer to a double or the end of a game lies between, then InkGammon shall offer no way back past it.
Acceptance: after a take, the turns before it cannot be reached; an offer nobody has answered may be withdrawn if the other agrees.

**FR-079 What taking back costs** (Must, phase 1)
In a rated match InkGammon shall offer neither taking back nor trying a turn; both players may make the match casual for good, after which both
are there.
Acceptance: the match stays casual after a restart; its result changes no rating.

**FR-080 Trying a turn** (Should, phase 1)
When a player taps Try in a casual game, InkGammon shall open a copy of the turn with the same dice on a board marked "Trying" that keeps up to
three final positions to compare.
Acceptance: each is shown with the other side's pips and the player's own single checkers; the match kept is the same.

**FR-081 Out of trying** (Should, phase 1)
When a player chooses one of the tried turns, InkGammon shall lay it on the real board as steps not yet confirmed.
Acceptance: Back to match changes nothing; Play this turn lays the steps and leaves Done to the player.

### 3.9 Phase 1: players and saved games

**FR-082 Players** (Must, phase 1)
InkGammon shall keep players with a name each through the shared players; who chooses none plays as a guest.
Acceptance: a new name leaves the results where they were.

**FR-083 Results** (Should, phase 1)
InkGammon shall show for a player matches and games won and lost, points, gammons and backgammons, to be narrowed to one opponent or one length.
Acceptance: two matches of known result give the numbers a test names; a win by a pass counts no gammon.

**FR-084 Rating** (Should, phase 1)
When a rated match ends, InkGammon shall change both ratings once: start 1200, K 32, expected score 1/(1 + 10^((other - own)/400)). Each is called
local wherever it is shown, with the number of matches beside it.
Acceptance: 1200 beats 1200: 1216 and 1184. 1300 beats 1200: 1311.52 and 1188.48. A restart at any point gives the change once.

**FR-085 No rating** (Should, phase 1; the other path of FR-084)
If a match was against the computer, with a guest, casual, abandoned or copied in, then InkGammon shall leave the ratings as they are and say why.
Acceptance: a test for each but the last, which waits for phase 2.

**FR-086 Saved games** (Must, phase 1)
InkGammon shall list unfinished and finished matches with players, length, kind and score, the latest first; a tap opens one. No day is kept, so none is shown.
Acceptance: a finished match opens for reading and cannot be played on.

**FR-087 Deleting a game** (Should, phase 1)
When a player deletes an unfinished match, InkGammon shall ask first and say what goes with it. A finished one is not deleted.
Acceptance: No leaves the match as it was.

**FR-088 Turn by turn** (Could, phase 1)
InkGammon shall step through a finished match by turn and by game with its rolls and cube.
Acceptance: the last board equals the one saved at the end.

### 3.10 Phase 1: looks

**FR-090 Three looks** (Must, phase 1)
InkGammon shall offer a wooden board with wooden checkers, a plain one in cream and green and one called Colour: points of cyan and white, checkers of blue and yellow.
Acceptance: golden images of a match in each look and layout.

**FR-091 Told apart** (Must, phase 1)
InkGammon shall draw the checkers of the two players with different marks on them as well as different colours, in every look.
Acceptance: a test tells the two apart by grey alone in each look.

**FR-092 Board and checkers apart** (Could; not built, no release has it)
InkGammon shall let board and checkers be chosen apart on a board shown with checkers, with the words "hard to tell apart" at a pair below a contrast of 3 to 1.
Acceptance: a test over every pair names those with the words.

**FR-093 A picture that is missing** (Should, phase 1; the failure path of FR-090)
If a look cannot be read, then InkGammon shall draw the look Colour (it needs no picture) and log why.
Acceptance: with the file damaged, the match goes on.

**FR-094 Dice in digits** (Could, phase 1)
Where a player chooses it, InkGammon shall draw digits on the dice in place of pips.
Acceptance: the golden images hold dice with figures.

### 3.11 Phase 2: analysis and review

FR-002 to FR-008 and FR-011 hold for every page of phases 2 and 3. Each page is drawn in both layouts for approval before it is built.

**FR-100 Analyse a position** (Must, phase 2)
When a player opens Analyse from a finished match, a casual game or a position set up, InkGammon shall judge a copy of it with roll, cube, score and Crawford state.
Acceptance: the game's file is unchanged; the page names each of them.

**FR-101 The turns side by side** (Must, phase 2)
InkGammon shall list the final positions of a roll in order of their value, each with the difference to the first; a tap shows it on the board.
Acceptance: the opening 4-2 has 18 before any is left out; the page says how many are shown.

**FR-102 Six chances** (Should, phase 2)
InkGammon shall show the six chances of single, gammon and backgammon won and lost so that they do not overlap, with their sum.
Acceptance: an engine that says win 60%, gammon or better 20%, backgammon 2% gives 40, 18 and 2. The rounded six add to 100.

**FR-103 Chances that cannot be** (Should, phase 2; the failure path of FR-102)
If the engine's chances contradict one another, then InkGammon shall show none of them and say so.
Acceptance: gammons above wins.

**FR-104 The cube judged** (Must, phase 2)
Where a double is legal, InkGammon shall show the value of rolling on, of a double taken and of a double passed, with the one it would choose.
Acceptance: no such page after a roll, in the Crawford game or with a dead cube.

**FR-105 What a number is** (Must, phase 2)
InkGammon shall name beside each value its unit, points of this game or chance to win the match, whether the cube is counted in, whose side it is
for, how far ahead was looked and that it is an estimate.
Acceptance: no page mixes the two units.

**FR-106 Not in a rated match** (Must, phase 2)
While a rated match is unfinished, InkGammon shall offer no analysis of any position of it.
Acceptance: the rated match has no Analyse; its positions cannot be sent to Set up.

**FR-107 Playing it out** (Could, phase 2)
When a player asks for a rollout of a chosen number of trials, InkGammon shall play the position out with practice dice and show the mean, the standard error and the number done.
Acceptance: the same start number gives the same result.

**FR-108 Stopped in the middle** (Should, phase 2; the other path of FR-101, FR-107 and FR-112)
When a player stops an analysis, InkGammon shall keep what is done and say how much that is.
Acceptance: 200 of 1,000 trials read so.

**FR-109 Set up a position** (Must, phase 2)
InkGammon shall let a player place checkers, bar, off, cube, score, length, side to move and roll.
Acceptance: P-18 is set up, then kept, then analysed.

**FR-110 A position that is not one** (Must, phase 2; the failure path of FR-109)
If a position breaks FR-031 or has a cube, score or roll the rules cannot reach, then InkGammon shall say what is wrong and offer neither play nor analysis.
Acceptance: 16 checkers; a cube of 3; a score of 5 in a match to 5.

**FR-111 Play from here** (Should, phase 2)
When a player starts a game from a position set up, InkGammon shall play it as casual with a book of rolls of its own. With a score one point short the
page of the position asks whether the Crawford game is over.
Acceptance: the first new roll is drawn as in section 3.4.

**FR-112 Review of a match** (Must, phase 2)
When a player asks for a review, InkGammon shall judge each roll and each cube decision of a finished match with the same settings, showing how far it is.
Acceptance: a turn with one final position is listed as forced and counts for no mistake; closed and opened again, the review goes on.

**FR-113 Mistakes** (Should, phase 2)
InkGammon shall list the turns and cube decisions that lost most, with what each lost and the limits it uses for small, middle and large written on the page.
Acceptance: doubles missed, wrong, taken wrongly and passed wrongly are each named.

**FR-114 A line through the match** (Should, phase 2)
InkGammon shall chart the chance to win the match turn by turn, with a gap where nothing was judged; a tap opens that turn.
Acceptance: games and cube decisions are named on the line.

**FR-115 What the dice brought** (Could, phase 2)
InkGammon shall show for a roll the value after it less the mean over all 36 rolls, apart from what the player lost by choice.
Acceptance: the 36 differences of one position add to 0 within 1 part in 1,000,000.

**FR-116 Counting the dice** (Should, phase 2)
InkGammon shall count over a player's games each face, doubles and sums beside what is expected, the number of rolls and a line which says that
small numbers stray widely.
Acceptance: 72 rolls expect 24 of each face and 12 doubles; no word calls dice lucky or false.

**FR-117 A copy out** (Must, phase 2)
When a player asks for it, InkGammon shall write a match with its book of rolls, cube, scores, clocks and notes to a file and name its folder.
Acceptance: copied in again it is equal in every part.

**FR-118 A copy in** (Should, phase 2)
When a player chooses a file to copy in, InkGammon shall check its size, counts, turns, cube and scores by the rules before it keeps anything; a match copied in is unrated.
Acceptance: a match with P-03 played as 24/20 is refused.

**FR-119 A copy refused** (Must, phase 2; the failure path of FR-118)
If a file fails a check, then InkGammon shall name the first fault with its game and turn and change nothing.
Acceptance: cut short, 50 MB long, a path that climbs out of the folder, a newer version.

**FR-120 Position ID** (Should, phase 2)
InkGammon shall show and read the position ID and match ID of GNU Backgammon, saying that they hold one moment and no history.
Acceptance: the start is `4HPwATDgc/ABMA`; the manual's 2 to 4 in a match to 9 with a cube at 2 and 5-2 rolled is `QYkqASAAIAAA`.

**FR-121 Other programs' matches** (Could, phase 2; waits on Q-6)
InkGammon shall write a match in the `.mat` form and list what that form cannot hold.
Acceptance: the yardstick reads it and gives the same final score.

**FR-122 Marks on a position** (Could, phase 2)
InkGammon shall keep arrows, rings and words by hand on a position, held by point and not by pixel.
Acceptance: they sit on the same points after the tablet is turned.

**FR-123 Ratings through time** (Could, phase 2)
InkGammon shall chart a player's rating match by match.
Acceptance: the last point equals the rating shown.

### 3.12 Phase 3: the laboratory

**FR-130 The 36 rolls** (Must, phase 3)
InkGammon shall show the 36 rolls as a table and the sums as bars, with the chance of each and of a double.
Acceptance: sums 2 to 12 come 1, 2, 3, 4, 5, 6, 5, 4, 3, 2, 1 times; doubles 6 of 36.

**FR-131 The chance of a hit** (Must, phase 3)
When a player picks a blot on a board, InkGammon shall show in the table which rolls of 36 have a complete turn that hits it, under a line which says that this
is what can be done, not what a player would do.
Acceptance: table A.5: 6 away is 17, 7 away 6, 12 away 3; in P-28's board a 6-4 does not count although a 4 would reach.

**FR-132 The chance to enter** (Must, phase 3)
InkGammon shall count the rolls that enter one checker, at least one of two and both.
Acceptance: table A.6: three points closed give 27, 27 and 9 of 36.

**FR-133 The race** (Should, phase 3)
InkGammon shall show for a race without contact the exact chances of bearing off by each turn, from a table it works out for up to 15 checkers on six points.
Acceptance: table A.7; the table has 54,264 entries.

**FR-134 Expected points** (Should, phase 3)
InkGammon shall add up chance times points over outcomes that do not overlap.
Acceptance: 40% single, 18% gammon, 2% backgammon, 30%, 9% and 1% lost give 0.31. Chances that do not add to 100% are refused with words.

**FR-135 Simulation says so** (Should, phase 3)
Where InkGammon simulates, it shall show the number of trials, the standard error and what it takes for granted.
Acceptance: whatever 36 rolls can settle is counted, not simulated; a source test finds the match dice out of reach.

**FR-136 Getting past** (Could, phase 3)
InkGammon shall count the rolls that bring a chosen checker past a chosen row of points.
Acceptance: a checker right behind six closed points has 0 of 36.

### 3.13 Phase 3: study

**FR-140 Lessons** (Must, phase 3)
InkGammon shall teach on boards the reader plays: single dice, closed points, hitting, the bar, doubles, bearing off, the cube, scoring.
Acceptance: each lesson ends with a turn the rules code accepts; a wrong one says why.

**FR-141 Puzzles** (Must, phase 3)
InkGammon shall set positions with roll, score and cube and take the reader's turn as the answer.
Acceptance: every puzzle opens with the rules code finding at least two final positions.

**FR-142 More than one good answer** (Must, phase 3)
Where turns lie within a limit written on the page, InkGammon shall take each of them as right and show the values.
Acceptance: two turns 0.005 apart with a limit of 0.010 are both right.

**FR-143 Opening rolls** (Should, phase 3)
InkGammon shall show for each of the 15 opening rolls the leading turns with their values, the settings they were judged with and the score.
Acceptance: each turn is among those of table A.2.

**FR-144 Words** (Should, phase 3)
InkGammon shall explain the terms of the game, opened from the pages that use them.
Acceptance: bar, blot, prime, anchor, pip, gammon, cube, Crawford and equity are each reached.

**FR-145 History** (Should, phase 3)
InkGammon shall tell of the older table games and their relatives in sentences of named sources, with legend called legend.
Acceptance: every sentence has a recorded source and revision.

**FR-146 Collections** (Could, phase 3)
InkGammon shall keep positions in named collections with the reader's notes by hand.
Acceptance: a position from a match is there after the match is deleted.

**FR-147 What stands on the board** (Could, phase 3)
Where a player chooses it in study, InkGammon shall mark points made, blots, rows of closed points and anchors by their definitions, without calling any good.
Acceptance: the start shows eight points made and no blot.

**FR-148 Further looks** (Could, phase 3)
InkGammon shall offer an original inlaid board and further materials once each reads on the panel.
Acceptance: FR-090 to FR-093 hold for each.

**FR-149 Computer against computer** (Could, phase 3)
InkGammon shall play two strengths against each other for study, one turn for each tap, never into a player's results.
Acceptance: Players shows no change.

### 3.14 Non-functional requirements

| ID | Phase | Requirement | Measured by |
|---|---|---|---|
| NFR-SPEED-001 | 1 | From a tap on a point to the frame handed to AppLoad takes at most 300 ms at the 95th percentile over 100 taps | `tests/speed` on the tablet; not run there yet |
| NFR-SPEED-002 | 1 | All complete turns of any roll are found within 100 ms at the 95th percentile over 1,000 positions, doubles among them | `tests/speed` on the tablet; not run there yet |
| NFR-SPEED-003 | 1 | The computer answers within 2 seconds at the three lower strengths and within 10 at the highest, at the 95th percentile over 100 positions | `tests/speed` on the tablet; not run there yet |
| NFR-CANCEL-001 | 1 | A search that is stopped answers within 500 ms at the 95th percentile | `tests/speed` on the tablet; not run there yet |
| NFR-DRAW-001 | 1 | A step redraws only the points, bar, off, dice and words that changed, never the whole surface | A test over the parts asked for |
| NFR-START-001 | 1 | An unfinished game shows within 5 seconds of launch | A stopwatch on the tablet; not done yet |
| NFR-MEM-001 | 1 | The app stays below 300 MB | `VmHWM` after a match to 5 on the tablet; not read yet |
| NFR-TOUCH-001 | 1 | Every point takes taps over at least 100 x 500 px and every button over at least 90 x 90 px | A test over the geometry |
| NFR-LEGIBLE-001 | 1 | No words are smaller than 30 px, save the number on the cube in a small picture of a board | The measures of the pages; the golden images |
| NFR-COLOUR-001 | 1 | Every drawn mark is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff, 8000ff, black or white; the boards and checkers of the looks keep their own | The shared guard over where colours stand |
| NFR-COLOUR-002 | 1 | Nothing is told by colour alone | `TestToldApartWithoutColour`; each mark has a shape of its own |
| NFR-DICE-001 | 1 | A power cut after a roll is shown leaves that roll in the book in 50 of 50 trials | Trials on the tablet; not done yet |
| NFR-DATA-001 | 1 | Losing power during a save leaves the game as before or after the action, never part of each | The shared atomic write's test |
| NFR-DATA-002 | 1 | What an earlier release kept opens in this one | A folder kept from each release |
| NFR-RULES-001 | 1 | The rules code and a second one written apart from it agree on 100,000 random positions | `tests/rules`, 10,000 in the gate and 1,000,000 by hand: no difference |
| NFR-RULES-002 | 1 | The rules code and the yardstick agree on the final positions of 10,000 random positions | `tests/rules -against`; not run yet |
| NFR-NET-001 | 1 | The app opens no network connection | A source test |
| NFR-LOG-001 | 1 | Failures go to a capped log under `/home` that names no player | The shared runtime's test; a test over the lines |
| NFR-ACCURATE-001 | 3 | Chances counted over 36 rolls are whole numbers of 36 and equal a second count | A table of cases |

Not claimed: that the dice bring equal numbers in any one match; that a person who can write to the tablet's files cannot change a saved
game; that agreeing on a shared screen proves who tapped; that a strength equals any official rating.

### 3.15 The states of a game

One owner changes the state. A question to the computer names the match, the number of its actions and the position; an answer to an older one is dropped.

| State | Who acts | What they may do |
|---|---|---|
| Opening | either | Roll |
| Before the roll | player to move | Roll; Double where FR-055 allows; Take back; Resign where FR-059 allows |
| Double offered | the other | Take; Pass; the offer may be withdrawn from the corner menu if the other agrees |
| Rolled | player to move | Steps; Play it where there is one way; Try a turn; Take back; Resign as above |
| Steps made | player to move | Further steps; Step back; Start again; Done when complete |
| No step possible | player to move | Go on |
| Resignation offered, taking back asked, stopping asked | the other | Accept; refuse |
| Computer thinks | nobody | Play now; Take back |
| Game over | either | Next game; Turns; Notes |
| Match over | either | Another match; Turns; Notes; opened from Saved games it is played through |

### 3.16 The board on 1620 x 2160 pixels

The board is the same in both layouts.

| Part | Size |
|---|---|
| Board with its frame | 1530 x 1300; the numbers of the points, 30 px and more, stand on the frame |
| Point | 104 wide, 520 high; taps over a column of 588 |
| Checker | 100 across, five in 505 |
| Bar | 90 wide, its checkers 88 across |
| Tray for those off | 94 wide with taps a little beyond it; checkers seen from the rim |
| Dice, cube | 110 and 84 |

Landscape has a column of 510 beside the board for the title, both plates, words and buttons, the legend below it. Portrait has the plates,
the words and the buttons above the board, the legend and the tools below it. A cube that is owned lies on its owner's side of the
tray. The whole column of a point takes the tap, so no checker has to be hit by the finger itself.

### 3.17 External interfaces

- AppLoad's qtfb protocol and the marker through the shared module.
- The engine: Go packages in the app behind the one interface of section 3.7. The network is a file built into the binary, in a plain form of its own.
- Files: InkGammon's own versioned JSON. Position ID and match ID in phase 2; `.mat` if Q-6 allows.

### 3.18 Data requirements

- **Match:** its ID, players, length, colours, rated or casual, clock, every action in order, its result. Score, Crawford state and cube follow from the
  actions.
- **Action:** a text: a roll, a turn with its hits, a double, its answer, a resignation, its answer, going back to a turn, the next game. With it the
  clocks after it.
- **Book of rolls:** the rolls among the actions of a game, opening ties too. A turn taken back stays, so its roll does.
- **Steps not yet confirmed:** kept with the page showing, not in the match.
- **Practice position and practice dice:** kinds of their own that no match holds.
- **Rating:** none is kept. It is worked out from the finished rated matches in their order, each once.
- A finished match stays. An unfinished one stays until a player deletes it. No update removes it and InkGammon sets no limit on its number.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0.

| Source | Terms as read | Used |
|---|---|---|
| The network of the computer | Made for the app by its own rules | In the app |
| GNU Backgammon | GPL 3 or later; its manual GFDL 1.3 or later | Read for the rules of matches. Nothing of it is in the app |
| Tesauro's `pubeval` | "a public service", no licence stated | No |
| Rules pages | Copyright of their publishers | The rules in the app's own words; no sentence of theirs |
| Boards, checkers, dice | Drawn for the app | In SOURCES.md with their checksums |

Code or networks taken from GNU Backgammon into the app could not be passed on under any licence but the GPL. That is why none are.

### 4.2 Localisation

English only, in British spelling. "Checker" is kept as the rules pages have it.

### 4.3 Risk

A game for people at home; FMEA is disproportionate. The main risk is a player who doubts the dice: section 3.4 answers it. The next is a legal
turn refused or an illegal one taken: NFR-RULES-001, NFR-RULES-002 and Appendix A answer it. The next is an engine
that fails: FR-065 keeps the match whole without it.

## Appendix A: Worked positions

Each side is written in its own numbers: `24x2` is two checkers on its 24 point, `bar1` one on the bar. What is missing from 15 is off. The first
side is to move. `*` is a hit. All were worked out by two methods written apart. A test plays each of them.

### A.1 Complete turns

| ID | To move | Other side | Roll | Final positions | What it shows |
|---|---|---|---|---|---|
| P-01 | 24x2 13x5 8x3 6x5 | 24x2 13x5 8x3 6x5 | 3-1 | 16 | The start |
| P-02 | 24x1 13x1 | 22x2 16x2 5x2 | 6-4 | 24/18 18/14 | 13/7 is barred: the 4 could not follow |
| P-03 | 24x1 | 11x2 | 6-4 | 24/18 | Either, not both: the larger |
| P-04 | 24x1 | 11x2 7x2 | 6-4 | 24/20 | Only the smaller has a step |
| P-05 | 24x1 | 13x2 6x2 | 3-3 | 24/21 21/18 18/15 | Three of four |
| P-06 | 24x1 | 7x2 5x2 | 6-4 | none | No step |
| P-07 | bar2 13x3 6x5 | 13x5 6x2 5x2 4x2 3x2 1x2 | 4-2 | bar/23 | One enters, the other waits, the 4 is lost |
| P-08 | bar1 13x2 6x5 | 24x2 13x5 6x3 | 6-4 | bar/21 21/15; bar/21 13/7 | Entered, the 6 is free |
| P-09 | bar1 | 13x5 8x2 6x2 | 6-2 | bar/23 | The 6 neither enters nor follows |
| P-10 | bar1 6x5 5x3 | 6x2 5x2 4x2 3x2 2x2 1x2 | 6-6 | none | Shut out |
| P-11 | bar2 13x3 6x5 | 13x5 6x2 5x2 1x2 | 3-3 | bar/22 bar/22, then 13/10 13/10; 13/10 10/7; 13/10 6/3; 6/3 6/3 | Both enter first |
| P-12 | 13x1 | 13x2 | 5-1 | 13/8 8/7 | Past a closed point in the open order |
| P-13 | 13x1 | 24x2 17x2 13x2 | 5-1 | none | Closed in both orders although 7 is open |
| P-14 | 10x1 6x2 | 24x2 20x1 | 5-2 | 10/5* 6/4; 10/5* 5/3; 10/8 8/3 | Hit and move on |
| P-15 | 6x2 4x2 1x1 | 1x2 | 6-4 | 6/off 4/off; 6/off 6/2 | Exact numbers or a move inside |
| P-16 | 4x2 2x1 | 1x2 | 6-5 | 4/off 4/off | Larger than the highest |
| P-17 | 6x1 3x2 | 1x2 | 5-4 | 6/1 3/off; 6/2 3/off | No checker on 5 or 4: the one behind moves |
| P-18 | 6x1 5x1 | 24x2 | 6-4 | 6/2 5/off | 6/off is barred: the 4 could not follow |
| P-19 | 8x1 6x2 5x2 | 1x2 | 6-5 | 8/2 6/1; 8/2 5/off; 8/3 6/off | First home, then off |
| P-20 | 4x1 3x1 2x1 | 1x2 | 2-1 | 4/2 3/2; 4/2 2/1; 3/1 2/1; 3/2 2/off; 4/3 2/off | Inside or off, five ways |
| P-21 | bar1 3x2 | 6x2 5x2 | 3-2 | bar/22 3/1 | Hit while bearing off: nothing goes off |
| P-22 | 1x1 | 6x5 | 6-5 | 1/off | Over with one die |
| P-23 | 3x1 | 6x5 | 3-2 | 3/off; also 3/1 1/off | One final position, either way accepted |
| P-24 | 2x2 | 6x5 | 5-5 | 2/off 2/off | Over with two of four |
| P-25 | 6x1 4x1 | 23x1 1x2 | 4-1 | 6/2* 4/3; 6/2* 2/1; 6/5 4/off; 6/5 5/1 | Hitting while bearing off |
| P-26 | 24x2 13x5 8x3 6x5 | 24x2 13x5 8x3 6x5 | 6-6 | 11 | Four sixes |
| P-27 | bar1 | 13x2 | 2-1 | bar/22 by way of 24 or 23 | One final position, two orders |
| P-28 | 24x1 | 11x2 5x1 | 6-4 | 24/18 | The larger although the 4 would hit |

Where a turn ends the game, fewer dice are accepted (P-23); the result is the same.

### A.2 Final positions from the start

| | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| **1** | 42 | | | | | |
| **2** | 15 | 75 | | | | |
| **3** | 16 | 17 | 73 | | | |
| **4** | 14 | 18 | 17 | 52 | | |
| **5** | 8 | 8 | 9 | 9 | 4 | |
| **6** | 10 | 14 | 14 | 14 | 7 | 11 |

The 18 of 4-2 is also what GNU Backgammon's manual counts in its example.

### A.3 Results

| Loser at the end | Cube | Points |
|---|---|---|
| 14x1, 1 off | 1 | 1 |
| 6x15, none off | 1 | 2 |
| 6x14 bar1, none off | 1 | 3 |
| 6x14 19x1, none off (19 is in the winner's home board) | 2 | 6 |
| 6x14 18x1, none off | 2 | 4 |
| 6x13 bar1, 1 off | 4 | 4 |
| Passes an offer from 2 to 4 | 2 | 2 |

### A.4 A match to 5 (GNU Backgammon's manual)

| Game | Won by | Points | Score | Cube |
|---|---|---|---|---|
| 1 | Player 1 | 2 | 2 to 0 | yes |
| 2 | Player 2 | 1 | 2 to 1 | yes |
| 3 | Player 1 | 2 | 4 to 1 | yes |
| 4 | Player 2 | 1 | 4 to 2 | no: Crawford |
| 5 | Player 2 | 2 | 4 to 4 | yes |
| 6 | Player 1 | 2 | 6 to 4 | yes |

At 4 to 4 the cube is there by the rules but dead for both, so InkGammon shows no Double.

### A.5 Rolls of 36 that hit one blot, one checker behind it, nothing between

| Away | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 15 | 16 | 18 | 20 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Rolls | 11 | 12 | 14 | 15 | 15 | 17 | 6 | 6 | 5 | 3 | 2 | 3 | 1 | 1 | 1 | 1 |

13, 14, 17, 19 and 21 to 23 have none.

### A.6 Rolls of 36 that enter

| Points closed in the home board | 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|---|
| One checker on the bar | 36 | 35 | 32 | 27 | 20 | 11 | 0 |
| Two on the bar: at least one | 36 | 35 | 32 | 27 | 20 | 11 | 0 |
| Two on the bar: both | 36 | 25 | 16 | 9 | 4 | 1 | 0 |

### A.7 Rolls of 36 that bear off all that is left

| Left | 1x1 | 1x2 | 6x1 | 2x2 | 3x1 2x1 | 5x1 2x1 | 4x1 3x1 | 6x1 1x1 |
|---|---|---|---|---|---|---|---|---|
| Rolls | 36 | 36 | 27 | 26 | 25 | 19 | 17 | 15 |

## Appendix B: Open questions

| ID | Question | Who | By | Recommendation |
|---|---|---|---|---|
| Q-6 | Where is the `.mat` form described well enough to write it? | The lead | Before phase 2 is drawn | Read a named description first; else own copies and IDs alone |
| Q-7 | Which variant comes first, by which printed rules? | The product's owner | After 1.2.0 | None before the whole of 1.2.0 stands |
| Q-9 | Do the wooden and the cream and green looks read on the panel? | The product's owner, on the tablet | The first build shown | Colour stays whatever the answer |

Settled:

| Question | Answer |
|---|---|
| Which engine? | Two of the app's own in Go: the plain count and a network taught by the app. No second program, no socket, no terms of others. What it cannot claim: a strength against other programs, which was not measured |
| Does a match against the computer count for a rating? | No: results alone |
| Is the folder synced after a file takes its place, so that a roll outlasts a power cut? | Yes, by the shared write for every app |
| May a player resign a rated game while there is contact? | No, as the rules say; in a casual match yes |
| Is a turn taken back although both then know the rolls that come again? | Yes, in casual matches, with those rolls named before anyone agrees |

## Appendix C: Traceability

D is `internal/domain`, A `internal/application`, U `internal/ui`, I `internal/infrastructure`, T `tests`. Phases 2 and 3 have no tests yet:
those names are of tests to be written.

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001, FR-018 | A `TestUnfinishedGamesStay` |
| FR-002 to FR-005 | A `TestOpensWhereItWas`, `TestSavedBeforeShown`, `TestARollThatCannotBeSaved`, `TestMatchesTheRulesDoNotKnow`; I `TestStoppedBetweenDrawAndFrame`, `TestADamagedGameIsSetAside` |
| FR-006, FR-007 | T `TestTurnedInTheMiddleOfATurn`, `TestTheMenu`; the shared `ui/gameloop`: `TestTheMenu`, `TestAboutAndTheEndOfTheRun` |
| FR-008 | T `TestEveryStateHasItsButtons`; A `TestWhoseNumbers` |
| FR-009, FR-140 | A `TestEveryLessonIsPlayed` |
| FR-010 | the shared `ui/gameloop`: `TestNotesOnAGame`, `TestClosedFromTheNotes`; the shared `application/gamedesk`: `TestNotes` |
| FR-011 | A `TestEverySignHasItsKey` |
| FR-012 to FR-017 | A `TestANewGame`, `TestTheLengths`, `TestColoursDoNotDecide`, `TestMatchesThatCannotStart` |
| FR-020 to FR-031 | D `TestTheStart`, `TestTheOpeningRoll`, `TestTheWorkedPositions` (one case for each of P-01 to P-28), `TestTheStepsThatAreBarred`, `TestTheRollsFromTheStart`, `TestWhyStuck`, `TestTheResults`, `TestWhatIsNoPosition`, `TestRandomGamesKeepFifteen`; T `TestTheTwoMakingsAgree` |
| FR-032, FR-038, FR-135 | I `TestEachByteOfTheSource`; T `TestOneSourceOfDice` |
| FR-033 to FR-037 | I `TestStoppedBetweenDrawAndFrame`; A `TestSavedBeforeShown`, `TestARollThatCannotBeSaved`, `TestOnlyOneWay`; D `TestTurnsThatAreRefused` |
| FR-039 | A `TestTheBookOfRolls` |
| FR-040 to FR-047 | A `TestStepsAndBack`, `TestSeveralSteps`, `TestWhyNot`, `TestOnlyOneWay`, `TestPlayIt`, `TestDoneOnlyWhenComplete`; D `TestWhyNot`, `TestWhyNotTo`, `TestWhatCanBeTapped`; T `TestTheWholeColumnTakesATap`, `TestATurnIsAnswered` |
| FR-048, FR-049 | A `TestOnlyOneWay`; D `TestTheStart`; T `TestEveryPageFits`, by its golden images |
| FR-050 to FR-052 | A `TestWhoseNumbers`; T `TestEveryPageFits`; the shared `ui/gameloop`: `TestThePageTurnedToTheMover` |
| FR-053 to FR-058, FR-062 | D `TestTheCube`, `TestDeadCubes`, `TestTheCrawfordGame`, `TestPoints`, `TestGamesWon`; A `TestDoublingAndTaking`, `TestTheCrawfordGameOnThePage`, `TestAMatchToItsEnd`, `TestHowAGameEnds` |
| FR-059, FR-060 | D `TestResigning`, `TestContact`, `TestWhatResignationIsAccepted`; A `TestResigningOnThePage`, `TestResigningAgainstTheComputer` |
| FR-063 | D `TestAMatchStopped`; A `TestStoppingAndWithdrawing` |
| FR-064, FR-065 | A `TestTheComputersTurn`, `TestAnEngineThatFails` (rubbish, silence, end, old answer), `TestAMindFromAFile`; D `TestAJudgeThatCannotBeRight`, `TestAJudgeThatFails` |
| FR-066 | `cmd/strength`, by hand; A `TestTheLadder`; T `TestAbout` |
| FR-067 | D `TestTakingAndPassing`, `TestDoubling`; A and D `TestTheComputerAndTheCube` |
| FR-068, FR-069 | A `TestPlayNow`; D `TestHalted`; T `TestATurnIsAnswered`; the shared `ui/gameloop`: `TestASearchIsHalted` |
| FR-070 to FR-073 | A `TestTheMatchClock`, `TestChoosingAClock`, `TestTimeIsUp`, `TestAsleepWhileItRuns`, `TestHowOftenAClockIsDrawn`, `TestTheComputersClock` |
| FR-074 to FR-079 | D `TestTheSameRollsAgain`, `TestNotPastTheCube`; A `TestBackToTheRoll`, `TestNotPastTheCube`, `TestTheComputerAgrees`, `TestStoppingAndWithdrawing`, `TestMadeCasualAndDeleted` |
| FR-080, FR-081 | A `TestTryingATurn`, `TestTryingFromTheBar` |
| FR-082 to FR-085 | A `TestResultsOfAPlayer`, `TestAPassCountsNoGammon`, `TestARatingIsGivenOnce`; the shared `application/gamebook`: `TestRatings` |
| FR-086 to FR-088 | A `TestSavedGames`, `TestMadeCasualAndDeleted`, `TestTurnByTurn` |
| FR-090, FR-091, FR-093, FR-094 | U `TestToldApartWithoutColour`, `TestALookThatIsMissing`; A `TestLooksAndDice`; T `TestEveryPageFits` |
| FR-061, FR-092 | none: they are not built |
| FR-100 to FR-108 | A `TestAnalysisOfACopy`, `TestTheSixChances`, `TestTheUnits`, `TestNoneWhileRated`, `TestStoppedInTheMiddle` |
| FR-109 to FR-111 | D `TestWhatIsNoPosition`; A `TestPlayedFromHere` |
| FR-112 to FR-116, FR-123 | A `TestTheReview`, `TestForcedTurnsCountForNothing`, `TestWhatTheDiceBrought`, `TestCountingTheDice`, `TestRatingsThroughTime` |
| FR-117 to FR-122 | I `TestOutAndInAgain`, `TestCopiesRefused`, `TestTheIDs`, `TestOtherForms`; A `TestMarksKeepToTheirPoints` |
| FR-130 to FR-136 | D `TestThe36Rolls`, `TestHitting`, `TestEntering`, `TestTheRace`, `TestExpectedPoints`, `TestGettingPast` |
| FR-141 to FR-149 | A `TestEveryPuzzle`, `TestSeveralRightAnswers`, `TestTheOpeningRolls`, `TestTheWords`, `TestCollections`, `TestWhatStandsOnTheBoard`; I `TestTheWordsAreTheirSources`; G |

## Appendix D: Where the plan went

| Plan | Here | What changed and why |
|---|---|---|
| 1 Vision and platform | 1.1, 2.1, 2.4, 4.1 | Kept |
| 2 Navigation and new game | FR-001, FR-012 to FR-018, FR-047 to FR-052 | A tile appears with the release that has its page. No Settings page: each choice sits where it is used. Computer against computer moves to phase 3 (FR-149): it is for study |
| 3 Rules | 3.3, Appendix A | Kept. Written anew, not taken from a library: none was looked for. Two methods check it; the yardstick is still to |
| 4 States and touch | 3.5, 3.15, 3.16 | Kept. No drag and drop. Confirming by itself is left out: Play it still asks for Done |
| 5 Dice, undo, trying | 3.4, FR-044, FR-074 to FR-081 | Kept and made stricter: one roll for every turn, so a roll seen before belongs to one turn for good. No way back past an answered double or the end of a game. Trying further rolls by hand is analysis: FR-100, FR-109 |
| 6 Cube and matches | 3.6 | Kept. Starting from another score moves to FR-109 and FR-111. Automatic doubles, beavers and raccoons: won't |
| 7 Computer and engine | 3.7, Appendix B | Two engines of the app's own behind one interface. It keeps no answers |
| 8 Clocks | FR-070 to FR-073 | One standard with figures that can be changed. A clock for each single turn is left out: with no reserve and 12 seconds free it is the same thing |
| 9 Looks | 3.10, FR-148 | Three in 1.0.0. The ornate one waits for the panel. Rosewood, leather, marble, brass and mother of pearl are further materials there |
| 10 Analysis | 3.11, FR-147 | Kept. What stands on the board moves to study |
| 11 Review | FR-112 to FR-115 | Kept. A performance rating: won't, no usable formula was read |
| 12 Laboratory | 3.12, FR-116 | Kept. Counting the player's own dice comes earlier, with the review |
| 13 Study | 3.13 | Kept. A log of attempts goes with FR-141. Playable variants: won't this time (Q-7) |
| 14 Players and ratings | FR-082 to FR-085, FR-123 | Kept. Pools by length: left out until there are matches enough to compare. Pictures of players: left to the shared piece |
| 15 Library and copies | FR-086 to FR-088, FR-117 to FR-121 | Kept. SGF: left out, its own notes in GNU Backgammon's dialect would be promised before being read. Tags: left out, players and length narrow the list |
| 16 Architecture | 2.4, 3.15, 3.17, 3.18 | The house layers in place of the folders proposed |
| 17 Milestones | 1.3 | Three releases. The order inside the first: rules, dice, board for two, cube, computer, looks |
| 18 Tests | Appendix A, Appendix C, 3.14 | Kept |
| 19 References | RULES.md, 1.5 | The two rules pages named, two more to confirm them and the manual |
