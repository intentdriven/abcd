---
id: itd-2612161516007424
slug: every-commit-and-pull-request-abcd
spec_id: spc-2612251258288381
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-166, itd-2612181318193433]
refines: [itd-91]
related_intents: [itd-2612181524314510, itd-2611101419006280, itd-2612161234177016, itd-2612131636505927, itd-2611150636483483, itd-2612161516081322, itd-2612161516090811]
related_adrs: [adr-43, adr-2612100728170293]
severity: minor
origin: researcher-authored
production_mode: hand-written
impact: additive
supersedes: [itd-2612181524314510]
---

# Review rounds and their models, written on pull requests and merge commits

## Press Release

> Anyone reading a pull request that abcd opened can see, in figures, how the change was reviewed. The first line states the outcome and counts the fix rounds and the review rounds. Below it stands a short block of plain text. Each round has a row that says why it ran. Each kind of reviewer has a column that shows its verdicts and how many findings came with each. The block ends with the models: what built the change and what reviewed it. The merge commit holds the same words, so the history itself can show which models' work needed a further round, whether a run landed the change or a person did through abcd.

## Why This Matters

> Two rulings of the product thinker set what a reader should be able to find out. The first, of 16 December, asks for a record of which model in fact did the building and each of the reviews (dcn-2612161515497836). The second, of 25 December, lets abcd's own repository make public, round by round, the verdicts and how many findings there were (dcn-2612251120004607), laid out in the block picked that day (dcn-2612251120000086).
>
> The text cannot say this today. Of 542 pull requests merged in 2026 between 20 November and 25 December, 463 were landed by hand; none of those gave a numbered round, and one named a reviewer's model. The other 79 were built by a run and gave, in sentences, a round number for the last round only (lab-261225102455-91d8efa).
>
> abcd does keep most of the figures, but in private. A run's state holds its rounds. For a hand landing, the review sheet holds what its author recorded (itd-2612181318193433); such sheets have been kept since 22 December. Both sit on one machine under one account, and a sheet is pruned 180 days after its last write, so others cannot read them and later nobody can.
>
> Nor does abcd's own label say much. A version is stamped only into a release build. Between those dates 201 merged pull requests named abcd, and 200 of them read `dev`: a word that points at no particular build.

## The text

The layout, filled with the figures of pull request #1730, an ordinary change:

```text
Passed · 1 fix round · 4 review rounds

    Round      Code      Security
    1 first    ✗2 ✗3     ✓ ✓
    2 fix      ✓ ✓       ✓ ✓
    3 sync     ✓ ✓1      ✓ ✓
    4 records  ✓ ✓       ✓ ✓

    Build      opus-5-5 (1 2)
    Code       fable-5, sonnet-5-5
    Security   fable-5, sonnet-5-5

Resolves: iss-2610262032441828

Assisted-by: abcd:v0.17.0+460.d39c5401cbf4
Assisted-by: Claude:claude-opus-5-5
```

- The first line says how the change came to land, then counts the fix rounds, which are the rounds with the reason `fix`, and all review rounds. It opens with `Passed`, with `Fix limit reached` (a run's change that landed with only small findings left, each filed) or with `Parked` (one waiting for a person). On a hand landing it ends with `recorded`.
- A row stands for a round and gives its reason in one word. `first` opens the review. `fix` answers what the round before it found. `sync` follows a move of the default branch, `check` a failed full check and `ci` a failed CI run. In a `records` round the reviewers had the records commit alone, and in a `delta` round no more than the changes made after a full review. `unknown` is a reason nobody recorded.
- Each kind of reviewer is a column. The marks in a cell follow the order of that column's models: `✓` is a pass, `✗` means the reviewer wanted changes, `!` that no verdict came back and `-` that the reviewer had not read the round. A number after a mark counts that reviewer's findings.
- The numbers after a builder's name are the rounds whose code that model wrote. Round 1 is the build; a later number is a round that followed its fix or its merge of the default branch. A second builder has its own name and numbers. A hand landing records no builder's rounds, so its builder has no numbers.
- `claude-` is dropped from the opus, sonnet, haiku and fable names. A name that its route reported stands alone. Others say how they are known: `(asked)` if requested, `(declared)` if the author stated it, `(named)` if it is the agent's own word and no runner confirmed it (a reviewer's in its return, a builder's in its receipt), `(commit)` if read from a commit. A known provider's prefix is taken off first. What is then not one plain model name is shown as `unknown`.
- Each line of the block starts with four spaces. GitHub therefore sets it in a type of even width, and its columns stay straight in plain commit text too, which a table written in Markdown would not.

## Mechanism

> The figures should be accurate, we expect, since no model composes any of the text: abcd takes it from the entry it made when each round ended, held in a run's state or on a review sheet. Take the next thirty landings that have rounds on record. If two or more of their blocks, read back, disagree with that entry about any round, reason, verdict, number or model, the expectation was wrong.

## Scope Conditions

- This holds for the pull requests of projects that have switched the block on, and there only for changes abcd lands: the lanes of a build or a drain, and any branch that goes through `abcd land`, no matter who opened its pull request. Nothing changes for a change landed by another route. <!-- cond: cond-2612251258288526 -->
- The text is on the pull request in every case. It reaches the merge commit only where the repository's GitHub setting builds that commit's message out of the pull request's title and description. That setting is for the person to change, and once changed it keeps every pull request's description in the history permanently, those of pull requests abcd never wrote too. Nobody has tested whether GitHub's merge queue obeys it, and nothing here depends on that. <!-- cond: cond-2612251258284888 -->
- A run's change shows the run's own rounds. A change landed by hand shows only the rounds its author recorded, so their number is a minimum. <!-- cond: cond-2612251258283254 -->
- Holding the figures back hides the reason, but not always the fact. Every run has rounds, so a neutral line on a run's change tells a reader that something was held back. And where a block was public before it was replaced, GitHub's edit history still shows it. <!-- cond: cond-2612251258289750 -->
- A private fix that its author does not declare private, and in which abcd finds no recorded commit, has its figures shown. Only the declaration guards such a fix, and abcd asks for it on the machine where the work is done. <!-- cond: cond-2612251808353165 -->
- Only abcd's own ways of building stamp a source build with its label. A plain `go build` or `go run` stamps nothing, and such a build calls itself `dev` even where release tags exist. <!-- cond: cond-2612251323231433 -->
- A build from source that is clean and stands exactly at a release tag is labelled with the release alone, and one made where no public remote is set up is labelled with the release and -local. Neither label counts commits or names one. Where the two meet, the missing remote decides: a clean build on the tag with no public remote set up gets the release and -local, never the release alone. The -local form is also used for a copy of the project that holds only part of its history, so that nobody can say how many commits came after the tag. Where such a copy does show for certain that none did, it is labelled just as a complete copy would be. <!-- cond: cond-2612260116312740 -->
- A change that is never landed gets no text. Such changes are counted from the review sheets instead, on the machine that keeps them. <!-- cond: cond-2612251258280978 -->

## Acceptance Criteria

_On 25 December 2026 the product thinker approved nine points, in everyday language, that cover these criteria, which say more than the points do in places. An agent session, not the product thinker, worded the Acceptance Criteria._

- **Given** a run that has reviewed its change in four rounds, of which the first asked for changes, **when** abcd opens the pull request, **then** the body holds the status line, the plain-text table block and the trailer lines, laid out as in the form above, and each round, reason, role, model, verdict and number of findings is what the run's state records. It holds nothing else: no introduction, no other sentence about the review, no `Abcd-` line and no `Admitted-by:` line.
- **Given** a pull request with the block already on it, **when** one more round is recorded, **then** abcd composes the block anew from the record and writes it before it puts the pull request in the queue, replacing whatever was altered by hand, so that no recorded round is missing from the text that merges.
- **Given** a run's change that is landing at the fix limit, or that waits for a person, **when** abcd writes its status line, at opening or at any later time, **then** the line reads `Fix limit reached` or `Parked`, and never `Passed`.
- **Given** a branch that a person lands with `abcd land`, **when** abcd opens its pull request, or queues one that its author had opened, **then** the body begins with the description written for the change, the block built from the branch's sheet follows it in the same form, the trailers come last, and the status line ends its count with `recorded`, because rounds entered by hand are the least there were.
- **Given** a hand-landed branch whose sheet has no earlier round that asked for changes or produced a finding, **when** someone records a round and gives `fix` as its reason, **then** abcd refuses to record it and says what to do: record the missing round first with `abcd land --record-round`, or, if that round's return no longer exists, give no reason, in which case the reason reads `unknown`.
- **Given** a branch whose record gives nothing to count without guessing (no review sheet, an empty or unreadable one, a hand round with a reviewer of no declared role, or a result recorded with no finding count), **when** abcd opens the pull request for it, **then** its status line reads `Review figures not shown`, no figure is invented for it, and it lands nevertheless.
- **Given** that a project has the block off until the default branch on its remote switches it on, and that abcd's own repository switches it on, **when** abcd opens a pull request for another project that has not, **then** no round, verdict or number of findings appears in the text, even where the branch being landed tries to switch it on.
- **Given** a change that is declared private, or that carries a fix commit an embargo record names for a report not yet published, a closed one included, or that has a security finding with no record of its fix, or whose latest security verdict is anything but a pass or that has none at all, **when** abcd writes the review figures, whether at opening or later, **then** it writes only `Review figures not shown` in their place, the same words for every such case, with no block, count, reason or outcome, and this overrides every criterion above. A private report whose fix the change does not hold never brings that line.
- **Given** an embargo store that holds a vulnerability with no released fix, or that cannot be read, **when** someone starts a landing or a run, **then** abcd tells them on this machine, and nowhere else, that this is so and how to declare the change private, a declaration that both `abcd land` and a run take.
- **Given** rounds on record, whatever they hold, **when** abcd composes the text from them, **then** nothing in it says where a finding lies, how it was worded, how serious it was or what became of it, it names no run and no path, and a model name is shown without a known provider's prefix, and gives way to `unknown` only if the remainder is no single plain name (a link, a path or an address, say).
- **Given** that the change being landed resolves an issue, **when** abcd puts its text together, **then** the `Resolves:` line is in a paragraph of its own, parted from the `Assisted-by:` lines by a blank line, and any `Refs:`, `Delivers:` or `Reported-by:` line shares that paragraph. The `Admitted-by:` line stays on the records commit and is not in the text. The checks for issue records, for attribution and for outward text all pass it.
- **Given** any text that abcd signs with its label, **when** the abcd composing it was built as a release, **then** the label gives that version, for example `abcd:v0.19.2`; **when** it was built from source, **then** the label gives the release it last passed, the number of commits since it and the newest commit in the build that the public default branch also has, for example `abcd:v0.19.2+498.eabde4221bf5`, and puts `-local` after the release version where the build also contains work that is not committed or not published, for example `abcd:v0.19.2-local+498.eabde4221bf5`. The label is `dev` only where no release tag can be found.
- **Given** a merge commit titled with the pull request's title and its number, **when** `abcd landings` or the sheet reader needs the pull request behind it, **then** each finds it, just as for the merge commits made today.
- **Given** changes that landed with the block on them, **when** a person asks `abcd landings` how many review rounds they needed over a span of time, **then** it counts the landed changes by the model that built each and by the rounds each needed. It takes each text from the merge commit, or from the pull request where the commit has none. It says which figures come from the text alone because this account's own record does not confirm them, names every one that conflicts with that record, and reports a block it cannot parse exactly as unreadable, never as having no rounds.

## What's Out of Scope

- Saying which model is better. How strict its reviewer was decides most of a change's round count, so abcd shows the numbers and ranks nothing by them, within the limits itd-2612181318193433 sets out.
- Going back over pull requests or commits already made.
- The use a team puts these records to, which is itd-2612161516081322.
- The choice of model for each class, a setting of the person's (dcn-2612161515497836), and the class each role was asked for, which the sheet holds.

## Open Questions

_All resolved; see Decisions. The choices made while the product thinker was away were put to them only as far as the nine points approved on 25 December 2026 carry them._

## Decisions

- What shape the trailers should take had been open since 16 December, and the answer is that roles get none of their own: the block holds the record, while `Assisted-by:` stays limited to the three forms that pass the attribution gate (dcn-2612251120000086).
- In abcd's own repository the figures are public; where a finding lies, its words, how grave it is and what became of it are not (dcn-2612251120004607). On the person's ruling this narrows decision D1 of itd-2612181318193433: the figures may leave the account only in pull-request and merge-commit text, the sheets may not.
- The pull request and its merge commit carry the record, not every commit of the branch, since a commit cannot state a review that only reads it afterwards. The branch's commits keep their `Assisted-by:` lines.
- This intent leaves open itd-91's choice of no AI acknowledgement. A project that has made that choice gets no block either.
- The block is off until a project turns it on, and on for abcd's own repository (dcn-2612251123237309).
- A hand landing with no rounds on record still lands, and says that the figures are not shown (dcn-2612251123240283).
- By hand, a round can be entered as `fix` only where the sheet already shows something to fix: a round that asked for changes, or a finding (dcn-2612251123260721).
- Figures that could point to a weakness not yet public are withheld, within the limits under Scope Conditions (dcn-2612251128164438).
- The two writers have two sources: a run reads its state, `abcd land` the sheet. D2 of itd-2612181318193433 therefore holds unchanged. A round added later means the text is composed anew (dcn-2612251128172157).
- The line naming abcd never names an unpublished commit (dcn-2612251128177365).
- The intent also covers counting the figures once they are written, which `abcd landings` does by reading them back (dcn-2612251123274615).
- On a hand landing the description comes first and the block second (dcn-2612251258217239).
- A run takes a private declaration too, and its text then follows the withholding rule (dcn-2612251258229959).
- After that approval, on auto: nothing but the change itself, and abcd's own reading and writing, decides whether figures are shown. What abcd cannot tell about a private report it says on the machine only (dcn-2612251808319911).
- After that approval, on auto: the warning about an unpublished private fix also covers one that is released while its report is private (dcn-2612251644181725).
- After that approval, on auto: recording a round by hand on a pull request that this account has armed or queued writes its text again before it can merge (dcn-2612251644193631), and a run's text is taken from the sheet where the sheet holds a round the run does not (dcn-2612251644206522).
- Added after that approval, on auto, and left for the product thinker's eye. On 16 December they ruled that the model which in fact served, as builder or as any reviewer, goes on every commit and on the pull request. Beside this plan that is taken to mean that a commit of a branch names only the models that wrote it, and that who reviewed is told by the pull request's text, and by the merge commit where GitHub carries that text over. Whether each commit should say more was never asked of them (dcn-2612251644215061).
- After that approval, on auto: touching a file that an unpublished private fix also changes does not withhold the figures of a change that lacks the fix; whoever does the work is told on their own machine (dcn-2612251724537336).

## Typed Links

- builds on itd-166: it records the model asked for and the model served for each call.
- builds on itd-2612181318193433: a hand landing's figures come from its review sheet. This intent narrows that record's decision D1 as Decisions says.
- refines itd-91: where a project's choice of how AI help is credited is no credit at all, that choice prevails over this block.
- supersedes itd-2612181524314510: the reviewing models that draft wanted on a pull request are in this text.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: whoever reads merged pull requests afterwards will, as the product thinker expects, find in them alone the changes on which a model had to go round a second time, and which model it was; a month of landings settles it against the expectation where that cannot be counted from them, or where the count disagrees with what abcd itself recorded
