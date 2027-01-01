---
name: decide
description: "Record a decision, list them bare, or mint an ADR with --adr: Writes one decision record or one proposed ADR; refuses a text with nothing slug-able."
argument-hint: "[\"<the decision>\" | --adr \"<title>\" | --list [--all] | accept <adr-id>]"
block: people
---

# `/abcd:decide` — record a decision, list them, or file an ADR

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain decide`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

One verb, five forms:

- `abcd decide "<text>"` **records a decision**: one new file in
  `.abcd/work/decisions/`, the repository's decision log.
- `abcd decide`, with no operand, **counts the decisions recorded** by period
  and shows the newest; `abcd decide --list` lists the newest twenty, and
  `--all` every one, newest first.
- `abcd decide --adr "<title>"` **mints an architecture decision record**: the
  id, the date, the filename, and the four empty sections the ADR store
  specifies.
- `abcd decide accept <adr-id>` **accepts a proposed ADR**: it sets
  `status: accepted` and stamps who accepted it and when.
- `abcd decide --reviewed <dcn-id>` **marks a decision reviewed**, accepting
  it; with `--keep` it answers keep instead, and the earlier rule stands. It is
  the person's own act, typed at their terminal, and never yours: see below.

Most decisions are the first kind: a dated line saying what was settled and
why, the way the old single log held them. A decision that is hard to reverse,
surprising without context, and the result of a real trade-off earns an ADR as
well.

**Check the binary first.** A binary from abcd 0.14.x or earlier knows only the
ADR form, and spells it without `--adr`: given `decide "<text>"` it mints an ADR
from the text instead of recording a decision, and it refuses `--adr` as an
unknown flag. Run `"${CLAUDE_PLUGIN_ROOT}/abcd" update --check --json`, relay
the installed `version` and, where one is offered, `check.next_step` verbatim,
since it names the command that takes the update for this install's shape. Do
not record the decision by hand in the meantime, and do not run the bare form on
an older binary hoping it lists: it refuses.

## Record a decision

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" decide "<the decision, in one line>" --no-rule-text --json
```

The text is one quoted operand, the decision in the words it should be read in.
For a decision that changes a text on who approves or does an act, give
`--rule-text <path>` for each such text in place of `--no-rule-text`.
A decision a person made is written in your own plain words, keeping its
meaning and naming whose it was (the product thinker ruled that ...), never
quoted.
The verb writes `.abcd/work/decisions/dcn-<id>-<slug>.md`, whose body is
`<date> — <text>`, and nothing else: nothing is appended anywhere, so two
branches that each record a decision merge with nothing to reconcile. The id is
minted through the same seam as every other record, the date comes from it, and
the slug is cut from the text, so a text with no letters or digits in it is
refused. So is a single bare word (`list`, say), which reads as a mistyped
sub-verb rather than a decision; one a letter or two from `accept` is answered
with a did-you-mean. The text passes the secret scanner
before anything is written.

Report the `id` and the `path` from the JSON, and `redacted` whenever it is
non-zero: words were replaced before the record was written, so send the user
to read it at `path`. A record is never edited, short
of the person's review mark below and what record-lint's `ruling_texts` rule
asks of its frontmatter (a declaration of rule texts added or corrected, or the
id and date of one dated after today): a correction is a new decision that says
what it corrects. Lines that rule reports as not the review mark stay, for the
person's mark to replace.

### What a decision keeps beside its line

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" decide "<the decision>" --door one-way|two-way --risk high|low --reverse "<the steps that reverse it>" --file <path> --no-rule-text --json
```

Each flag is optional, save where a repository asks for the rule-text
declaration (below), and each lands in the record's frontmatter:

- `--door`: whether the decision can be undone, `two-way` (it can) or
  `one-way` (it cannot).
- `--risk`: `high` or `low`.
- `--reverse`: the exact steps that reverse it, in one line. It passes the
  secret scanner, and a control character in it is refused.
- `--file`: a file the decision touched, repeatable, each a path relative to
  the repository's root. An absolute path, one that climbs out of the
  repository, and one holding a comma, a quote, a bracket, a backslash or a
  control character are refused, and nothing is recorded.
- `--rule-text`: a text on who approves or does an act that the decision
  changes, repeatable, a path under the same checks as `--file`. Each names one
  file, spelled as git spells it, of the working tree or, for a file the branch
  removes, of the branch point. A folder, a pattern, a path found in neither,
  one inside `.git` and one that a link takes out of the repository or into
  `.git` are refused, and nothing is recorded. A path that is itself a link is
  judged by where it leads: a file of the repository is taken, a folder is
  refused as a folder, and a link that ends nowhere or goes in a circle is
  refused. A link the branch removes is refused too: name the file it led to.
- `--no-rule-text`: the decision changes no such text.
- `--rule-issue`: the open issue that will reword a named text this branch
  leaves as it was. The issue names each such path in full, or the recording
  is refused, naming the paths it lacks.

**Where the repository arms record-lint's `ruling_texts` rule**, from the
rule's `since` date on, give `--rule-text` for each text the decision changes,
or `--no-rule-text`: a recording with neither is refused (exit 2), naming both.
A named text that differs on the branch from where it left the default branch,
or in the working tree, needs no `--rule-issue`. Where the name is a link, or
stands under a linked folder, the file it leads to is what must differ:
changing the link alone does not count. For a text that does not differ, edit
it first, or file the issue with `abcd capture`, listing the path, and name it. An
`.abcd/record-lint.json` that cannot be loaded asks for nothing: the decision is
recorded, and standard error says so.

Git cannot always say whether a text differs: it may name no default branch,
the branch may show no commit in common with it, a read may fail, or git may
ignore the file or be told not to look at it. Such a text needs `--rule-issue`
as an unchanged one does, and the refusal says that it cannot be told, why, and
what to do.

**A held decision changes no text.** For a one-way door on auto, do not edit a
named text: give `--rule-issue`. While the branch changes a named text the
recording is refused: put the text back, or record from a branch that leaves it.
It is refused too while git cannot say that the branch leaves a named text as it
was: do what the refusal says first.
For a name that is a link, or stands under a linked folder, changing a link on
the way is changing the text here too.
Until the facilitator answers, record-lint says that the decision waits and the
texts stay as they are.

A keep answer (`--reviewed <dcn-id> --keep`) names the decision's rule texts,
and its issue, to be put back to the earlier rule.

The `ruling_texts` rule then reads the record. It reports the named issue still
open from the eighth day after the decision; resolving it, or setting it
`wontfix`, ends that report, and a decision the person has withdrawn is not
chased. **A record is taken on trust**: its declaration, edited mark, named
issue, review mark and date are judged by their form, and nothing checks later
that what they say is so, or what became of a held or withdrawn decision's
texts. Commit the edit with the decision.

A decision recorded while a run is in progress in the checkout is stamped with
the run, the intent it delivers and the agent (in a lane's worktree, the lane);
with no run in progress, or more than one, nothing is stamped. One recorded
while `facilitator.mode` resolves to auto is marked `on_auto`. **On auto, a
one-way door is held**: the record says `held_for: facilitator`, and the verb
tells you, on standard output or beside `--json` on standard error, that it
waits for the technical facilitator. Do not act on a held decision; carry on
with other work, and the facilitator answers it in their own session.

It needs the shared tier `.abcd/work/`. A repository without one is refused,
naming `ahoy install`, which lays it.


## A main checkout is refused to an agent, and a shared one to anyone

A write through this verb backs off with exit 3, writing nothing, when the
checkout it would write into is a main working tree and either an agent's
session runs the verb, whatever the count of live sessions there, or two or
more live sessions started in it: agents and drains do all record writing in a
linked worktree, and a record written in a shared checkout lands under every
session in it. An agent's session is one with an agent host's session marker
set, or a variable a stage of a run sets (iss-2612111035265445). Work in a
worktree of your own in the machine-scoped store
(`~/.abcd.noindex/worktrees/<root-sha>/<name>/`), made with `abcd ahoy worktree
add <name>`, and run the verb from the path it prints. An agent's session is
refused naming that command; the refusal in a checkout two or more live
sessions share names the `git worktree add` line that makes one in that store.
What turns a linked worktree down is git's answer on the files to be written:
that they are ignored, or none at all (below). The one other case is a fault in
abcd, a verb missing from its table of what each writes, which exits 1. A
person typing at a terminal, with no agent host's session marker set, is
refused only in a checkout two or more live sessions share, so a person working
alone is not held up; no flag or setting clears the refusal for a cooperating
agent. An agent that clears its own session markers (`env -u`) is not told from
a person: that limit is known (iss-2612111810450785). The session-start hook
records which checkout each session starts in, and a session stops counting
when its host process ends. Reads are never refused.

**Where git ignores the records.** A repository set up with public visibility,
while git tracks no record under `.abcd/` (a tracked settings file is not one), ignores `/.abcd/`, so a record written in a linked worktree there reaches no
commit. A call that would write one exits 3 and puts no file down. Its message
says which ignore file holds the rule and on which line, quoting the pattern
when that is short and plain, and then points to the main checkout of the
repository, with what to type in it. A bare repository has no such checkout, and
the message states as much. Only a folder or file this verb writes counts. Git
giving no answer in a linked worktree stops the write too, again with exit 3,
and the message then carries git's reason. An agent's session in the main
checkout, and anyone in one two or more live sessions share, is given the same
way out in place of a worktree. Pass the refusal on and suggest no other route:
running that command falls to the person, who does it in the main checkout from
a terminal of theirs (iss-2612232149566399).
## List the decisions

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" decide
```

Read from the folder each time, the text form is a summary: the decisions
counted over a tree by period (this week from Monday, the rest of this month and
last month by name, earlier), the ADRs counted, the newest decision cut at a word
with its date in grey, and `abcd decide --list` as the command to run next:

      abcd decide

      1,614 decisions
         ├─ This week               114
         ├─ November                599
         └─ Earlier                 901
      137 ADRs

      v0.18.1 release run failed
      4 Dec · newest

      Run abcd decide --list

`abcd decide --list` counts the decisions recorded, then lists the newest twenty,
one row each: the id, then the decision without its date, cut at a word to 52
columns. With more than twenty, a grey line under the count says how many are
shown, and `abcd decide --list --all` is the command to run next:

      abcd decide list

      1,803 decisions
      Newest 20 shown

      dcn-2612071450112233  Rules show a summary at a…
      …

      Run abcd decide --list --all

`--all`, alone or with `--list`, lists every decision under the count. `--list`
and `--all` take no operand, no `--adr`, no `--reviewed` and none of a
recording's flags (exit 2). `--json` returns `[{id, date, slug, path, text}]`,
every decision, with or without `--list` or `--all`, each with whichever of `door`, `risk`, `reverse`, `files`, `run`,
`agent`, `intent`, `on_auto`, `held_for`, `no_rule_text`, `rule_texts`,
`rule_texts_edited`, `rule_issue`, `reviewed_by`, `reviewed_at` and `verdict`
the record carries; a record written before those fields existed
reads with none of them. A reviewed decision's row ends `[accepted]` or
`[kept]`, and the bare summary counts the decisions kept, when there are any,
under a grey "Earlier rules stand". A repository that kept a single `.abcd/work/DECISIONS.md`, now frozen,
before the folder still has it as history: `--list` ends by naming it, and does
not list its entries. A file in the folder that cannot be read as a record is
named on stderr; relay it. No form of the listing writes anything.

## Marking a decision reviewed is the person's

The command is `abcd decide --reviewed <dcn-id>`, and the person types it at
their own terminal; you never run it, and never for
them. It writes its mark only when every check passes, in this order: the away
record does not hold (and can be read: back from away, `abcd mode back` ends
it); the process is no part of a run, no agent abcd launched and no agent
host's session; standard input and output are both a terminal; and, shown the
decision's line, the person types its id back. A failed check is refused at
exit 2 with `decide/person-only`, naming the check, and nothing is written.
There is no `--yes`, and no flag answers for the person. The mark stamps
`reviewed_by` (the fixed words `the person`, never a name or login), `reviewed_at` (the instant,
UTC) and `verdict: accepted`; a decision already marked is refused
(`decide/already-reviewed`), save that lines record-lint reports as not the mark
are no mark and the mark is written in their place, and an id naming no decision is refused
(`decide/unknown-decision`). A mark made before the verdict existed reads as
accepted.

### Keep the earlier rule

`abcd decide --reviewed <dcn-id> --keep` is the review's other answer, for a
held decision the person does not want: the same checks guard it, in the same
order, and the person types the id back under an ask that says the earlier rule
is kept. The mark's verdict is `kept`: the decision is withdrawn and the earlier
rule it would have changed stands. `abcd <dcn-id>` shows it as kept. `--keep`
without `--reviewed` is refused (exit 2). The flag goes on `--reviewed` until
the review's rename to a sub-verb is built (dcn-2612162343149532).

A kept decision that a draft or planned intent, or an open spec, still cites
in its body is owed work on that plan. `abcd intent ready <itd-N>` reports it
NOT READY and the build refuses to start it, both on the `kept_decisions` row,
which names each kept decision and the criteria, by number, or the sections
that cite it. The plan is reworked as planning is: narrow or strike the
criterion that relied on the decision, drop the amending ADR it owed, and put
the changed criterion to the product thinker as a planning question. Then
write every mention that stays as `<dcn-id> (kept)`: a mention followed by
that marker, or none at all, is reconciled, and readiness passes
(dcn-2612162343092142). The keep answer ends naming what it left:

      abcd decide kept

      ! Earlier rule kept
         dcn-2612162156532991
      ! itd-2612161234177016 plan needs rework
         criterion 18, ## Decisions relied on it
         no build starts until it is reworked

      Run abcd intent ready itd-2612161234177016

With `--json` the decision as marked carries a `rework` array, one
`{decision, record, intent, criteria, sections}` per plan still citing it.

The checks filter a cooperating agent's mistakes and are not a wall; what they
cannot tell apart is named in the dashboard spec's D39. A mark made past them
is a change to a committed record, seen in the diff of the pull request that
lands it.

When a decision needs the person's review, tell them the command to type; while
they are away, queue it for their return with `abcd mode queue "<step>"`.

## Mint an ADR

Check the three admission tests in the store's own README
(`.abcd/development/decisions/adrs/README.md`): hard to reverse, surprising
without context, the result of a real trade-off. If any one is missing, skip the
ADR — record a decision instead, keep file-scoped rationale inline, and file
forward-looking discussion as an RFC and user-facing capability as an intent.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" decide --adr "<title>" --json
```

The title is one quoted operand — a short noun phrase stating the decision in a
line. The verb derives the record's slug from it, so keep it in plain words. A
one-word title is minted as it stands, so `abcd decide --adr list` writes an ADR
titled `list`; the single-word refusal and the did-you-mean are for a recording
only. The one exception is `accept`, which names the sub-verb, so
`abcd decide --adr accept` is refused at exit 2 as an unknown flag and writes
nothing.

**The binary states nothing.** It owns the parts a human does badly across
branches — allocating an id that cannot collide, and putting the file in the
right place with the right shape. The Context, the Decision, the Alternatives
Considered and the Consequences are yours to write, and the record lands with
`status: proposed` until it is accepted with `decide accept` (below). Report the `id` and the `path` from
the JSON, and `redacted` whenever it is non-zero (words of the title were
replaced before it was written), then open the record and write the four
sections with the user.

The id is `adr-<yymmddHHMMSS><rrrr>`: a UTC second stamp and four random digits,
drawn through the same seam captures, intents and specs mint through. It reads no
maximum anywhere, which is the point — two branches deciding on the same day
cannot allocate the same number, the collision a hand-numbered ordinal has by
construction. The filename is that stamp followed by the slug, so a directory
listing is in decision order. The hand-numbered records `0001`–`0058` keep their
ids and their filenames, and both vintages resolve everywhere a decision is
cited — `abcd adr-58` and `abcd adr-2609021016286571` both answer.

After the mint:

- Write the four sections, then accept the record in the same change that
  states the decision in force:

  ```bash
  "${CLAUDE_PLUGIN_ROOT}/abcd" decide accept <adr-id> --json
  ```

  It sets `status: accepted` and stamps `accepted_by` (the fixed words
  `the person`, never a name or login) and `accepted_at` (the instant, UTC) beneath it, touching nothing else.
  Show those three values from the JSON. Both id vintages resolve. It refuses at
  exit 2, writing nothing, when the record is not `proposed` (an accepted record
  is never accepted twice, so its stamp is never overwritten), when the id names
  no record: relay the diagnostic and
  its code. An agent may run it as well as a person: the commit that lands the
  acceptance carries the agent's `Assisted-by:` trailer, and that trailer is the
  disclosure, so the guard does not hold it back. Run it once the decision is in
  force, as the person has said, not to settle an open question. A binary from
  before the sub-verb refuses `decide accept <adr-id>` as one operand too many,
  at exit 2 with nothing written; take the update as the binary check above
  says, and do not edit the status by hand meanwhile.
- Bring the index table in the store README up to date — a decision missing
  from it is a decision a reader does not find. Where the table sits between
  `<!-- index: ... -->` markers it is generated: rerun the generator the README
  names rather than editing the rows. A row's title is the record's H1 and its
  status and date its frontmatter, so a wrong row is fixed in the record, then
  regenerated, and so is a row whose record was just accepted. Otherwise add
  the row by hand.
- Link it both ways: a supersession declares `supersedes` on the successor and
  `superseded_by` on the predecessor, and the record gate refuses a one-way pair.

## From anywhere in the tree

Every form resolves the repository root first, so the reported `path` is
relative to that root and not to the directory you happen to be standing in.
Outside a repository there is nothing to write into or list, and the verb
refuses rather than laying a store where it stands — a record filed outside
every checkout is committed by nothing and read by nothing. If a decisions
folder or an ADR store also exists below the repository root, the verb names it
on stderr and leaves it alone; relay that line, because records sitting there
reach no gate and no release cut.

Exit codes:

- **0** — recorded, listed or minted. Report the `id`, the `date` and the
  `path`; for an ADR, show the user the written skeleton.
- **1** — the decisions folder could not be read. Relay the diagnostic.
- **2** — refused, and **nothing was written**. Relay the diagnostic. The faults
  are a text or title with no slug-able characters in it, `--adr` with no title,
  more than one operand, a single bare word such as `list` (for a recording), a
  repository without the shared tier (for a recording), a `--door`, `--risk`,
  `--reverse`, `--file`, `--rule-text` or `--rule-issue` the record cannot
  carry, no rule-text declaration where the repository asks for one, a named
  text left unedited with no `--rule-issue` or with one that does not name it,
  `--rule-issue` without `--rule-text`, `--no-rule-text` beside either of them,
  a review mark refused by one of its checks, an id naming no decision, or a
  decision already marked, and a
  working directory with no repository above it, or one whose repository git
  will not answer for.
- **3**: Backed off in a main checkout, run by an agent's session or shared by
  two or more live sessions, and **nothing was written**. Run the verb from a
  worktree of your own, as the refusal names. That code is also the answer to a
  linked worktree when git ignores what the verb would write, with a message
  that tells what a person can still do, if anything, where it would otherwise
  advise a worktree, and when git gives no answer, with a message that carries
  its reason.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout. In a checkout the
person has listed in `~/.abcd.noindex/dogfood-roots`, or a worktree that
checkout records, `"${CLAUDE_PLUGIN_ROOT}/abcd" hook dogfood-binary` prints
the path of a build of the reviewed branch's tip, as the remote that line
declares last reported it, once it is ready: run that path in place of the
plugin-root binary, and the plugin-root binary while it prints nothing.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain decide` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd decide ["<text>" [--door <door>] [--risk <risk>] [--reverse "<steps>"] [--file <path>]... [--rule-text <path>]... [--rule-issue <iss-N>] [--no-rule-text] | --adr "<title>" | --list [--all] | --reviewed <dcn-id> [--keep]] [flags]`
  - An example call is `abcd decide "Decisions are one flat file each" --no-rule-text`.
  - What usually follows:
    - `abcd decide "<text>" --no-rule-text`, to record the next decision.
    - `abcd decide --adr "<title>"`, when a decision shapes the architecture and should be an ADR.
    - `abcd decide accept <adr-id>`, once a minted ADR's sections are written and the decision is in force.
- `abcd decide accept <adr-id> [flags]`
  - An example call is `abcd decide accept adr-2609010000000001`.
  - What usually follows:
    - `abcd decide`, to see the decisions recorded beside the accepted ADR.
<!-- /generated -->

**User input:** $ARGUMENTS
