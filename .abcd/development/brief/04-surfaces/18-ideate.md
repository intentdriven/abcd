# `/abcd:ideate` — Gate an Idea Before It Becomes a Record Entry

A big, unproven idea is cheap to propose and expensive to re-litigate. Six months
later nobody remembers whether it was rejected on evidence or never really
examined, so it comes back. `/abcd:ideate` puts one idea through a three-leg
admission gauntlet and leaves a dated record of the verdict — for a survivor and
for a casualty alike, with the alternatives that were weighed.

What it costs: three host-run judgement legs, which is real time. What it buys:
a survivor arrives at `drafts/` already checked, and a casualty leaves a reason a
later session can find before proposing the same thing again.

It is **optional and never a gate**. No other verb requires it, nothing warns when
it is skipped, and ideate adds no friction to capture. The routing help in the
`intent` and `capture` surfaces names it for big, unproven ideas; that is a
pointer, not a precondition. Ideate mints no intent of its own — a survivor is
promoted by hand.

Bare, `/abcd:ideate` writes nothing: it counts the verdicts recorded about the
repository, those kept private in the home folder and those public in its
research store.

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only: the snapshot carries no bucket field, so a bucket that is
> wrong but legal passes, and that cell stays a review-grain claim._

| Verb | Bucket | Status |
|---|---|---|
| `record` | — | shipped |

## Who does what

Ideate follows the host-delegated pattern the `disembark` synthesis family
proved. The **host** runs the three judgement legs as agents; the **binary** is
the deterministic frame that validates their output, proves every citation, and
writes the record. The binary never fetches a source, never calls a model, and
never decides whether an idea is any good.

## The three legs, in order

| # | Leg | What it produces |
|---|---|---|
| 1 | Primary-source research | A claims table: each load-bearing claim, the **primary** source it was checked against (an `https://` URL, a filed `source:<key>`, or a record id), and the finding (`verified` / `quoted` / `falsified` / `unverifiable`) |
| 2 | Record grill | Hits on the existing record, each cited by a record id the binary proves resolves, carrying a relation (`covered` / `contradicted` / `superseded`), and the searches run (terms, places, and how many results came back) |
| 3 | Adversarial review | One section per reviewer, under its own label: its kill attempts, each with an outcome (`survived` / `partial` / `fatal`), its own verdict, and the sources it consulted; where the reviewers' verdicts differ, the ruling that settled the split (who ruled, the verdict, the reason) |

The order is validated rather than assumed: the legs travel as an ordered array,
and a payload whose legs are missing, reordered, or duplicated is refused. Each
leg changes what the next one is looking at, so running them out of order
produces a different and weaker result.

The verdict also says where the idea came from (`origin_sources`). A claim
checked only against one of those sources is `quoted`, not `verified`: an idea
agreeing with its own source is not evidence. A `reframed` verdict carries the
idea's surviving shape in `reframing`, because that, not the original wording,
is what may graduate.

Only records carry citable ids, and leg 2's citations are held to that: the
brief, the principles, the research notes and the lines of a repository's
frozen decisions log have no id to cite, so a hit on one of those rides in the
`note` field of the nearest citable record. A decision record is cited by its
`dcn-` id like any other record.

Leg 3 is defined by its **conduct**: fresh context, off policy, unknown
authorship. The evaluator did not conduct the research and receives the idea as
an artefact whose provenance it does not know. That is the
evaluator-outside-the-loop principle applied to ideas, and it is the one measured
debiasing effect the protocol rests on. The binary cannot observe how an agent was
run, so this obligation lives in the command page's orchestration script, which
instructs the host to strip authorship and prior-leg framing before the hand-off,
and to give each reviewer exactly one idea in its context: a reviewer that has
already judged another idea compares the two instead of attacking this one.

Leg 3 also runs under a **current-state** mode the person chooses
(iss-2610310815034547), carried in the verdict as `current_state`. Under
`ignore`, the default, the reviewers judge the idea as an ambition for the
product the repository builds: a gap between the idea and what that product
ships today is what the idea implies building, never a kill, and each
reviewer's list of those gaps is kept in the record as its `implies_building`,
because it is the roadmap the review finds. Under `consider`,
today's delivery is in scope. The mode is required in the payload and stated in
the record, because the two modes ask the reviewers different questions and a
reader has to know which one a verdict answers. Ignore is the default because
an idea about where a product should go would otherwise be killed for not being
built yet, which is the roadmap the exercise exists to find. The rule is worded
for the repository's own product, so it holds in any repository abcd manages;
`commands/ideate.md` carries the brief each reviewer is given.

## Behaviour

The recorder takes the idea's slug, the store, and the verdict JSON, from a
file or stdin.

The store is **private** unless the run names the public one
(iss-2610300838089246). Nobody is asked: the
command page records privately and names the public store only on the person's
word, never on an inference. The recorder refuses a run that names both stores,
writing nothing. A store left unnamed keeps an idea private, the failure that
costs nothing; a guessed public store publishes an idea before its time.

The recorder has a practice run. It makes every check the write makes and
reports the files it would write, and writes nothing.

The verdict is **required**. There is no evidence-only fallback, as there is
for three of `disembark`'s four synthesis verbs, because there is no evidence-only
verdict an idea could have: a binary that invented one would be doing the judging.

A **public** verdict is written as a dated record under
`.abcd/development/research/ideas/<root-sha>/`, with one decision record
pointing at it, written into `.abcd/work/decisions/` by the same writer as
`abcd decide "<text>"`. Recording the pointer adds a file and appends to
nothing. A **private** verdict is written owner-only under
`~/.abcd.noindex/ideas/<root-sha>/` and nothing else: no decision points at it,
because the decisions folder is committed. Both stores are keyed on the repository's root commit,
so a repository with no commit yet is refused, and so is a shallow clone, whose
graft would stand in for the root and file the verdict where no full clone
looks. A private verdict is also refused when the home directory lies inside a git working tree that is not the account's
own, where a commit could carry it, and when abcd's home ignore file
(`~/.abcd.noindex/.gitignore`, internal/core/homeignore) cannot be laid before
the write: the account's own home is admitted only because abcd's home ignores
itself there. No new record family: a killed idea is a
research outcome, and the research directory is where a session looks before
re-proposing one.

Exit codes are the release-cut shape without the middle state: `0` recorded, `2`
refused with nothing written, and `3` when the write backs off a shared main
checkout (below). There is no exit 1, because a verdict is either recordable or
it is not.

## Every write is redacted first

A public verdict and the decision pointing at it are written into the repository
for the person to commit (the verb itself commits nothing), and a private verdict is a file
on disk that may be published by hand later, so one redaction path serves both
stores. The verb takes intent's fail-closed posture rather than capture's
redact-and-report one: a repository whose scanner configuration cannot be read
refuses the run outright, because recording under a detector the verb cannot
trust is worse than not recording.

The gate is two-stage. Stage one redacts the free-text fields before the renderer
sees them, so the redaction applies to the inputs and the markdown escape stays
the last transformation. Stage two re-scans the rendered record and its pointer
text, and a span that survives is a whole refusal with nothing written, naming
the kinds it found and never the text. The redaction count comes back on the
result, and a non-zero count is reported to the caller: a record that no longer
says what its author wrote is a fact the author needs, and redacting in silence
is how a redactor is discovered by its damage.

## What the binary refuses

Refusals are **whole-document**, never cite-or-be-dropped. A verdict record with
a quietly-dropped falsified claim or grill hit is worse than no record, because a
later session trusts it.

The refusals a caller actually meets fall into six groups, each protecting
something a later reader depends on:

- **The payload cannot be tied to a definition**: no `schema_version`, one this
  build does not support, or no semver `prompt_version`. A version-1 payload is
  refused with a message naming version 2, never upgraded: version 1 had nowhere
  to put a search, a second reviewer or a reframing. A verdict is the output
  of a named prompt at a named version, and an unstamped payload cannot be traced
  back to what produced it. A key the contract does not declare refuses the
  document too; the refusal names it redacted through the canonical scanner, and
  describes it when the scanner cannot be trusted.
- **The evidence does not hold up**: a record id that does not resolve, written
  outside a web address in a claim or its primary source, a grill note, a kill
  attempt, a reviewer's label, sources or `implies_building` entries, the
  ruling, a rejected alternative, an origin source or the reframing (the
  refusal names where it was written; the
  grill's search terms and places are not checked, because a searched-for id
  that names nothing is the finding), a cited value that is not a record id
  at all, a claim naming no primary source or one of no known shape, a
  `source:` key the sources corpus does not carry (where a corpus exists), a
  grill with no hits that records no searches, a `verified` claim whose source is
  one of the idea's own origin sources, an out-of-enum verdict or outcome, a
  missing or out-of-enum `current_state`. Every closed set is closed, and an unregistered
  value refuses the document rather than being coerced. The refusal names the
  field and describes the value by its length, never quoting it: closed-set
  members are not redacted on the way in, so a quote would carry whatever was
  pasted there into the terminal and the transcript.
- **The record would mislead a later reader**: an empty `rejected_alternatives`
  list with no explicit marker saying nothing was weighed, because silence and
  "nothing was weighed" read identically; a split between reviewers with no
  ruling, a `reframed` verdict with no reframing, or a reframing beside any
  other verdict, because each leaves the reader to guess what was decided; or a
  verdict record that already exists for this slug and date, because
  overwriting erases a recorded reason.
- **The store is named twice**: both the private and the public store. The
  verb does not pick between two stores a caller named.
- **The write is not safely containable**: a slug that is not lower-case
  kebab-case, a component under the research directory symlinked out of the
  repository, a repository with no shared tier (`.abcd/work/`, which
  installing abcd lays) for a public verdict's decision to land in, or a
  private verdict whose home lies inside
  a git working tree that is not the account's own or where abcd's home
  ignore file cannot be laid.
- **There is no store to address**: a working directory with no repository above
  it, or one git will not answer for. The research store belongs to a checkout,
  and laying one where the caller happens to be standing writes a verdict nobody
  will find. The verb resolves the checkout root first and refuses with nothing
  written, so a run from a subdirectory reaches the checkout's own store rather
  than a second one beneath it.

That resolution has a reporting half as well as a refusing one. If a second
research store already exists between the working directory and the checkout root, the run
succeeds against the checkout's own store and names the stray one on the way
past, saying that it was left untouched and that anything filed there reaches no
gate and no release cut. It is a notice, not a refusal, and it moves nothing:
records already sitting in a store nobody reads are the thing worth being told
about, and stepping over it in silence is how they stay lost. Relay the line.

The research directory itself is created when absent: nothing else in abcd
establishes it, so refusing would fail the first run in every repository, after
the three host legs have already been paid for. The create is exclusive, which is
the no-overwrite guarantee. The pointer is a new file of its own, so there is
no shared file to read, modify and write, and no lock beyond the decision
writer's own mint lock. If the decision cannot be recorded after the verdict
landed, the verdict is removed again, so a run does not leave a verdict nothing
points at; if that removal fails too, the refusal says so and names the file to
remove by hand.

A public verdict writes its decision pointer into the checkout; a private one
writes no decision. Recording either keeps the record writers' rule
(iss-2612111035265445): in a repository's main checkout run by an agent's
session, or one two or more live sessions started in, it backs off with exit
**3** and nothing written, naming the command that makes a worktree to run it
from. Nor will a linked worktree do for a public verdict whose files git
ignores: that one is refused there as well, and the message says what a person
can still do, if anything ([`06-capture.md`](06-capture.md)). A private verdict
leaves the checkout untouched, so a linked worktree still records it.

## References

- Plugin command: [`commands/ideate.md`](../../../../commands/ideate.md)
- Intent: [`itd-104`](../../intents/shipped/itd-104-abcd-gates-a-new-idea-before-it-becomes.md)
- Spec: [`spc-18`](../../specs/closed/spc-18-abcd-gates-a-new-idea-before-it-becomes.md)
- Routing-help neighbours: [`05-intent.md`](05-intent.md), [`06-capture.md`](06-capture.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd ideate`

Sub-verbs: `abcd ideate record`.

Flags: none.

### `abcd ideate record`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--private` | bool |
| `--public` | bool |
| `--verdict-json` | string |

<!-- surface-appendix:end -->
