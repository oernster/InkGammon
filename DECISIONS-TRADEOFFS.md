# Decisions and trade-offs

The deliberate choices InkGammon rests on: what was chosen, over what and what it costs. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is and is not

**Two people sit at one tablet.** Playing somebody elsewhere would need a network, accounts and a server. The app stays private
and simple; a friend in another town cannot join.

**There is no money in it.** No stakes, no session that runs on without a length and none of the rules that belong to playing for
stakes. Whoever wants those needs another app.

**No sound, no rolling dice, no sliding checkers.** The panel takes half a second to change, so anything in motion would be a smear. A
turn shows as marks where checkers came from and where they went.

## The dice

**The app throws the dice and nobody can type them in.** A number typed in has no record behind it. Players who love their own
dice cannot use them here.

**A roll is written down before anyone sees it.** Nobody can close the app to be given another. Each roll waits for the tablet to
write a file.

**Every roll stays for good.** The book of rolls shows them all, whether they were lucky or not. The app makes no claim about whom the dice
favoured; it says so little because a short run of dice proves nothing.

**A turn taken back keeps its roll and those after it.** Nobody gains new dice by asking. Both players then know what comes, which is
why the other has to agree and why a rated match does not have it.

## Playing

**The app refuses a turn that wastes a number.** The rules want both numbers used where that can be done. A player who overlooks it is
told at the first step, not after the last. An experienced player never sees the sentence; a beginner may see it often.

**A turn ends only with Done.** A step can be put back as often as one likes until then. It costs a tap in every turn.

**Trying is apart from the match.** A few turns can be laid beside each other with the same roll. It shows pips and single checkers and
gives no opinion.

**Between two people a turn is taken back only by agreement.** The tablet cannot tell who tapped. It rests on the good faith of both.

**A rated match allows no help.** Taking back and trying are gone from it. A player who wants them has to make the match casual,
which cannot be undone.

**A clock is shown at the panel's pace.** Drawing every second would wear on the eye and the battery. The figure on the page lags; the
time that counts does not.

**A match with clocks pauses when nobody is there.** Holding the tablet awake for an absent player would empty the battery. Someone who thinks
for more than five minutes without a touch finds the match paused.

## The computer

**Its judgement was learned from its own games.** A small network played itself, by the app's own rules, for less than an hour on
one computer. Networks of others are stronger; each brings terms, a second program or both. This one belongs to the app and nothing
has to be fetched.

**A plain count stands behind it.** If the network fails or takes too long, a count of pips, points and single checkers decides and
the page says so. The game goes on with a weaker opponent.

**Levels differ by what judges and by how far it looks.** The two lower ones count, the two higher ones ask the network, the highest
also looks a roll ahead. Beginner and Advanced also misjudge a little on purpose. The steps between levels are uneven.

**Strength is measured between the levels alone.** The shares each won are told in the app. How any of them does against people or
other programs is not known, so matches against the computer change no rating.

**The cube is judged by rule.** The network knows chances, not cubes. Whether to double or take is worked out from those chances, the score
and a table the app computes for itself. That table takes two equal players for granted; a real match is seldom so even.

**The computer never resigns.** It plays a lost game out. That can take a few turns nobody needs, though it asks nothing of anyone's trust.

**One core thinks; the others stay free.** Taps and drawing never wait for the computer. It sees less than it could.

## Players and results

**Everything is worked out from the matches kept.** A rating cannot disagree with the matches behind it. A finished
match therefore stays: the app offers no way to delete one.

**The rating is local and says so.** It uses a well known formula on the matches of one tablet. A long match counts as much as a short one.
It cannot be compared with a rating from anywhere else.

**Names are written by hand first.** The pen is why people own this tablet. A name in handwriting cannot be put in a sentence,
so such a player is called by the colour of their checkers there.

## Looks

**A board that looks like an object, beside two that are plain.** Wood pleases the eye. The panel shows deep shades less
clearly than pure ones, so there is a look of flat quiet colours and one of pure ones.

**One side has a ring, the other a dot.** Nobody has to tell dark wood from pale. The marks take away a little of the plain beauty of a
checker.

**The wooden look is made beforehand.** The tablet would take too long to work out the grain of wood. Another board needs its own
picture.

**Five checkers are drawn on a point, the rest is a number.** All fifteen would need tiny ones. A crowded point has to be read,
not seen.

## Left for later

**Analysis, review of a match, positions set up by hand, the sums behind the dice, lessons and puzzles are not in it.** Each is written
down in the requirements. The app was wanted whole for the game itself first; a player who wants to study a match has to wait.
