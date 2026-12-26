---
id: spc-2612251258288381
slug: every-commit-and-pull-request-abcd
intent: itd-2612161516007424
origin: researcher-authored
production_mode: hand-written
---
# every-commit-and-pull-request-abcd

## Summary

Where a project has turned the block on, each pull request abcd lands carries either a status line with a plain-text table of review rounds, or one neutral line. abcd composes it from the run's state or from the branch's review sheet, and no model writes any of the text. `abcd landings` reads it back. The line naming abcd says which build composed the text. The intent and its decisions govern; what is marked new below does not exist yet.

## The text

A new package, `internal/core/reviewtext`, is pure: it imports no abcd core package that reads a run or a sheet. It holds one record type, its renderer and its parser. A record has the result, the rounds with their reasons, the builders, and the reviewers, each with role, model, status and one mark per round.

```text
text     = "Review figures not shown" | status LF LF table LF LF names
status   = result " · " fixes " · " reviews [" recorded"]
result   = "Passed" | "Fix limit reached" | "Parked"
fixes    = "1 fix round" | N " fix rounds"        N is 0 or at least 2
reviews  = "1 review round" | M " review rounds"  M is at least 2
table    = header LF row (LF row)*
header   = IND "Round" (GAP role)+
row      = IND number " " reason (GAP cell)+
cell     = entry (" " entry)*                     one entry for each name of that role
entry    = "-" | ("✓" | "✗" | "!") [findings]
names    = [IND "Build" PAD builder (", " builder)* LF] roleline (LF roleline)*
roleline = IND role PAD name (", " name)*
builder  = name [" (" number (" " number)* ")"]
name     = "unknown" | model [" (asked)" | " (declared)" | " (named)" | " (commit)"]
role     = "Code" | "Security" | "Audit" | "Other"
reason   = "first" | "fix" | "sync" | "check" | "ci" | "records" | "delta" | "unknown"
IND      = four spaces
```

Numbers and order:

- `·` is U+00B7. Numbers are positive integers without a leading zero; only `fixes` may be 0. A finding count of zero is left out.
- Columns, and the role lines after the table, stand in the order Code, Security, Audit, Other. A role appears once, and only if it read a round.
- Rows are numbered 1 to M as the rounds ran. There are as many `fix` rows as the status line counts fix rounds. A builder's numbers lie between 1 and M.
- A reviewer is one role, model and status. Two with the same three in one round are two names. Names stand in the order of the round they first read, and a cell's marks follow the names on the role's line.

Layout: the first column is as wide as the longest `<number> <reason>`, and any other column as wide as its longest cell, neither under 8 characters. `GAP` is a column's padding and two spaces. `PAD` pads a label to the first column's width and adds two spaces. No line ends in a space.

The parser reads a record, renders it again and refuses the text unless both are the same bytes, CRLF read as LF. A body or message with more than one text is unreadable. There is no checksum in the text, so one altered letter in a name, or one mark swapped for another, may still read as a valid text: that the parser accepts a text does not prove abcd wrote it. A name starting `claude-opus-`, `claude-sonnet-`, `claude-haiku-` or `claude-fable-` is written without `claude-`, and the parser restores it.

## Model names

One function in `reviewtext` judges builders' and reviewers' names alike:

1. Where the value came from a commit, a leading `Vendor:`, as a trailer writes it, is removed.
2. The provider prefixes `anthropic/`, `openai/`, `google/`, `vertex/`, `mistralai/`, `openrouter/`, `ollama/`, `omlx/` and `local/` are removed, repeatedly. The list is fixed in code, so a provider name that a person made up is never published.
3. The rest is shown only if it is one plain name: at most 64 characters of letters, digits, `.`, `_` and `-`, starting with a letter or digit, optionally followed by one `[...]` suffix or one `:` tag of 1 to 16 characters from `[A-Za-z0-9._-]`, a tag not being all digits. A name is refused if it:
   - holds `/`, `\`, `@`, a space or an IPv4 address;
   - ends in a dot and letters alone (a host or file name), or in a dot, letters, some separator and digits (a file and line);
   - has the form of an advisory or CVE number however its parts are joined, or of one of abcd's record ids, or of `gh-` followed by digits;
   - consists of hex digits alone, twelve of them or more;
   - contains a stretch of more than 24 characters with no separator.

   What passes is shown, an invented word included, because these rules have no way to know it is not a model's name.
4. Anything else is `unknown`, with no status.

To the writer, the reader and the comparison alike, a bare name starting `opus-`, `sonnet-`, `haiku-` or `fable-` is taken as the `claude-` one. The only lists fixed in code are the provider prefixes of rule 2 and those four bare starts, which are also the four whose `claude-` the text leaves off. No list says which models or families may be shown: a name of any family that passes rule 3 is shown, and a Claude name of another family keeps its `claude-`. A name a runner reported has no suffix; `asked`, `declared` and `commit` show theirs; `unsent` in a run, and a name taken from a return, show `named`. A status of `unknown` makes the name `unknown`.

## Where the figures come from

| | A run's change | A hand landing |
|---|---|---|
| Source | the lane in the run's state, or the sheet where it holds a round the state does not; the branch's sheets can also add to what is withheld | the branch's review sheet |
| Rounds | each `ValidationRound`, in order | each sheet round, in the order first recorded |
| Reason | `sheetCause`, with `full-check-fix` as `check` and `ci-fix` as `ci` | the round's cause; none gives `unknown` |
| Role | ruthless `Code`, security `Security`, intent auditor `Audit`, any other `Other` | the sheet's role, mapped the same way |
| Reviewer's model | `ReviewerModel`, status as `sheetModelStatus` judges it; for the intent auditor `Route.Model`, `reported` | the sheet's model and status |
| Mark | passed `✓`, did not pass `✗`, no verdict `!` | `pass` `✓`, `fail` `✗`, `unknown` `!` |
| Findings | `Located`; for the auditor, criteria not met or inconclusive | the sheet findings naming the reviewer |
| Builders | the receipts' models | the sheet's builder, without numbers |
| Result | `Parked` where the lane waits for a person, otherwise `Fix limit reached` where capped, otherwise `Passed` | `Passed` where every reviewer in each role's last read round passed, otherwise `Parked` |
| Count line | as it is | ends in `recorded` |

- Until a pull request exists there is nothing to put to the merge gate. At `pr create`, then, the run decides by itself whether a lane is waiting for a person: it is where the run's parking rule parks it, and where the facilitator mode is anything but auto (`landing.AutoAt`). The gate's answer takes over from the arm stage, where it is asked once `recordOwnReview` has run, and an answer that cannot be read leaves the result word as it was.
- The auditor's model rule goes into `sheetModelStatus` and `sheetReviewer` as well, so that text and sheet agree.
- A run takes a builder's numbers from its receipts. The receipt of a round's `Fix` wrote for the next round, the `Receipt` of a `Sync` wrote for that sync's `Round`, and any other wrote for round 1. A builder's status is `reported` where a runner reported the model, `asked` where a runner was only started on it, and `named` otherwise, as `sheetBuilder` judges it.
- No round in a run's state has the reason `ci`: no step of the loop fixes a failed CI run. It shows only where the text comes from the branch's sheet.
- Where the branch's sheet holds a round that a run's state does not, such as the review of a fix made on the lane's branch by hand, the run's text is taken from the sheet, as a hand landing's is, by the loop and by `abcd land` alike. Its result word is the run's, and `Parked` in place of `Passed` where the sheet's last read round of a role did not pass (dcn-2612251644206522).

The wiring keeps D2 of itd-2612181318193433. The loop composes figures from its own state and imports no sheet reader. The withholding facts from the branch's sheets, hand-recorded rounds included, and a text taken from a sheet reach it from the command layer through a new seam; with none registered the facts are unknown. `internal/core/landing` imports neither the sheet reader nor the loop: the command layer reads the sheet through `sheetread` and a run's record through the loop, and hands both in through a seam registered the way `claim.SetArmGate` registers the merge gate (new: `landing.SetRoundsRecord`).

A hand landing with no seam registered, no sheet, a sheet that holds no round, or a sheet that cannot be read whole gets the neutral line and is not held, and so does one with a verdict recorded without a finding count. No figure is guessed.

The sheet reads are new methods on `(*sheetread.Reader)`. Figures come from the branch's newest sheet that the writer would still write to. For withholding, abcd reads every sheet not yet landed that bears the branch's name or holds a round whose head is one of the branch's commits.

The finished text goes through the embargo check, the secret scan and the private-name list before abcd writes it. It gives way to the neutral line where the scan or the list finds something in it, or where one of the three cannot finish. Where the embargo check finds no more than the title of a private report, the figures stay and the match is said on this machine: all the text holds is abcd's fixed words, numbers and names that passed the rules under Model names, so a title that happens to match them tells nothing about the change. No advisory or CVE id can pass those rules.

## Withholding

Two things alone decide whether a change's figures are shown: what is true of that change, and whether abcd can read and write what it needs. Which private reports exist, when one came in, how old the last intake is, a report that has no severity yet and a recorded fix that cannot be compared decide nothing (dcn-2612251808319911).

`reviewtext.Withheld` takes facts, each yes, no or unknown, and answers yes or no. A fact's zero value is unknown, and unknown withholds. A fact is left unknown only where abcd cannot read the change's commits, a store or a record, or where a checkout without its whole history matches nothing; never by one recorded fix that offers nothing to compare. The commits are read in the same way whether or not any private fix is recorded, so such an answer does not give away that one is. The neutral line is written where any of these holds:

| | Cause | What it depends on |
|---|---|---|
| 1 | The landing is declared private | the change's declaration |
| 2 | One of its commits is a recorded fix of a report not yet published, a closed one included | the change's commits |
| 3 | A security finding is not recorded as fixed | the change's findings |
| 4 | The verdict in the last round a security reviewer read is not a pass (one failing reviewer of two is enough), or there is no security verdict at all | the change's verdicts |
| 5 | A hand round holds a reviewer without a declared role. Recording the same return again with `--reviewer` gives it one | the change's rounds |
| 6 | No round is on record, the sheet cannot be read whole, or a result is recorded with no finding count | the change's rounds, and abcd's reading of them |
| 7 | The change's commits, its declaration, or a store or record of abcd's cannot be read, or a checkout without its whole history matches nothing | abcd's own reading |
| 8 | The secret scan or the private-name list finds something in the finished text, or a check of that text cannot finish | the text, and abcd's own checking |

No public text says which of these held. The command's local result names it and what to do.

For case 2 an embargo record names the commit. abcd matches it by commit id, or by `git patch-id --stable`, which `abcd embargo fixed` keeps with the id, over the commits the default branch does not yet have and against each store that `abcd embargo check` reads. The fixes of a published advisory are left out. Those of a closed one are matched like any other, so a change found to hold one shows the neutral line, but they bring no notice and make nothing unknown. A recorded fix can offer nothing to compare: it is a merge, it changes nothing, git cannot read its change (as where history is cut short), or it is gone from the checkout and no patch id of it was kept. Its id is still matched, one that cannot be read keeps none of the others from being compared, and a change in which such a fix is not found keeps its figures. A patch id kept for a commit that no advisory records is matched in the same way.

For case 3 one rule in `reviewsheet`, used by the loop and the hand writer, says which findings are security ones: all of a security reviewer's, all tagged security, and all whose bullet, or the lines under it, match `securityWordsRe` (moved there from `internal/core/implement/loop/capdefer.go`). Fixed means the sheet's `fixed` or a fix report's `applied`. Every finding read counts, including those a writer does not keep. A security read that did not pass and has no located finding counts as one finding.

The run state gains a count per verdict, `security_open` (new, with a `SchemaVersion` step), over every finding read. It is set when the verdict is recorded and again when the round's fix report is verified; a security verdict without it is unknown. A sheet round whose security findings do not all fit is marked (new) and withholds.

### What abcd cannot tell about a private report

Nothing in this section holds a figure back. abcd says it on this machine alone: `abcd land`, and every step of a run that writes the text, put it on stderr and in their local result, the first time ahead of opening or queueing the pull request and again with every later write, and the closing report of `abcd drain --drive` and `abcd implement record` say it again. A notice names the advisory, where there is one, and the way forward. Declaring the change private is always one, with `--private` or `abcd implement step --run <id> --private`.

| What abcd finds | What the notice asks for besides |
|---|---|
| The change touches a file, one renamed since included (by name alone where the fix is not in the checkout), that a recorded fix of an open report changes, and that fix is neither found in the change nor on the default branch (dcn-2612251724537336) | the declaration alone, where the change carries the fix |
| A recorded fix of an open report offers nothing to compare, so abcd cannot say whether the change holds it, or cannot set the change's files beside the fix's | recording the fix again by its real commits, with `abcd embargo fixed --replace` |
| A report waits for a severity, so no fix can be recorded for it | a severity on GitHub, then the intake |
| GitHub shows an advisory that no store holds, the last intake is more than 24 hours old, or the listing or the intake is refused or fails | the intake, with `abcd embargo intake` |
| A store keeps a patch id for a commit that no advisory records | recording the commit for its advisory with `abcd embargo fixed` |

`internal/core/embargo` returns all of this beside its answer, the intake's age and the reports the stores lack included, as facts for this machine. Where the last intake is that old, or the account holds no records, GitHub is asked as `abcd embargo intake` asks it, and what it answers changes these notices only. `abcd embargo fixed` keeps a fix's file names beside its patch-id for the first row. Given a commit that abcd could not find again elsewhere (a merge, a commit that changes nothing, or one whose change git cannot read), it records it and says so in the same answer, with what to record in its place: the commits the merge brought in, the commits that carry the change, or the same commit once `git fetch --unshallow` has run. No notice reaches a pull request, a commit message or an announcement.

### A private declaration

`abcd land`, `abcd build <id>`, `abcd build next`, `abcd drain` and `abcd implement step` gain `--private`. The declaration is saved before the first lane opens and before anything is pushed; where it cannot be saved the command is refused. A later call without the flag does not undo it. It is kept under the branch, the pull request number, the record id and the patch-ids of the change's commits, and a match on any of them withholds. A run also keeps it in its state, for every record it takes up.

The store is new: `internal/core/reviewtext/declared`, under `review-text/<root-sha>/` in the account's abcd home. It also keeps each text abcd wrote. An entry is pruned only once a pull request matching one of its keys has merged and none of its records is still open; a closed pull request keeps it. A declaration that cannot be read is unknown.

At the fix limit a lane declared private is handed back and files nothing. With the switch on, the same holds for any lane whose text would be withheld, judged before the records commit is made. Where a fact is unknown only because a read failed, the step waits and asks again; it does not hand the lane back.

### The reminder

`abcd land`, `build`, `build next` and `drain` warn at the start, on stderr and in their local result, in two cases: the embargo store lists a vulnerability whose advisory is still open (not published, not closed), or the store will not read. Criterion 9 speaks of a vulnerability with no released fix. The warning takes in all of those and deliberately more, since releasing a fix does not make its report public (dcn-2612251644181725). The warnings say that a change fixing it should be declared private, and how: `--private`, or `abcd implement step --run <id> --private` for a run already open. Where a recorded commit of such a fix is not in the checkout, the warning names the advisory. An account without embargo records for the repository is told so.

Where GitHub shows the account an unpublished advisory, the landing or run takes the intake itself before opening its first pull request, as `abcd embargo intake` needs nobody to answer it, and asks for it where the intake is refused. Whether the intake succeeds changes nothing in what a pull request shows. The closing report of `abcd drain --drive` and `abcd implement record` repeat the reminder. It goes into no pull request, commit message or announcement.

## The pull-request body

`reviewtext.Place` (new) puts the text into a body. abcd's lines are all status and neutral lines, and all indented lines that parse as a table header, a round row, a reviewer's role line or a builder line, outside a closed fence as `stripFencedBlocks` in `internal/core/assistedby` judges one (to be exported for this). An unclosed fence hides nothing.

- Placing takes every line of abcd's out of the body, from wherever an earlier copy stood, and puts a single text back: above the paragraphs of trailers that close the body, or last where none do. Nothing else is dropped, so the description and a `Depends-On:` line are still above the text. A closing paragraph made of `Key: value` lines only, at least one of them a trailer abcd knows, is parted: the keys abcd does not know remain part of the description and the known trailers move under the text.
- Whatever placing takes out or overwrites is listed in the local result, except lines that abcd's own last text had.
- Below the text the trailers form two paragraphs: the declarations (`Delivers:`, `Resolves:`, `Refs:`, `Reported-by:`), a blank line, the `Assisted-by:` lines. A trailing paragraph mixing both kinds is split. Derived trailers that the body lacks are added. An `abcd:` label line is renewed only where the review text above it changes.
- A withheld body that abcd composes or writes carries the declarations of the change's own records, the abcd line and the builders' lines, the same kinds whatever the outcome, and no sentence saying it is parked.

The written body is read again, and nothing is armed unless:

- it holds exactly one text and none of abcd's lines elsewhere;
- no HTML comment opened above the text is left open there, which would hide the text on the page;
- in a body whose figures are withheld, nothing that still states one is left: no line from any text this account has written, its status line among them; no result word with a number of fix or review rounds after it; no row of a round; no `✓` or `✗` with a number; no indented line that opens like a role line or a build line. These are looked for inside fenced blocks too, and neither spacing, unseen characters nor the marks of a quotation, a list or emphasis hide them.

With the block on, a run's body is the text and its trailers only; today's introduction and bullet list go, and the branch, run and lane names with them. `Admitted-by:` stays on the records commit and leaves the body, while the `Refs:` line declaring its record stays. What a body holds with the block off is under The switch.

The loop writes the block only into a pull request that passes `listOwnPR`'s filter, and only where the forge client's repository is `origin`'s, as `checkOrigin` requires; otherwise the body is as with the block off. It never edits the body of an adopted pull request, one the lane took over rather than opened, since it neither arms nor pushes to one.

### When the body is written

- **A run** writes at `pr create`, then on each step at the arm stage and while the pull request waits to merge, and so before both `armLane` and the loop's re-arm (`rearmArgs`). The withholding rule is judged each time. Where the branch's sheet holds a round the state does not, the text is the sheet's, handed over by the command layer. A body still equal to the body file the run wrote is replaced whole.
- **By hand**, `createStop` puts the text into the body file. After that every `abcd land` that finds the branch's open pull request, one opened with `gh pr create` included, reads its body, writes it where it differs and reads it again, before any arming and whatever `land.enqueue` says.
- **`abcd land` on a run's pull request** takes no text over from the body, which cannot show who wrote it. Where this account's run state holds the pull request, it renders the text again from that state, with the result as it now is. Where no state holds it, or the sheet has a round the state lacks, it takes the figures from the sheet. Where neither holds any, a body without a block gets the neutral line. A neutral line that this account never wrote stays: no figures go over it.
- **Armed or queued.** Before changing the text, whether to the neutral line or to hold a further round, abcd withdraws this account's arming, or takes its entry out of the queue, as `withdrawOwn` does; then it writes, reads again, judges again and arms. Another account's arming or entry is left alone, and that is the limit: abcd writes the text and reads it again, arms nothing and names that arming locally, since it cannot make sure which text merges. `abcd land` refuses there. `--private` and `abcd embargo fixed` name, locally, the open pull requests they touch.
- **A block that is already public** gives way to the neutral line only for a reason in the change: it is declared private, it is found to hold a fix, or something new in its own review calls for the line, be it a verdict, a finding or a name that fails the scan or the list (dcn-2612251808319911). Where a later write cannot read or check what it needs, or this account holds no record of the change's rounds, the block stays as it is and the command says so on this machine. After a failed read or check it also arms nothing and withdraws this account's arming.
- **After a hand recording.** Where `abcd land --record-round` or `--record-review` has written its round and this account has the branch's pull request armed or queued, the same call brings the text up to date where it would change, in the order above, and arms only where the arm step of `abcd land` would; otherwise the pull request stays unarmed and the call says why. Under a person's stop or a release cut the text is written and nothing is armed. Where GitHub cannot be reached, or the write fails, the round stays recorded, the call exits as a recording does, and it says plainly that the text now queued is out of date, whether the pull request may still merge with it, and that `abcd land` renews it. The recording call does this because nothing in abcd looks at a hand landing's pull request for a further round once the call that armed it has ended (dcn-2612251644193631).
- **Re-arm after a release hold** (`rearmGate`) edits nothing. With the switch on, where the body holds a table that is now withheld, shows fewer rounds than the record, or cannot be checked, the gate answers that it could not read: nothing is posted and it is asked again. The local line names `abcd land` or `abcd implement step`.
- A body that cannot be written or read again is not armed, and this account's arming at the head is withdrawn.
- Where a text abcd wrote has disappeared, abcd writes it again and says on this machine that the block was removed, naming `--private`.

## The switch

`outbound.review_figures` in `.abcd/config.json` turns the block on only as the JSON boolean `true`. It is read from the repository layer alone, at the just-fetched tip of the remote's default branch (`layered.Roots.RepoAt`, the way `committedModeLine` reads the mode), never from the branch, the working tree or the machine layer. Off, unset or unread means no block. itd-91 is a draft and records no choice yet; once built, its choice of no AI acknowledgement reads as this switch off.

The switch decides whether there is a text, and the withholding rule what it may say. These four cases are the whole of it:

| | Block on | Block off |
|---|---|---|
| Not withheld | the status line and the block | no text. A run's body is today's without any sentence stating a round, verdict or finding count, and a parked lane says only that it is parked for a person; a hand body is unchanged |
| Withheld | the neutral line | as when not withheld, with two differences: nothing says that the lane is parked, and a table already in a body is replaced by the neutral line |

Turning the switch on for abcd's own repository is the person's act, committed on a branch like any change, and only after step 7 is on the default branch:

```bash
jq '.outbound.review_figures = true' .abcd/config.json > .abcd/config.json.new && mv .abcd/config.json.new .abcd/config.json
```

The GitHub setting that makes the merge commit's message from the pull request's title and description is the person's act too, offered to them only once an experiment has established when GitHub fixes that message. Nothing here depends on it.

## Recording a fix round

`reviewsheet.Store.WriteRound` returns a typed error for a hand round declared `fix` where no round of the sheet earlier than the one being recorded has a failing verdict or a finding. Earlier is by the order in which rounds were first recorded: for a return that makes a new round, that is every round the sheet holds; for one added to a round already on the sheet, neither that round nor any recorded after it counts. `abcd land --record-round` and `--record-review` turn it into exit 2 and write nothing, not even the receipt, which the check precedes. The message says to record the missing round first with `abcd land --record-round <return>`, or, where that return is lost, to leave `--cause` out, which shows `unknown`. Loop rounds are not checked, and a store that cannot be read is not a refusal.

## The version label

The label is stamped at build time, because only the build knows what it holds: a lookup while running would read a checkout that may have moved, and most builds carry no VCS stamp (`scripts/abcd.sh` and the dogfood build pass `-buildvcs=false`).

- `core.Version` still holds a release version only. A new `core.Build` is stamped beside it with `-ldflags -X`. `assistedby.ComposedValue` writes `abcd:<Version>` for a release, else `abcd:<Build>` where that is well formed, else `abcd:dev`; no caller changes. The loop's `foundTrailersLack` accepts every label `assistedby.IsComposed` accepts.
- A remote is public where its resolved URL (`insteadOf` applied) is read by `github.ParseRemote` as the owner and repository of `core.ReleaseOrigin`, `.git` and ssh forms included, and its fetch refspec is the standard one. The public commit is the merge base of `HEAD` and that remote's default branch as last fetched. Nothing is fetched.
- The release is the nearest plain `vX.Y.Z` tag at or below the public commit, the count is the commits since it, and the commit is given as its first 12 digits.
- The build holds more than is public where `HEAD` differs from the public commit or `git status` shows any change. A clean build at the tag, where a public remote is set up, reads as the release alone (cond-2612260116312740). Otherwise it reads `vX.Y.Z+N.<sha>`, or `vX.Y.Z-local+N.<sha>` where it holds more, and `N` may be 0. With no public remote it reads `vX.Y.Z-local`, after the nearest tag at or below `HEAD`, even on a clean tree sitting exactly on that tag, since whether the code has been published cannot be known; a shallow clone unable to count the commits since the tag reads the same, while one certain that there are none is labelled by the rules for a full clone (cond-2612260116312740).
- Without a release tag nothing is stamped and the label is `dev`, as it is for a plain `go build` or `go run` (cond-2612251323231433).
- A new `scripts/version-stamp.sh` prints the value for the `Makefile`, which passes it quoted, and for `scripts/abcd.sh`, only where it matches the strict label grammar. A new `internal/core/buildstamp` computes it for the dogfood build from the checkout, at the commit being built, which counts as public where the dogfood's declared remote URL is `core.ReleaseOrigin`. One test holds script and package to the same answer over fixture repositories.

## Reading back

`abcd landings --rounds` is new, and the listing without it is unchanged.

- Each row's text is read from its commit message. Where that holds neither a status line nor the neutral line, it is read from the pull request's body, asked of the forge and not cached, since a body can be edited.
- A row has figures, is not shown (the neutral line), has no block, or is unreadable (a text the parser refuses, or a body the forge did not give). Only figures are counted, and no other state counts as zero rounds.
- Rows are counted by builder, the first named, and by number of review rounds, with how many of each needed a fix round. A hand row's count is marked as a lower bound.
- The command layer compares each row with this account's sheet, through `sheetread`: round count, reasons, marks and finding counts by role, and model names. A row with no sheet, pruned ones included, is marked `from the text`; a row that differs is named with what differs. `internal/core/landings` imports no sheet reader, as step 6 of spc-2612181856357566 requires.

With the GitHub setting on, a merge commit's first line is the pull request's title and `(#N)`. In `subjectPR` of `internal/core/landings` and `prFromSubject` of `sheetread`, a `(#N)` that ends the line is read as the number only if a space precedes it, and then wins over any other number in the line; `branchFromSubject` reads no branch from such a line. Where the forge answers, the pull request's merge commit confirms the number. The sheet join also gains a fallback: where no branch is known for a two-parent row, every sheet not yet taken is a candidate under the same ancestry test.

## Beside the reporter acknowledgement

itd-2612251109551385 will change `landing`, `landings` and the loop's `land.go` as well: its plan's step 2 adds `Reported-by:` lines to `resolutionTrailers` and to composed bodies. This design keeps such lines in the declarations paragraph from the start. Either may land first, and the second keeps the other's lines.

## How each criterion is met

In the intent's order:

1. A run's pull request. `TestARunsBodyIsTheBlockAndItsTrailers`: a lane of four rounds, the first asking for changes, gives a body equal byte for byte to a fixture in the intent's form, with no other sentence.
2. Written again. `TestALaterRoundRewritesTheBodyBeforeArming`, in the loop and in land: after a hand edit of the table and a new round, the body holds every round before the arm call, with `Depends-On:` and the description unchanged; a second text, and one behind an unclosed fence, are removed and shown; the text stands above the trailers. `TestAReArmWaitsOnAStaleBlock`.
   - `TestARoundRecordedOnAQueuedPullRequestRewritesTheText`, for both recording calls: armed and queued, then withdrawn, written, read and armed in that order; with GitHub unreachable, the round recorded and the old text named with `abcd land`; another account's arming left; under a stop, written and not armed.
   - `TestARunsTextTakesAHandRoundFromTheSheet`: a hand round on a run's branch is in the text written before the re-arm, and a failing one turns `Passed` into `Parked`.
3. Fix limit and parked. `TestACappedOrParkedLaneNeverSaysPassed`: human mode reads `Parked`, and no longer after the rewrite before an arming; an unread answer keeps the word; parked and capped reads `Parked`.
4. Hand landing. `TestLandPutsTheBlockUnderTheDescription`, for a body `createStop` composes and one opened by hand with `Depends-On:` and `Resolves:`: description, block, trailers, `recorded`; a run's text rendered afresh from its state; a foreign neutral line kept.
5. Nothing to fix. `TestAHandFixRoundNeedsAnEarlierFailure`, at writer and command: exit 2, nothing written, both ways named; accepted where an earlier round failed or has a finding, and without a cause; refused where only a later round did.
6. No sheet. `TestNoSheetOrAnUnreadableOneShowsTheNeutralLine`, a sheet with no round among its cases, with the landing going on; a hand reviewer with no declared role and a result with no finding count among them.
7. The switch. `TestTheSwitchIsReadFromTheRemotesDefaultBranch`: on only on the branch, in the working tree or in the machine layer gives no block, and a run's body holds no round, verdict or count; a fork's pull request or another repository gets no block. abcd's own switch is the person's act, as under The switch, and no test stands for it.
8. Withholding.
   - `TestWithheldCases`, over given facts only: empty facts withhold, each case alone, no security verdict at all among them, and two security reviewers with one failing, in both orders.
   - `TestAFixCommitIsFoundAfterARebase`.
   - `TestAnAccountWithNoRecordsAsksGitHub`: an advisory, none, a failed listing; each is reported and none withholds.
   - `TestNothingOutsideTheChangeWithholds`: asked about an unrelated change, the embargo answer is a plain no, with its notice, for a report the records lack, one waiting for a severity, an intake over a day old, a listing that fails, and a recorded fix that is a merge, changes nothing, cannot be read or is gone with no patch id, or a patch id that no advisory records.
   - `TestAPublishedBlockKeepsItsFigures`, in loop and land: while an unrelated change's pull request is open and shows a block, a report arrives, then one without a severity, the intake grows old, a merge commit is recorded as a fix, and each of these states ends. The figures are the same at every write, each state is said on the machine only, and a failed read leaves the block and arms nothing.
   - `TestAnUnrecognisableFixIsSaidWhenRecorded`: a merge, a commit that changes nothing and a cut history, each answered with what to record.
   - `TestSecurityFindingsAreReadByOneRule`: a nested line, and a finding past the kept list.
   - `TestAHandRoundOnARunsBranchWithholds`.
   - `TestASharedFileWithholdsNothing` and `TestASharedFileIsSaidOnThisMachineOnly`: a change editing a file also edited by an unpublished fix, without the fix, keeps its figures; the notice is local, and nothing of it is in any body or commit.
   - `TestAWithheldTextReplacesAPublishedBlock`: opening and later writes, in loop and land, armed, queued and another account's; a table line left in a fence or re-spaced arms nothing; the same trailer kinds whatever the outcome.
9. The reminder. `TestAStartSaysAnUnreleasedFixOnThisMachineOnly`: held with its fix not released, and released with its report still private, which both warn; published and closed, which do not; unreadable, no store, a commit not found; `land`, `build`, `drain` and the drive's report; nothing in any body or commit. `TestPrivateIsKept`: each `--private` and then a later call without it; each key alone; an unsaved declaration refuses; pruned only once merged; closed and built again on a new branch, still private; at the fix limit a private lane, and with the switch on a withheld one, files nothing, while a failed read waits.
10. Nothing else composed. `TestTheBlockCarriesNoTextFromARecord`, over a record with wording, places, severities, a run id and paths. `TestModelNames`: prefixed names, paths, addresses, links, hosts, advisory and CVE shapes, hex, long tags, bare `opus-`. `TestAHitInTheFinishedTextShowsTheNeutralLine`, in land and on a run's pull request: a hit, and a check that cannot run; a report's title that matches abcd's own words leaves the figures.
11. The trailers. `TestTheComposedBodyPassesTheChecks` puts the block and trailers of a run's body, and of a hand landing's, through `scripts/check-issue-resolution.sh`, `scripts/check-attribution.sh`, `abcd lint outbound` and `git interpret-trailers`, with no `Admitted-by:`.
12. The label. `TestBuildStamp`, for script and package: release, clean at a tag, ahead, unpublished commit, uncommitted change, no public remote, a clean build at the tag with none, a history cut short whose commits cannot be counted and one whose count is certainly nothing, a `.git`, ssh and `insteadOf` URL, another refspec, a pre-release tag, no tag. Also the grammar against the gate's `ABCD_RE`, and a landing that accepts another build's label.
13. The first line. `TestATitledMergeCommitIsFound` in `landings` and `sheetread`: the forge answering and unread, a title that reads like a merge line, today's form beside it, a branch named `fix(#5)` among them.
14. Reading back. `TestLandingsRounds`: from a merge commit and from a body; confirmed, from the text, disagreeing, unreadable, two texts, neutral. `TestTheParserRefusesDamagedText` reads the intent's example and renders it back unchanged, rejects it with a row missing, a column moved or a count that is off, and, for every other single change, either rejects the text or reads precisely what the changed text states.

## Steps

1. The block: record, grammar, parser, model names, placing in a body, withholding over given facts
   - packages: internal/core/reviewtext (new), internal/core/assistedby
   - tests: `TestTheParserRefusesDamagedText`, `TestModelNames`, `TestPlaceKeepsEveryHandWrittenLine`, `TestWithheldCases`, `TestTheBlockCarriesNoTextFromARecord`
   - needs: none
   - also: the package is added to `internal/README.md`; nothing calls it yet, so nothing is published
   - lands: step 3 goes in by itself. Steps 1, 2, 4, 5 and 6 share a branch, with a review for each: step 6 is where their exported core code first gets a caller, and abcd will not accept such code without one
2. What the rule reads from the embargo records
   - packages: internal/core/embargo, internal/surface/cli
   - tests: `TestAFixCommitIsFoundAfterARebase`, `TestAnAccountWithNoRecordsAsksGitHub`; fix commits from state and the private record, with those of published advisories left out, those of closed ones matched and named in no notice, and an unreadable store; a checkout without its whole history, which answers the same with a fix recorded and with none; `TestNothingOutsideTheChangeWithholds`; `TestAnUnrecognisableFixIsSaidWhenRecorded`; `TestASharedFileWithholdsNothing`, a renamed file included, the answer naming the advisory for the notice and saying that no fix is held; the unreleased answer, over every advisory neither published nor closed
   - needs: none
   - also: `commands/embargo.md`, the brief's embargo chapter; publishes nothing
3. The version label
   - packages: internal/core, internal/core/assistedby, internal/core/buildstamp (new), internal/core/dogfood, internal/core/implement/loop, scripts
   - tests: `TestBuildStamp`; `ComposedValue` for a release, a stamp, a malformed stamp and none; `foundTrailersLack` with another build's label
   - needs: none
   - also: `Makefile`, `scripts/abcd.sh`, `scripts/version-stamp.sh` (new), the brief's account of the label
4. The sheet's half: the security rule, the refused fix round, the sheet reads and the first line
   - packages: internal/core/reviewsheet, internal/core/reviewsheet/sheetread, internal/core/landing, internal/core/landings, internal/core/implement/loop, internal/surface/cli
   - tests: `TestSecurityFindingsAreReadByOneRule` over tag, role and wording for both writers, and an unkept security finding marked; `TestAHandFixRoundNeedsAnEarlierFailure`; the branch reads over open, closed, renamed, missing and damaged sheets; `TestATitledMergeCommitIsFound`
   - needs: 1
   - also: `commands/land.md`, the brief's land chapter, the command reference
5. The private declaration, the reminder and the removed sentences
   - packages: internal/core/reviewtext/declared (new), internal/core/landing, internal/core/implement/loop, internal/surface/cli
   - tests: `TestAStartSaysAnUnreleasedFixOnThisMachineOnly`, the intake taken at a start and, where it is refused or fails, said on the machine, `TestPrivateIsKept` with the private lane's hand-back; a run's body without round, verdict or count
   - needs: 1, 2
   - also: `--private`; `review-text/` in the brief's inventory of abcd's home; `commands/land.md`, `commands/build.md`, `commands/drain.md`, `commands/implement.md`, `.abcd/development/release/surface.json`, `docs/reference/cli`; publishes no figure
6. `abcd land` writes the block, with the switch and the withholding rule
   - packages: internal/core/landing, internal/surface/cli, internal/ghcontract
   - tests: criteria 2, 4, 6, 7, 8, 10 and 11 for `land`; `TestAHandLandingWithAFailedLastReadSaysParked`; `TestARunsTextTakesAHandRoundFromTheSheet` for `land`; `TestAPublishedBlockKeepsItsFigures` for `land`; `TestARemovedBlockIsWrittenAgain` for `land`; `TestALaterRoundRewritesTheBodyBeforeArming` for `land`; `TestTheComposedBodyPassesTheChecks` over a hand landing's body; `TestASharedFileIsSaidOnThisMachineOnly` for `land`; `TestAReArmWaitsOnAStaleBlock`; `TestAHitInTheFinishedTextShowsTheNeutralLine`; `TestARoundRecordedOnAQueuedPullRequestRewritesTheText`; a failed body write arms nothing
   - needs: 2, 4, 5
   - also: `land` writes the text into `createStop`'s body file, then into the branch's open pull request after `listOwnPR` and before `enqueue` arms, and `recordReview` and `recordRound` reach the same write; its derived trailer lines come from the commits `createStop` composes a body from; the sheet seam is registered; `abcd embargo fixed` and `--private` name open pull requests; `commands/land.md`, `commands/embargo.md`, the brief's land and configuration chapters, `surface.json`, `docs/reference/cli`
7. A run writes the block
   - packages: internal/core/implement/loop, internal/core/landing, internal/surface/cli
   - tests: criteria 1, 2, 3, 6, 7, 8, 10 and 11 for a run; `TestAHitInTheFinishedTextShowsTheNeutralLine` on a run's pull request, a hit and a check that cannot run; a failed body write arms nothing; `TestAPublishedBlockKeepsItsFigures` for a run; `TestARemovedBlockIsWrittenAgain` for a run; an adopted pull request's body is left alone; `security_open` set and reset, and a verdict without it withheld; `TestAHandRoundOnARunsBranchWithholds`; `TestARunsTextTakesAHandRoundFromTheSheet`; `TestASharedFileIsSaidOnThisMachineOnly` for a run; the withheld lane's hand-back at the fix limit; the loop's sheet-writer import test still holds
   - needs: 4, 6
   - also: `commands/build.md`, `commands/drain.md`, `commands/implement.md`, the brief's build, drain and implement chapters, `surface.json`, `docs/reference/cli`
8. Reading back
   - packages: internal/core/landings, internal/core/reviewsheet/sheetread, internal/surface/cli
   - tests: `TestLandingsRounds`; `landings` imports no sheet reader; the listing without `--rounds` unchanged
   - needs: 1, 4
   - also: `commands/landings.md`, the brief's landings chapter and invariant 7, `surface.json`, `docs/reference/cli`

## Footprint

- packages: internal/core, internal/core/reviewtext, internal/core/reviewtext/declared, internal/core/buildstamp, internal/core/assistedby, internal/core/dogfood, internal/core/embargo, internal/core/reviewsheet, internal/core/reviewsheet/sheetread, internal/core/landing, internal/core/landings, internal/core/implement/loop, internal/ghcontract, internal/surface/cli, scripts, Makefile, commands, .abcd/development/release/surface.json, docs/reference/cli, .abcd/development/brief
- tests: internal/core/reviewtext, internal/core/reviewtext/declared, internal/core/buildstamp, internal/core/assistedby, internal/core/dogfood, internal/core/embargo, internal/core/reviewsheet, internal/core/reviewsheet/sheetread, internal/core/landing, internal/core/landings, internal/core/implement/loop, internal/ghcontract, internal/surface/cli
