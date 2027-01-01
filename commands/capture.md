---
name: capture
description: "File an issue from quoted text, or render the ledger's status bare: Writes one record, open or resolved; refuses a missing --remedy, a lone word or no checkout."
argument-hint: "[<text> --remedy <fix> [--reported-in <address>] [--fixed <what fixed it> --impact <impact>]] | list --open|--resolved|--wontfix|--all [--critical] [--major] [--minor] [--nitpick] | link <iss-N> [--blocked-by <iss-M,...>] [--unblock <iss-M,...>] | promote <iss-N> [--grounds \"<token>: <text>\"] [--intent <itd-N>] | promote <rdi-N> [--intent <itd-N>] | resolve <iss-N> <note> --impact <additive|breaking|fix|internal> [--grounds \"<token>: <text>\"] [--intent <itd-N>] [--spec <spc-N>] [--commit <sha>] [--dry-run] | wontfix <iss-N> <reason> [--duplicates <iss-N|itd-N,...>] [--dry-run] | defer <iss-N> --after <vX.Y.Z> --reason <text> | remedy <iss-N> <text> | reported <iss-N> <address> | disposition <rdi-N> --state <accepted|rejected|declined|held> | admit <rdi-N> --grounds \"<why>\" | surprise --occasioned-by <rdi-N|adm-N|dsp-N> \"<what>\" | reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds \"<why>\" [--open] | reframe --complete <rfm-N> | mentions [--ref <branch>] [--code | --record] | migrate [--apply] | owed [--settled] | owed --untested|--doubt|--handed-up|--private - | owed <handle>... --captured <iss-N>|--settled <record>|--refuted <test>|--own <run>|--not-a-finding <reason>|--private"
block: people
---

# `/abcd:capture` — issue ledger

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain capture`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

The lightweight write side of the structured issue ledger under
`.abcd/work/issues/`. Every issue gets a stable `iss-N` id, schema-checked
frontmatter, and folder-as-status (`open/`, `resolved/`, `wontfix/`). Bare
invocation **performs zero writes**.

Every verb here addresses the CHECKOUT's ledger, whichever directory of the
working tree it runs in: the repository root is resolved from the working
directory, never taken to be it. Outside a git checkout there is no ledger to
address, so every verb exits 2 and writes nothing — the ledger is per-repository,
and a record filed outside one is committed by nothing and read by nothing. When
a ledger also sits between the working directory and the checkout root, the verb
names it on stderr and leaves it exactly where it is; report that line to the
user, because the records under it reach no gate and no release cut, and only
they can tell a deliberate fixture store from one a stray capture left behind.

Every verb also names the ledger it addressed: in the plain render, one stderr
line `abcd capture: ledger of <checkout> on branch <branch>`; with `--json`, a
`ledger` member carrying `checkout` and `branch`. `capture owed` keeps its list
outside the ledger, so its `--json` carries no `ledger` member. The ledger is per checkout, so
a record filed in another worktree is not found here; when a verb reports an id
missing, relay which checkout and branch it looked in.

## Status (bare)

To render recent captures and counts:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture --json
```

Summarise the JSON for the user: `open_count` / `resolved_count` /
`wontfix_count`, and for each entry in `recent_open` its `id`, `severity`, and
`slug`. No `iss-*.md` file is created, moved, or mutated by this invocation.

When `uncommitted_count` is non-zero, say how many records are not committed
and name the `recent_open` entries carrying `uncommitted: true`: an untracked or
changed record file is in no state to any other branch, worktree or gate until it
is committed.

In a terminal, `abcd capture` without `--json` draws a summary: the open issues
counted over a tree by severity, most urgent first, the command that lists each
severity in grey under it, the resolved and wontfix counts with the command that
lists each, the reading items nobody has answered counted on a line of their own,
a short warning for records the reader refused or that are not committed, and
the drain's dry run as the command to run next:

      abcd capture

      1,617 open issues
         ├─ Major                    83
         │  abcd capture list --major
         ├─ Minor                 1,406
         │  abcd capture list --minor
         └─ Nitpick                 128
            abcd capture list --nitpick
      3,070 resolved
      abcd capture list --resolved
      824 wontfix
      abcd capture list --wontfix

      Run abcd drain --dry-run

It is never wider than 52 columns, nor than the tree it draws; with no colour (a
pipe, `NO_COLOR`, `TERM=dumb`) it is the same text with no escapes, and without
a UTF-8 locale the tree is drawn in ASCII. A refused record's warning carries
`abcd capture list --skipped` under it, which lists each one, and the reading
line carries `abcd capture --show reading`, which lists each reading item
nobody has answered, each held one with its exit condition and each tree the
walk declined to read, one terminal-safe line each (`--show` refuses beside
text, another value or `--json`). The recent issues are `--json`'s.

When `skipped_count` is non-zero, say so: those are files that claim to be
records and that none of the three totals counts, because the reader refused
them. Each entry in `skipped` carries its `path`, the `layer` that refused it
and the `error`. The layer tells the user which side to fix: `filename` (the
name is not a well-formed record name), `read` (the guarded read refused the
file itself, such as a symlink or an oversize body), `frontmatter` (the bytes do
not parse), `schema` (a key or value the issue schema does not accept) or
`invariant` (the record disagrees with its filename or with the folder holding
it). A status directory that exists and cannot be listed is not an entry:
the board and `list` count nothing from a ledger they could not read, so they
exit 1 naming the directory.

**Which ledger?** A half-formed observation, question, or nitpick goes to
`/abcd:capture "…"`; a user-facing change you want to ship goes to
`/abcd:intent "…"`. For a big, unproven idea there is an optional third route:
`/abcd:ideate` runs the admission gauntlet and records the verdict either way.
It is a pointer, never a precondition. A capture is one line of text plus one
line of remedy: every new issue names the fix it proposes, so the filing
carries the first step towards closing it.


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
the message states as much. Only a folder or file this verb writes counts. A
practice run of `resolve` or `wontfix` is refused the same way, and so is a
linked worktree where git cannot answer. `migrate` without `--apply` only
reports, and is not refused. An agent's session in the main checkout, and anyone
in one two or more live sessions share, is given the same way out in place of a
worktree. Pass the refusal on and suggest no other route: running that command
falls to the person, who does it in the main checkout from a terminal of theirs
(iss-2612232149566399).
## Capture an issue

Append a structured issue from free-form text:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture "<text>" --remedy "<the fix it proposes>" --json
```

`--remedy` is required: every new issue carries the fix it proposes, one line,
written as the record's `remedy:` field, and `abcd drain` reads it to decide
whether the issue needs no decision. A capture without it, or with a blank one,
is refused (exit 2, nothing written) with a message naming the flag. When no
fix was given, ask the product thinker for it, under a `Product` chip; when they have none yet, let them choose the fix rather than
inventing one for them. Write the fix they give in your own plain words, keeping
its meaning, never quoted. A remedy chosen in an autonomous run cites its
grounds in the record's text: where the fix depends on outside practice, a
prior-art or state-of-the-art check (principle `prefer-sota`) names what it
rests on, so the choice is not a guess repeated from memory. `none (filed automatically)` is the one value abcd's own
automatic filers write when they have no fix of a person's (the consistency
pass, and every promoted inbox report, whose sender's proposal stays in its
text); a drain skips a record carrying it until a
person writes a real remedy with `capture remedy`, below, and `--remedy` refuses
it from a person, whatever its case, so the value always means a machine filed
the record. A record filed before the remedy was required carries none; it
stays readable and valid, and a drain lists it as ineligible.

Provide provenance and taxonomy through flags when known (each falls back to a
default): `--severity` (`nitpick|minor|major|critical`, default `minor`),
`--category` (default `observation`), `--source` (default `user-observation`),
`--found-during` (session/command context, default `manual-capture`),
`--found-at` (optional repo-relative path, which must exist in this checkout,
or a conceptual location in words; a path that leaves the checkout or does not
resolve in it is refused, exit 2, and nothing is written), `--lapsed-at` (RFC 3339 instant in
UTC at which a recorded discipline gave way — the lapse itself, never the
write-up), `--slug` (overrides the slug derived from the text), `--blocked-by`
(comma-separated `iss-N` ids this issue depends on; each must already exist in
the ledger, and an edge to a record captured later is written afterwards with
`link`, below), `--production-mode`
(`hand-written|dictated-and-formatted|scribe-transcribed`, default: the repo's
declared mode, else `hand-written`). `--severity`, `--category` and `--source`
are closed sets, and their help names every member; a value outside one is
refused (exit 2, nothing written) with a message naming the flag and the values
it accepts, so relay the set and pick from it rather than guessing again. Report the new `id`, `status`, and `path` from the JSON. Report `redacted`
too whenever it is non-zero: it counts the spans rewritten before the text was
written, and the user needs to know their wording was changed. Report
`redaction_degraded` whenever it is present: it says the text was redacted with
less than the full scan, including a repository's armed gitleaks
(`.abcd/config/gitleaks.json`) whose binary is not installed or whose run
failed. The record is written either way. When
`uncommitted` is true, say that the record is not in git yet: until it is
committed no other branch, worktree or gate can see it. When `no_location` is
true, no `--found-at` was given: the record is written all the same, and the
verb says (on stderr in the plain render) that it names no location in this
checkout. Relay that, because a finding about another repository has exactly
that shape.
When `holds_cut` is true the record is open and major or critical: the verb
says (on stderr in the plain render) that once committed it holds the next
release cut until it is fixed, wontfixed or deferred with `abcd capture defer`.
Relay that too.

`--reported-in <address>` names the outside report the issue came from; give
it once for each address; one record holds ten at most. An address has to use
`https`, lie in the same repository as the `origin` remote, and point by
number at one issue, pull request or discussion; a user, port, query or
fragment in it is refused. The record gets `reported_in` and the sentence
"Please credit whoever reported this in the same change that fixes it."
That sentence is the body's last paragraph, except where the body has a
`## Grounds` section, which it then precedes. A refused address writes nothing and is not repeated in the
refusal; relay the rule it names. Where git does not say where `origin` is, in
time or at all, the refusal says that instead, the address is left unchecked,
and the same command is the thing to run again. Where an ssh `origin` names
the same path under an ssh alias, on a port or on a host under the forge's,
the two cannot be compared and the refusal says that; an `origin` on the
forge's own host ends it, as does a `url.<base>.insteadOf` rule in the
repository's own git configuration (abcd reads no rule from the person's
global one). Never put the reporter's name or mail address in the record.

`--category lapse` takes `--lapsed-at`, which has no default: a lapse capture
that omits it records no instant, never the write-up time. The refusal on an
omitted instant is parked (iss-2609091009111294) until the rethink of the reading
work settles what a lapse record must carry; the instant the discipline gave way
is still what the flag exists to record, and a value that is given must be an
RFC 3339 instant.

### A finding the change at hand fixes

A confirmed finding is always captured, fixed or not. One the change you are
working on fixes is filed and resolved in one command:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture "<text>" --remedy "<the fix it proposes>" --fixed "<what fixed it>" --impact <additive|breaking|fix|internal> --json
```

`--fixed` names what fixed it and writes the record straight into `resolved/`
with that note as its resolution; `--impact` is the product impact a resolved
record carries, with no default, as `resolve` requires. Every check of a
capture and of a resolve is made first, so a refusal (exit 2) writes nothing,
and the JSON's `status` is `resolved`. The change that carries the fix says so
with a `Resolves: iss-N` trailer, which `lint-issues` accepts because the
record enters `resolved/` in the same change. A fix outside what the lane has
reserved is not made there: capture the finding and leave it open.

### A likely double is linked, never refused

Before the record is written, the text is matched against every open and
resolved issue's body and every intent's title and press release. The match is
a lexical heuristic and says so in its output: the score is the share of the
new text's terms another record already holds, each term weighted by how rare
it is across the records compared. A record at or above the threshold (`0.6`
by default) is written onto the new one as a typed link, at most three of them,
best first:

- `duplicates: [<id>]` when the two hold each other's terms: the same finding
  filed again;
- `refines: [<id>]` when the other record holds this one's terms and a good
  deal more: this one is the narrower case.

Nothing is refused or dropped. The JSON's `match` object carries `matches`
(each with `id`, `relation`, `score`, `reverse`, `linked` and `shared_terms`),
`near_misses` (the best five below the threshold, with their scores),
`threshold`, and `skipped` when nothing was compared: a text with fewer than
eight distinct terms, a record set that could not be read, or a match
configuration the reader refuses. Relay each match with its id and relation,
and ask the technical facilitator to confirm it, under a `Tech` chip; while `facilitator.mode` is auto, confirm or remove it yourself and ask no one. A confirmed link is left as it is; a wrong one is removed by deleting its
line, which leaves an ordinary record. The match
never proposes `reverses` or `supersedes`: a reversal is a person's judgement.

The threshold and the compared fields are configuration: `match.threshold`
and `match.fields` (any of `issue.body`, `intent.title`,
`intent.press_release`) in `.abcd/config.json`, or in `~/.abcd.noindex/config.json`
for every checkout on the machine.

## Disclosure: where a record came from and how its text was produced

Intent, spec and issue records carry two frontmatter keys, written by the
commands that mint them, and no flag carries either as free text. Records of
other families — a disposition, for one — carry neither.

`origin` is **derived from which command ran** and has no flag at all:
`researcher-authored` for text written directly rather than derived (it names
the route, not whether a person or an agent ran the command),
`extracted-from-record` for `capture promote <iss-N>` — an issue is something a
person noticed — and
`contributed-by-reading <rdg-N>/<rdi-N>`, which `capture promote <rdi-N>` mints
when it derives a draft from an accepted reading item, naming the item's run and
id. It is stamped when the record is minted and never rewritten: where a record
came from does not change when it is resolved, and linking an existing draft
with `--intent` leaves its `origin` alone.

`production_mode` is the closed choice `--production-mode` carries:
`hand-written`, `dictated-and-formatted`, or `scribe-transcribed`. Any other
value is refused and nothing is written. On `capture` and `capture promote` an
absent flag takes the repo's declared default from `.abcd/config/provenance.json`
(or, in a repository not yet migrated, the `production_mode` of its
`.abcd/config/identity.json`), falling back to `hand-written`. On `capture resolve` and `capture wontfix` the
flag **restamps** the record — a resolution note is new text with its own mode —
and an absent flag leaves the record's existing stamp alone. A restamp of a
record that predates disclosure (one carrying no `origin`), or of one whose
`origin` is outside the vocabulary, is refused before anything is written,
because the pair is written together or not at all, and exits 1 (a
`--production-mode` value outside the vocabulary exits 2); re-run without the
flag. A record carrying a valid `origin` and no `production_mode` is completed
into the pair by the restamp. Such a record still resolves normally.

Neither key touches authorship: they are disclosure at field granularity, on the
same footing as the `Assisted-by:` trailer at commit granularity. Population is
forward-only, so a record written before the keys existed carries neither, and
nothing backfills it.

The `record_provenance` record-lint rule reports a record carrying the pair in a
shape no write path produces: a value outside its set, one key without the
other, `extracted-from-record` with no `related_issues` back-edge, a reading
pointer that resolves to no reading record, a reading pointer whose item the
`related_issues` back-edge does not name, or a reading pointer naming an item
whose own `related_intents` names some other record — the two are one join
written twice, and the rule reads it from both ends. A hand edit that types a legal value
in a legal combination is byte-identical to a command's write, so the rule
catches implausible hand edits, not all of them.

Issue text the site renderer refuses is refused at the write (exit 2, nothing
written), with the construct named, because the record gate would refuse the
same body at its next run. That covers a placeholder named after a void HTML
element (`<input>`, `<link>`), inline HTML (a tag with attributes, a closing
tag, or an element with its closing tag), an unclosed code span, a
reference-form image, and a reference link to a label the body does not
define, where it defines any. A `capture defer` reason is held to the
renderer too, and more strictly, as a grounds entry is: a line appended to a
record may carry no image and no reference link at all. Put a placeholder, a
path or code in a code span.

A single whitespace-free word is refused (exit 2, nothing written): a lone
token reads as a mistyped sub-verb, never as issue text. A near-miss of a real
sub-verb is refused the same way, with the correction named, so a two-word input
containing a space is not automatically safe. Neither is a word followed by an
issue id — `abcd capture closeit iss-1 "…"` is a sub-verb call by shape whatever <!-- facts-lint: historical -->
the word is, so it is refused whether or not any sub-verb is close enough to
suggest, and a refusal with nothing to suggest lists the sub-verbs the verb has.

Priority is **derived, never stored**: an issue is ranked lower while any of its
`--blocked-by` targets is still open, and `blocked_by` records the dependency in
one direction only (the inverse is computed). A target the reader had to skip
counts as open — it is still in `open/`, and being unreadable says nothing about
whether it was resolved — so it goes on blocking, with the skip reported in the
same result.

## Link: add or remove a dependency edge after capture

`--blocked-by` at capture time serves only the case where the blocker already
exists. The ordinary case is the other one — the blocker is captured after the
blocked record, or in another lane — and `link` is the verb that writes the edge
whichever record came first:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture link <iss-N> --blocked-by <iss-M,...> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture link <iss-N> --unblock <iss-M,...> --json
```

`--blocked-by` appends the given ids to the record's existing `blocked_by` list;
`--unblock` removes them. At least one of the two is required, both in one call
are allowed, and the removals are applied **before** the additions — so the same
id on both sides is removed and re-added, a net no-op. The subject may sit in
any status folder and never moves: a resolved record's edges are history, still
editable. Report the `id`, `path` and `blocked_by` (the list **after** the
write) from the JSON; the plain render is one line carrying the same three.

The targets are validated exactly as the capture-time flag validates them — one
validator, two callers — and every refusal writes nothing: an id that is not
`iss-N`, a record naming itself (a record cannot block itself), and a target
absent from the ledger in every status folder, which is refused naming the two
places the field is documented (`.abcd/work/issues/README.md`, its "Derived
priority" section, and this page). Blocking on a resolved or wontfix target is
legal — existence is what the edge claims, and whether it still holds anything
up is the derived view's question. Duplicates collapse, so linking an edge the
record already carries succeeds unchanged. An `--unblock` of an id the list does
not currently hold is refused naming the current list: removing an edge that is
not there is a wrong belief about the record, not a no-op. When the last edge is
removed the key is dropped, and the record reads as one captured without the
flag.

The write goes through the ledger's in-place frontmatter rewrite, so the list
is spelled exactly as capture spells it and the derived-priority view picks the
change up on the next `list` or status render with nothing else to run.

## Findings owed a capture

abcd keeps a list of findings under its own home, keyed on the repository's
root commit, so it outlives the worktree a finding was met in and is never
dropped by age or by a new session. It is not the ledger: an entry on it is a
finding met on the way and not yet answered, and the ledger is what answers it.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture owed --json                     # what is owed, writes nothing
"${CLAUDE_PLUGIN_ROOT}/abcd" capture owed --settled --json           # the last fifty settled
printf '%s\n' "<one line>" | "${CLAUDE_PLUGIN_ROOT}/abcd" capture owed --untested - --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture owed <handle>... --captured <iss-N> --json
```

Bare, it lists the open entries of the whole repository for this account,
every checkout and session, this checkout's first, a hundred at most and then
the count (`more`), each by its handle (`f-` and eight characters), kind and
text. It writes nothing. `--settled` lists the last fifty settled entries, each
with its act and the record, reason or run it was settled by.

`--untested -`, `--doubt -` and `--handed-up -` each put one entry, its line
read from standard input, for this checkout and the session of the
environment: a finding not yet tested, one in doubt on which side of the line
it falls (a fault there before the change began, or one the change itself made
and removes before it lands), and one confirmed and handed up by an agent that
may not write. The text is redacted as a capture's is before it is kept. The
same line put twice in one session is one entry.

Handles and one clearing flag settle them. Which flag clears which kind:

| Kind | `--captured` | `--settled` | `--refuted` | `--own` | `--not-a-finding` | `--private` |
| --- | --- | --- | --- | --- | --- | --- |
| `untested`, `handed-up`, `known` | yes | yes | yes | | | yes |
| `doubt` | yes | yes | | | | |
| `line` | yes | yes | yes | | yes | yes |
| `check` | yes | yes | | yes | | yes |
| `private` | the person | the person | the person | | | |

`--captured <iss-N>` names the issue that captures it, fixed or not, and holds
for an issue the default branch has open, or one it lacks that is open or
resolved in this checkout (filed in this change). `--settled <record>` (or
`--settled=<record>`) names an open issue, a wontfix, an ADR or a decision that
settles it. A record that does not answer the claim (a resolved issue on the
default branch, a wontfix for `--captured`) is refused naming its state, and an
issue no ledger holds carries `capture/unknown-issue`. `--refuted "<test>"`
names the test that refuted it, `--own "<run>"` the run on the base that shows
a failing check is the change's own, and `--not-a-finding "<reason>"` one line
of reason; each is kept with the settled entry when the settle is typed in the
checkout the entry was put from. From any other checkout the act is kept and
the reason withheld, so a settle never reads another checkout's scanner
configuration. An act the table does not mark
is refused (`capture/invalid-input`) and the entry stays open. Two acts at once
are `usage/flag-conflict`. The verb writes only under abcd's home, so a main
checkout two sessions share is not refused.

**Private findings.** A finding unsafe to publish goes on the private list with
`--private -` (its text on standard input), or is moved there with
`<handle>... --private`. Its text is printed only where standard input and
standard output are a terminal, no agent host's session marker is set and no
stage runs; everywhere else, and always in `--json`, the count alone
(`private_count`). That holds for a settled private entry too: `--settled`
counts it and shows nothing of it, not even its handle or the reason it was
settled by. Only a caller who passes that test settles a private entry. The
test keeps a cooperating agent from printing or clearing a private finding by
mistake; it is not a wall against an agent of the same account, which can read
the list's files or open a terminal of its own. Never echo a private text into
the conversation, a record or a commit. A vulnerability still goes to a private
advisory on the forge; the private list does not replace it.

A clearing flag reads no standard input, so a `-` beside handles is refused
(`usage/extra-argument`): put a finding and settle one in two calls.

The board's facilitator view gives the list's count and this command, and
`abcd --json` carries it as `findings`.

## Query the ledger

`list` is the one earned filter-flag exception — a filter is **required**:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture list --open --json      # or --resolved / --wontfix / --all
```

The unfiltered form `abcd capture list` exits 2 with a "choose a filter"
message; there is no implicit default.

Without `--json`, the filter lists every matching issue, one row each under
the title block, in the JSON list's derived-priority order (below), within 52
columns: the id, the severity (under `--all` the state before it), the slug cut
to fit, then `[blocked-by …]` naming the open records still blocking it and
`[uncommitted]` when git reports the file as not committed, and in grey under
the row the first line of the record cut at a word:

      abcd capture open

      iss-7   critical  abcd-launches-autonomous-bug-hu…
                        abcd launches autonomous bug…
      iss-92  major     hunch-unverified [uncommitted]
      iss-93  minor     board-drops… [blocked-by iss-92]

      Run abcd drain --dry-run

`--critical`, `--major`, `--minor` and `--nitpick` narrow the rows to that
severity. A severity alone lists the open issues; it combines with a state
(`--resolved --major`) and with the other severities (`--critical --major`).
With a severity, `--json` carries only the issues it lists. A record the reader
refused is never a row: a warning counts them, and `abcd capture list
--skipped`, given alone, lists each across every state, its path, the layer
that refused it and the error, one terminal-safe line each.

**One id, one status folder.** Every read — `list`, the bare `abcd capture`
board, and `abcd <iss-N>` — refuses when one id is claimed by two record files,
naming both. The status folder *is* the record's status, so an id sitting in
`open/` and `resolved/` at once has no defined status to report, and rendering it
would mean printing two contradictory rows or picking one arbitrarily. The state
is a merge artefact rather than a hand edit: a record committed to the default
branch after a branch was cut from it, and then resolved on that branch, arrives
as an add on one side and a delete-plus-add on the other, which rename detection
does not pair. Relay the refusal; the fix is to move or remove one of the two
files so the ledger says which status the record is in. The convention that
keeps the state from arising holds in any repository abcd manages: A record is
resolved on the branch that carries it. A record captured on a branch is
resolved on that branch, or after it lands, and never re-added to the default
branch while the branch is still open; resolving it from a second branch
produces the same duplicate once both land. Summarise each issue's `id`, `status`,
`severity`, and `slug`. The JSON list is returned in **derived-priority order**:
unblocked issues first, then by severity (`critical` → `nitpick`); rows still
blocked by an open dependency are demoted and carry the open blockers in
`blocked_by_open`.

## Which open issues may already be fixed

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture mentions --json          # or --ref <branch>
```

`mentions` reads the default branch's history and lists the open records its
commit messages name. It is **advisory and strictly read-only**: it resolves
nothing, moves nothing, and writes nothing. A mention is not a fix, and the row
exists so a human reads the commit and decides.

The rule it complements is the resolution gate's: a commit message, or a
pull-request title **or body**, that names an `iss-N` must declare its relation
to it — `Resolves: iss-N` for a change that fixes it, `Refs: iss-N` for one that
touched it without fixing it. One line may name several records
(`Refs: iss-1, iss-2`); the two spellings are the whole vocabulary. That gate
runs before a merge and cannot reach backwards, so this listing is what reads
the history a repository already has.

Each row carries the strongest evidence found for the record, rows are ordered
strongest first, and a row's own evidence is ranked the same way — so the commit
shown is the one to read, not merely the latest one that named the record:

| Strength | What it means |
|---|---|
| `resolves` | a commit declared `Resolves: iss-N` and the record is still in `open/` — somebody said it was fixed and the ledger never moved |
| `tree` | a commit that changed something outside `.abcd/` named the record |
| `record` | only the record tiers changed — somebody wrote *about* the record |

Two mentions are deliberately silent. A commit that **filed** the record names
the id it is filing: that is provenance, not evidence, and it is the commonest
mention in any ledger's history. A commit that declared `Refs: iss-N` said in
so many words that it did not fix it, and the listing takes the author at their
word — reporting it anyway would teach people to stop declaring.

Without `--json`, `mentions` draws a summary: how many open issues the history
names, the walk in grey beneath it, a tree by how they were named, and the
command to run next, with the caution that a mention is not a fix beneath it:

      abcd capture mentions

      27 maybe fixed
      from 12,990 commits on main
         ├─ Named in code            13
         │  abcd capture mentions --code
         └─ Named in a record        14
            abcd capture mentions --record

      Run git show 4c1d2e3f5a6b
          A mention is not a fix

`--code` lists the rows named in code (`tree`) and `--record` those named in a
record alone, one short row each: the id and the subject of the commit that named
it most strongly, with `git show` of the first row's commit as the Run line. A
`resolves` mention is counted as "Declared fixed", and the summary lists each
one under the counts, its id and the subject of the commit
that declared it fixed, with `git show <sha>` of that commit beneath; the first
of those is the Run line, since the commit is what to read before resolving.
`--code` with `--record` exits 2.

Relay the `id`, `strength` and the naming commit; the JSON carries every mention
under `evidence`. The next move is a human's: read the commit, then
`capture resolve <iss-N> "<what fixed it>" --commit <sha> --dry-run` with its impact and
grounds, then the same call without `--dry-run`, or leave the record open.

## Grounds: why this triage, not just which one

Every triage route records the CONJECTURE being acted on. The vocabulary is
closed — `pursued`, `deferred`, `declined` — and the text is free prose:

```bash
--grounds "pursued: <what is expected, and what would show it wrong>"
```

`promote <iss-N>` and `resolve` record it when it is given and write no entry
when it is not: the refusal on an absent value is parked (iss-2609091009111294)
until the rethink of the reading work settles what a human is asked for at a
triage. A malformed value is still refused — an unknown token, a missing colon,
a text below the substance floor, or a text the site cannot render (an unclosed
backtick, an image, raw HTML, a reference link), since the entry is append-only
and the record must still build. A wontfix reason is held to that last check
too, because its `declined:` entry is written from it. Every grounds refusal is
a usage error at exit 2, on all three routes.
`promote <rdi-N>` is the one route that takes no grounds and refuses one handed
to it: a reading item states its conjecture in its disposition, which promote
already refuses to act without, so a second one here would reach no record.
`wontfix` does not, because its reason is already mandatory — it stamps
`declined: <reason>` from the reason it already takes, and
`--grounds "declined: <text>"` overrides that text for the case where the
conjecture and the user-facing reason are not the same sentence.
The token there stays `declined`: a wontfix IS the non-action that value names.
When the record's body leaves an HTML comment or a fence open, every line below
the opener is masked and no appended entry can be read, so every route that would
append one refuses and writes nothing — a wontfix always, since it always appends.
The refusal names the construct and its body line. The repair is a hand edit:
close or remove the opener in a text editor, then re-run. Promote and resolve
given no `--grounds` append nothing and act.

**Ask the product thinker for the expectation and its falsifier** (asked under a
`Product` chip). "Promoted it because it is next"
restates the decision and records nothing; "promoted it because we expect a
stamped identity to survive rewording, which nothing else does" is a conjecture
somebody can later find wrong. abcd refuses only the degenerate texts — empty,
too short, or the vocabulary word repeated back — and cannot tell a conjecture
from a restatement. That part is yours: put the question to the product thinker and
record their answer in your own plain words, keeping its meaning and naming it
as theirs (the product thinker expects ...), never quoted.

The value is APPENDED as a `- <token>: <text>` bullet under the record's
`## Grounds` heading, never set in frontmatter, so a record promoted and then
resolved carries both conjectures: the earlier one is what a later reader checks
the outcome against. It is scanned before it is committed, so report `redacted`
whenever it is non-zero.

## Resolve / wontfix

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture resolve <iss-N> "<resolution-note>" --impact <additive|breaking|fix|internal> --grounds "<token>: <text>" --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture resolve <iss-N> "<resolution-note>" --impact <additive|breaking|fix|internal> --grounds "<token>: <text>" --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture wontfix <iss-N> "<reason>" [--duplicates <iss-N|itd-N,...>] --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture wontfix <iss-N> "<reason>" [--duplicates <iss-N|itd-N,...>] --json
```

**The dry run comes first, every time.** Both verbs move a record and rewrite
the files that link it, so each real run stands on a dry run of the same call:
the same arguments with `--dry-run` added. The dry run makes every check the
real run makes, so it refuses exactly as the real run would, with the same
code and exit, and it moves, writes and deletes nothing. Its JSON is the
result the real run would return, then `"dry_run": true`, `would_write` (each
`path`, its `action` — `move` with the `from` it leaves, or `replace` — and
`bytes`, the size it would have), `would_do`, and `real_run` (the `command` it admits, as
it would be typed, and the instant `before` which it must run); the text
render prints one line per write and that command. Show the user that list before running the command for real. The dry
run leaves one receipt in the checkout's local tier
(`.abcd/.work.local/dry-runs/`), keyed on the call and on what it read: the
checkout's HEAD and the bytes of every file the plan touches. The real run
plans again, then refuses with `dry-run/required` (exit 2, nothing written)
when no dry run of that call is on record, when it is older than 30 minutes, or
when HEAD or any of those files changed since it ran, naming which. A real run
consumes its receipt, so the next real run needs a dry run of its own.
`--json` is not part of the call, so a dry run in text admits a real run in
JSON.

When the issue is closed because it duplicates another record, pass that record
with `--duplicates` (an issue or an intent id, comma-separated for several): it
writes the typed `duplicates:` link, so the relation is a field a machine reader
sees and not only prose in the reason. Each id must exist and must not be the
issue itself; a refusal writes nothing.

Each moves the issue out of `open/` and records the note; report the `id` and
the `from_status -> to_status` transition from the JSON. Report `redacted` too
whenever it is non-zero: these paths redact the note exactly as `capture` does,
but their human render stays silent, so the caller learns their wording was
rewritten only if you relay it.

Moving the issue repoints every relative markdown link in the tree that named
it in `open/` — an ADR, a draft intent, a sibling issue — and the moved issue's
own links, which were written from `open/`. The JSON lists each rewrite under
`relinked` (`file`, `line`, `from`, `to`) and the text render prints them;
report them, because they are files the verb changed beyond the issue. A link
that never resolved is left as written. A repoint that fails part-way leaves
the transition standing and warns on stderr; record-lint's `links_resolve`
then names each link left behind.

An id this checkout's ledger does not hold is refused. When a peer holds it —
a sibling worktree or a local branch (see `/abcd:peers`) — `resolve` names
the peer's branch, path and folder instead of answering not found: the record
lives there, so relay that rather than capturing it again here. `wontfix`
reports the id unknown and names no peer, so check `/abcd:peers` before
capturing it again.

Every refusal of a ledger verb's own input exits 2 and writes nothing: an id
the ledger does not hold (or one a peer holds), a record already out of
`open/`, a malformed id, and a flag value outside its shape or naming nothing,
on `resolve`, `wontfix`, `defer`, `link` and the capture write alike. On
`promote`, an `--intent` that is malformed or names no intent, and an issue
already promoted, exit 1, as does the restamp refusal above.
The reading ledger's verbs keep the same code. `disposition`, `admit`,
`surprise` and `reframe` exit 2 on an item, occasion or record id that is
malformed or names nothing, a ground or flag value outside its shape, a request
the standing records do not admit (a second answer citing none, an item already
admitted, an admission over an answer in another state, a second open reframe,
a reframe with nothing to record or an occasion not committed before the
rewrite), and an answer or admission before characterisation; `mentions` exits
2 on a `--ref` that names no commit. Exit 1 is a fault: the ledger could not be
read or moved, a record in it contradicts itself (a tangled or contested set of
answers only a hand edit repairs), or a `--found-at` path could not be checked
against the checkout for a reason other than its absence. `migrate` takes no
input to refuse, so each of its failures is a fault. Tell the user which
input was refused, from the message, rather than retrying the same command.

`resolve` requires `--impact`: a resolved issue is in the release set, so it
carries the product judgement the version derivation reads (`additive`,
`breaking`, `fix`, or `internal` — plumbing invisible to users). There is no
default; an absent or misspelled impact is refused rather than guessed, so the
record always satisfies the `issue_impact_valid` gate. `wontfix` takes no impact
(a non-action ships nothing). Both take `--production-mode`, which restamps the
record rather than defaulting it (see the disclosure section above).

`resolve` also takes optional provenance — the structured `resolved_by` pointer
to what fixed the issue: `--intent <itd-N>`, `--spec <spc-N>`, `--commit <sha>`,
in any combination. Supply them whenever the fixing record is known — that is
what keeps the trail six months later. Ids must exist in their record store
(any bucket); the sha is 7–64 hex chars and, in a git checkout, must name a
commit HEAD reaches: one on a branch not yet merged in is refused, naming the
branch, so stamp it once the fix is merged. An unknown id, a malformed value or
an unreachable commit refuses the whole resolve and writes nothing.

**A fix and its resolution are two commits in one change.** `--commit` names a
commit that already exists, so the resolution cannot ride the commit it names.
The protocol is: commit the fix (its message carries `Refs: iss-N`), run
`capture resolve iss-N "<what fixed it>" --commit <that sha>`, then commit the
move to `resolved/` with the `Resolves: iss-N` trailer. Both commits land in the
same pull request, so the change that fixes the issue is also the change that
resolves it. A squash or rebase merge rewrites the named sha away; re-point the
record at the commit that landed when that happens.

`resolve` also takes `--shipped-in <vX.Y.Z>`, a MIGRATION flag for the
ledger-hygiene case: closing a record whose fix was RELEASED LONG AGO. A
repository abcd manages from its first commit should never need it — resolution
rides the fixing commit there, so the release cut is right without it. The release derivation leaves such a
record out of the current cut, so a sweep that closes old records cannot make the
next release announce their fixes as new. Use it only when the work genuinely
shipped in a named earlier release; absent means "this cut", and abcd never
infers it. `resolve` shape-checks the value only (`vMAJOR.MINOR.PATCH`); that the
tag exists and the release being measured from can reach it is enforced later, at
release derivation, which keeps a wrong-version record IN the cut with a stated
reason rather than dropping it silently.

With no provenance flags the record is byte-identical to a
plain resolve: provenance is optional, never guessed. The written members come
back in the JSON as `resolved_by`. `wontfix` takes no provenance — a non-action
points at nothing.

## Defer a finding past the current release cut

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture defer <iss-N> --after <vX.Y.Z> --reason "<why it is carried past this cut>" --json
```

The release cut refuses to ship past a `major` or `critical` record that was
captured, raised to that grade or reopened since the last release and is still
open, and one sanctioned way past it is a deferral stated out loud. `defer` writes it: `deferred_after` (the anchor tag)
and `deferral_reason` in the record's frontmatter, and a dated
`## Deferral <date>` section appended to its body. The record stays in `open/`.
A second deferral past the same anchor replaces that cycle's pair and section
rather than adding another, so the body carries one section per cycle.
Report the `id`, `deferred_after` and `deferral_reason` from the JSON, and tell
the user that the waiver lapses when the next release re-anchors, so it must be
renewed then or the finding fixed. Report `redacted` whenever it is non-zero.

`--after` must be the checkout's newest `vX.Y.Z` release tag, which is the anchor
the cut measures from; any other tag is refused, because the cut would not honour
it. Both flags are required. Everything the cut would not honour is refused and
nothing is written: an empty reason, a record that is not open, and a record
whose severity is neither `major` nor `critical`, since the guard never blocks on
one. Offer the user the other routes too — fix and resolve it, or `wontfix` it —
rather than defaulting to a deferral.

## Write the remedy onto an open issue

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture remedy <iss-N> "<the fix it proposes>" --json
```

`remedy` writes or replaces the `remedy:` field of an open issue. It is how a
person answers a record an automatic filer wrote with `none (filed
automatically)`, which a drain skips until then, and how a record filed before
the remedy was required gains one. The text is one line: runs of whitespace,
line breaks included, are folded to single spaces. Report the `id`, the `remedy`
written and, when the JSON carries it, the `previous` value it replaced, since a
replacement is never silent. Report `redacted` whenever it is non-zero. The
record stays in `open/`. Refused with exit 2 and nothing written: an empty text,
`none (filed automatically)` in any case (it would leave the record as the drain
already skips it), a malformed or unknown id, and a record that is not open.
When a person comes to write the real fix for a record filed with `none (filed
automatically)`, offer to run a state-of-the-art research pass first (principle
`prefer-sota`) before they write it, and let them decline.

## Add the address of an outside report

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture reported <iss-N> <address> --json
```

`reported` adds an address to the `reported_in` of an open issue, with the
sentence where the body lacks it. The same rules apply, the limit of ten among
them. An address the record already holds writes nothing (`already_there`); a
record that is not open is refused. An issue that was promoted earlier does
not pass the address on to its intent (iss-2612251756368086). Report the `id`,
`reported_in` and `path`.

## Answer a reading item

A reading record is what an instrument returned; the researcher's answer to one
is a **separate record**, keyed to the item:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture disposition <rdi-N> --state accepted --grounds "<why>" --json
```

The two are never one write, so the ledger can always show that a finding
existed before it was answered. Report the `id`, `item`, `state`, `position` and
`path` from the JSON.

**Where an `rdi-N` comes from.** This surface answers, admits, promotes and
records surprises about reading items; it does not produce them. The one writer
of the `rdi-N` family is the cold-reading ingest verb (`/abcd:reading`, `reading
ingest`), which owns the output contract a reading is validated against. Until a
reading has been ingested there is no reading item to answer, and `disposition`,
`admit`, `surprise` and `promote <rdi-N>` have nothing to act on.

Four states ship: `accepted` (at the widening position, acceptance IS
admission), `rejected` (asserts a purpose a later run tests), `declined` (the
widening position's own: the proposal was admissible and the researcher chose
otherwise), and `held` (directional, and requires `--exit-condition`). Which
states are available depends on the item's **position**, which the verb reads
off the keyed reading record — never from a flag, because a caller-supplied
position would let a disposition assert the rule it has to satisfy.

`--grounds` is required on every state except `held`. A second answer to one
item must cite the standing one with `--supersedes <dsp-N>`. Where **more than
one** answer already stands — two branches each answered the item and merged
cleanly — the verb refuses instead: a fresh answer supersedes at most one of them
and adds its own, so the contest would never shrink. Write
`supersedes_disposition` into the records that are no longer meant to stand, by
hand, until exactly one does.

The standing disposition of an item is the one no sibling supersedes, and the
superseded record stays in place, because a hold that vanished when it was
answered would take its own exit condition with it. `--recurs` cites prior item ids — the
researcher's confirmed recognition that something has come back, never a state
of its own. The machine's proposal of a repeat is the `duplicates:` or
`refines:` link `reading ingest` writes onto the item; a recurrence the
researcher confirms is cited here.

`disposition` and `admit` exit 2, writing nothing, on an item whose reading run
has no `run.json`, and so does a `--recurs` citation of such an item; `--recurs`
also refuses an id the ledger does not hold. Relay the refusal. An interrupted
ingest (bare `abcd reading` lists it) is run again in the checkout that ran it,
and the new ids are used. A finished one is never ingested again, which would
write its items twice: its folder is brought from that checkout or a commit.
Someone else may be working in that checkout, and any ingest run in it also
undoes the other ingests left half done there, so ask before touching it.
With neither way open the item cannot be answered: capture what it found as a
new issue.

`--hold-frame-location` and `--hold-moscow` are **reserved and dormant**: the
grammars are stated and a populated value is refused until activation is ruled.
No state means "already covered": an item nobody has answered is reported as
outstanding by `abcd capture --show reading` and record-lint, never named as a state, and a stored link to a
likely repeat is a proposal on the item, not an answer to it.

**At the widening position, characterise first and admit second.** No
disposition in any state (`accepted`, `declined` or `held`) and no admission is
written for a widening item until a committed comparative run names the item's
run. The refusal names the run and says what it is waiting for: the comparative
reading over that run, ingested through `/abcd:reading`. A comparative run
committed with an empty item set, the position not exercised, satisfies it too.
Every other position is answered with no comparative run anywhere. Relay the
refusal; do not write the record by hand to get past it: a run record without the
manifest the ingest writes beside it, or disagreeing with it, is refused by name.

## Admit a widening proposal

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture admit <rdi-N> --grounds "<why this proposal enters the candidate set>" --json
```

At the widening position acceptance **is** admission, so admitting is one act
that writes two records under the ledger lock: the item's `accepted`
disposition and an **admission record** (`adm-N`, under
`.abcd/work/issues/admissions/<run-id>/`) joining it to its run's candidate set.
Both carry the one ground given. Where an `accepted` disposition already stands,
the admission is written alone, and `--grounds` must be that disposition's
ground. Report the `admission`, `disposition`, `disposition_written`, `run` and
`path` from the JSON, and `redacted` whenever it is non-zero.

`--grounds` is free text with no `<token>:` prefix, held to the same substance
floor as every other grounds argument. Everything the verb refuses writes
nothing: an item at another position (answer it with `disposition` instead), an
item already admitted, a standing disposition in any other state (the refusal
names it and its state), more than one standing answer, a blank or degenerate
ground, a ground that differs from a standing acceptance's, any admission
before the comparative run, and an item whose run has no `run.json`, as under
disposition above. Declining is not this verb: it is `disposition
<rdi-N> --state declined --grounds "<why>"`.

## Record a surprise

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture surprise --occasioned-by <rdi-N|adm-N|dsp-N> "<what was unexpected>" --json
```

A **surprise entry** (`srp-N`, under `.abcd/work/issues/surprises/`) records
what was unexpected as its own record, never as a field on a disposition: the
text is its body and `occasioned_by` is its whole join. The occasion is a
reading item, an admission or a disposition this ledger holds, and nothing else.
Prose, a record of any other family and a handle naming nothing are refused, as
is a missing `--occasioned-by` and a text below the grounds floor; nothing is
written. Report the `id`, `occasioned_by` and `path`, and `redacted` whenever it
is non-zero. `/abcd <adm-N>` and `/abcd <srp-N>` describe either record and what
it joins to.

The committed-tree gate holds a record written by hand to the same shapes:
`record_schema` refuses an admission whose `grounds` carries no value on the
key's own line, an admission with no `proposal`, an admission whose `proposal`
names an item filed under another run or an item at a position other than
widening, a surprise whose `occasioned_by` is not an `rdi-N`, `adm-N` or `dsp-N` naming a record the
corpus holds, and either record filed in the other's store.
Carrying no value is judged by the kind of YAML node the value is, not by the
literal it is spelled with, so there is no list to fall outside of: empty,
whitespace (a non-breaking space and the zero-width runes included),
quoted-empty, quoted-whitespace, an empty flow collection (`[]`, `{}`), a YAML
null however it is written (`~`, `null`, `Null`, `NULL`, `!!null`, `!!null
null`, `!<tag:yaml.org,2002:null>`), a node that is nothing but a tag or an
anchor (`!!str ''`, `!!seq []`, `&anchor`), and a block scalar holding nothing
all carry nothing alike. An alias (`*alias`) is refused too, because the gate
reads one line at a time and cannot resolve it; to a full YAML reader an alias
to a defined anchor carries that anchor's value, so spell the value out. A trailing comment is stripped before the value
is judged, so it hides none of them.

The bare board and `abcd lint` count each widening run: its proposals, how many
were admitted, declined and held, and which carry neither an admission nor a
`declined` or `held` disposition (`reading_outstanding.widening_runs` in the
board's JSON). A
widening proposal carrying neither an admission nor a decline is also reported
on its own line, at `info`.

## Record a reframe

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds "<why the frame moved>" --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds "<why the frame moved>" --open --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture reframe --complete <rfm-N> --json
```

When a reading sends the researcher back to the frame rather than to the
artefact, the rewrite is recorded as a **reframe record** (`rfm-N`, under
`.abcd/work/issues/reframes/`). The frame is three committed surfaces at fixed
paths: the `## Construal` section of
`.abcd/development/brief/01-product/06-framing.md`, the glossary terms under
`.abcd/development/brief/glossary/` (each `README.md` index and the
`_template.md` scaffold excepted), and the scope chapter
`.abcd/development/brief/01-product/04-scope.md`. The record carries the
occasion, the SHA-256 fingerprint of each surface before and after the rewrite,
`changed` (the surfaces that moved) and the ground. The prior text of any
surface never enters it: the framing a rewrite abandons stays on the local side
(adr-55). The verb reads the surfaces itself, so no hash is supplied.

A reframe is written in one of three halves, and every render names which:

- **Whole**, after the rewrite is committed (no flag). All three surfaces in the
  working tree must match `HEAD`, or the verb refuses naming the one that does
  not. It walks the surfaces' history along first parents to the previous
  distinct committed state and writes both halves at once, so a rewrite a merge
  brought in is recorded against the state the merge's first parent held, as a
  squash of the same branch would be, whatever the commits' timestamps. A
  rewrite that lands as several commits on the first-parent line, a rebased
  branch among them, is different: the previous distinct state is the one
  before its last commit, so the whole write records that step alone. To record
  such a rewrite whole, open the record before its first commit and complete it
  after its last.
- **Open**, before the rewrite is committed (`--open`). The before fingerprints
  are `HEAD`'s and the after half is absent; the render names the completion.
  Only one record may be open at a time.
- **Completed** (`--complete rfm-N`), once the rewrite is committed. The verb
  walks back from `HEAD` to the state the record opened against and writes the
  after half. A rewrite spread over several commits, or brought in by a merge,
  pairs the same way, and `commits` says how many commits it crossed.

The occasion is a reading item, a disposition or a surprise this ledger holds,
and nothing else. The join is the operator's assertion, checked in one respect
only: the commit that added the occasion's record precedes the rewrite, or, for
`--open`, is already in `HEAD`'s history. That check is a floor, not a proof
that the occasion caused the rewrite. Report the `id`, `half`, `changed`,
`commits` and `path` from the JSON, and `redacted` whenever it is non-zero.

Everything the verb refuses writes nothing: an occasion outside the three
families or naming no record, an occasion not yet committed or committed after
the rewrite, a ground below the floor, uncommitted changes to a surface without
`--open`, a frame with no distinct prior committed state (the refusal says how
far back the fingerprintable history reaches: a state whose framing chapter has
no `Construal` section ends it), a second open record,
a completion in which no surface moved, and a completion whose before state the
surfaces' history no longer holds within 64 commits touching the frame (both
states named). The family is warm: no cold reading receives it, and every
manifest asserts its exclusion. `/abcd <rfm-N>` describes the record: its
occasion, its fingerprints and the surfaces that moved, or, while it is open,
the completion as its next move.

The committed-tree gate holds a hand-written reframe to the same shape:
`record_schema` refuses a blank ground, a missing before fingerprint, an unknown
key, a fingerprint that is not 64 lower-case hex, an after half present in part,
a `changed` naming anything but `construal`, `glossary` or `scope`, and an
occasion that is not an `rdi-N`, `dsp-N` or `srp-N` naming a record the corpus
holds.

## Promote an issue into an intent

When a one-line issue turns out to be a capability, graduate it without
retyping:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture promote <iss-N> --grounds "pursued: <conjecture>" --json
"${CLAUDE_PLUGIN_ROOT}/abcd" capture promote <rdi-N> --json   # a dispositioned reading item
```

One invocation mints a new intent draft under
`.abcd/development/intents/drafts/` — slug reused from the issue, body carrying
a by-id pointer ("Graduated from `iss-N`"), never a copy of the issue body —
and appends the minted `itd-N` to the issue's `related_intents`. The draft's
frontmatter records `related_issues: [iss-N]`, so the join reads from both ends,
and its `origin` reads `extracted-from-record` — the one arrival path a command
derives from what it did. The issue keeps its status folder: promotion is
orthogonal to fix-status and is not resolution.

"Promoted" is the pair, not either half: an issue may already name an intent it
is only related to (a `related_intents` entry that intent does not name back),
and that relation is kept and does not block the promotion. An issue already
promoted — one naming an intent that names it back — is refused with that
`itd-N`.

Report `redacted` whenever it is non-zero: words were replaced in the grounds or
the minted draft before they were written, so send the user to `intent_path` and
the issue.

A reading item (`rdi-N`) graduates the same way, with one refusal in front: only
an item whose **standing disposition is `accepted`** may be promoted. Acceptance
is one record and the action is a separate admission, so an item that carries no
disposition is refused (promoting it would collapse the two acts, and then
nothing could show the finding was weighed before it was acted on), and so is one
whose standing answer is `rejected`, `declined`, or `held` — the first two would
put a refusal and the admission it refused in the same ledger, and the third
would settle by action exactly what the hold left open. Where the answer needs to
change, supersede it: `capture disposition <rdi-N> --state accepted --grounds
"…" --supersedes <dsp-N>`. Nothing is minted when the promote is refused.

The draft a reading item mints carries `origin: contributed-by-reading
<rdg-N>/<rdi-N>`, naming the run the item sits in and the item itself, beside the
`related_issues: [rdi-N]` back-edge — so the join reads from both ends, and the
record shows what a reading caused as well as whether a reading occasioned an
intent. Its Press Release seed names no item ("Seeded by promotion from a reading
item"): that section is projected to a later reading, and no reading sees
another's output. The item's own text stays in the reading record.

Promoting a reading item matches the draft it mints against the record, as a
capture is matched: the item's pattern and body are compared with the open and
resolved issues and the intents, and each likely double is written onto the
draft as `duplicates:` or `refines:`. The JSON carries it as `match`, and the
plain rendering prints each link written, or why nothing was compared. Relay the
match; a person keeps a link or deletes its line. Link mode mints nothing and
matches nothing.

For a reading item the JSON's `issue_status` carries the **standing
disposition's state** (`accepted`), not a status folder: that family's status
signal is the keyed disposition, and it has no folder to name.

`--intent <itd-N>` is the link mode: it links an *existing* draft instead of
minting, writing both halves — the record into the draft's `related_issues`, the
draft into the record's `related_intents` — the repair path when a stamp failed after the mint (the error
names the orphan draft and this exact remedy, the promotion's own `--grounds`
included when it was given any, so it runs as printed; the remedy is a code span
whose fence the grounds cannot close, so copy everything between the fences), and
the path for "I already filed the intent by hand; link them". When the stamp
failed because a concurrent promotion of the same record got there first, the
error names the intent that won and says to delete the duplicate draft instead:
linking it would be refused as already promoted. Report the `issue_id`, the minted (or
linked) `intent_id`, and both paths from the JSON.

Link mode never touches the draft's `origin`, which was stamped at mint — a
draft filed from quoted text stays `researcher-authored` and says so. A draft whose
`related_issues` already names another record keeps it first: an intent
occasioned by several records is promoted from one and joined to the rest, so
the linked record is appended beside it, stamped forward, and the result reports
`back_edge_kept` (`back_edge: kept <id>` in the plain rendering). Report that
line when it is present.

Promotion carries those of the issue's `reported_in` addresses that lie in the
repository `origin` names into the draft it mints, or adds them, none twice,
to the intent `--intent` names, with the sentence, which stands at the end of
`## Why This Matters`, or else before `## Audit Notes`, or else at the end. An
address of another repository stays on the issue and is not reported. The
promotion is refused, with nothing written, where the addresses cannot be
compared with `origin` (git does not say where it is, or its host looks like
an ssh alias) and where the intent would hold more than ten. Report
`reported_in` when the result carries it. An intent whose own `reported_in`
fails the address rule refuses the promotion: relay the rule it names and have
the line repaired by hand. The same holds where the promotion would have to
write `reported_in` or `related_issues` and the intent has blanks between that
key and its colon, or its value goes on below the key's line, as a list written
one item per line does.

## Migrate the retired back-links

`promoted_to: itd-M` on a ledger record and `promoted_from: <id>` on an intent
are the retired names of the promote join, which an older abcd wrote. No reader
reads them: the ledger reader refuses and skips an issue still carrying the
retired key, and the record gate names the remedy. Rewrite them once:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" capture migrate --json          # report only: what would change
"${CLAUDE_PLUGIN_ROOT}/abcd" capture migrate --apply --json  # rewrite the records
```

Each retired key becomes the successor list (`related_intents` on a ledger
record, `related_issues` on an intent, the promoted-from record first), and a
join an older abcd wrote from one end only is completed from the other, because
"promoted" is now the pair. A loose relation is kept and a record joined to
nothing is left byte-identical. The run is idempotent. Report the `changes`
count and each `notes` entry — a note names a join whose other end the tree does
not hold. Then run `/abcd:intent audit --issue-drift` to confirm the join reads
the same from both ends.

**The report comes first, every time.** The report is the dry run `--apply`
stands on: it writes nothing but one receipt in the checkout's local tier
(`.abcd/.work.local/dry-runs/`), keyed on the call and on what it read, the
checkout's HEAD and the bytes of every record it would rewrite, and its JSON
carries `real_run` (the `command` it admits, `abcd capture migrate --apply`,
and the instant `before` which it must run). Show the user the changes before
running `--apply`. `--apply` reads the records again and refuses with
`dry-run/required` (exit 2, nothing written) when no report of that call is on
record, when it is older than 30 minutes, or when HEAD or any of those records
changed since it ran, naming which; it consumes the receipt, so the next
`--apply` needs a report of its own. `--json` is not part of the call. Admitted,
it rewrites the report whole or not at all: when any rewrite under the locks
differs from the report (shown otherwise, not shown, or no longer needed), it
writes nothing and refuses with `dry-run/required`, naming every record and
why, since a promote join is rewritten as a pair and one end alone would lose
it.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain capture` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd capture [text] [flags]`
  - An example call is `abcd capture "the board drops its last row on an empty ledger" --remedy "render the row before the count"`.
  - What usually follows:
    - `abcd reserve <iss-N> --footprint <path>`, before starting work on the issue.
    - `abcd capture resolve <iss-N> "<what fixed it>" --impact <impact> --dry-run`, once the fix lands, to see what the resolve moves; then the same call without --dry-run.
- `abcd capture admit <rdi-N> --grounds "<why>" [flags]`
  - An example call is `abcd capture admit rdi-2609010000000001 --grounds "the widened configuration is one the next release has to serve"`.
  - What usually follows:
    - `abcd capture disposition <rdi-N> --state <state> --grounds "<why>"`, to answer the run's other reading items.
- `abcd capture defer <iss-N> --after <vX.Y.Z> --reason <text> [flags]`
  - An example call is `abcd capture defer iss-2609010000000001 --after v0.1.0 --reason "the fix needs the parser rewrite that lands next cycle"`.
  - What usually follows:
    - `abcd capture list --open`, to see the open issues the deferral leaves.
- `abcd capture disposition <rdi-N> --state <accepted|rejected|declined|held> (--grounds <text>, or --exit-condition <text> when held) [--supersedes <dsp-N>] [--recurs <rdi-N,...>] [flags]`
  - An example call is `abcd capture disposition rdi-2609010000000001 --state accepted --grounds "pursued: the tension is real and the next reading will show it again"`.
  - What usually follows:
    - `abcd capture promote <rdi-N>`, when the item was accepted and should become an intent draft.
- `abcd capture link <iss-N> [--blocked-by <iss-M,...>] [--unblock <iss-M,...>] [flags]`
  - An example call is `abcd capture link iss-2609010000000001 --blocked-by iss-2609010000000002`.
  - What usually follows:
    - `abcd capture list --open`, to see the issue among the others, blocked or not.
- `abcd capture list (--open | --resolved | --wontfix | --all | --skipped) [--critical] [--major] [--minor] [--nitpick] [flags]`
  - An example call is `abcd capture list --open`.
  - What usually follows:
    - `abcd <iss-N>`, to see one issue whole and its next move.
    - `abcd reserve <iss-N> --footprint <path>`, before starting work on one.
- `abcd capture mentions [--ref <branch>] [--code | --record] [flags]`
  - An example call is `abcd capture mentions`.
  - What usually follows:
    - `abcd capture resolve <iss-N> "<what fixed it>" --impact <impact> --dry-run`, for an issue a landed change already fixed; then the same call without --dry-run.
- `abcd capture migrate [--apply] [flags]`
  - An example call is `abcd capture migrate`.
  - What usually follows:
    - `abcd capture migrate --apply`, after its report, the bare run, to rewrite what it listed.
- `abcd capture owed [<handle>...] [--captured <iss-N> | --settled <record> | --refuted <test> | --own <run> | --not-a-finding <reason> | --private] | owed --untested|--doubt|--handed-up|--private - | owed --settled [flags]`
  - An example call is `abcd capture owed`.
  - What usually follows:
    - `abcd capture "<text>" --remedy "<fix>"`, for an owed finding not yet on the ledger and not a private one, which stays off the public ledger.
    - `abcd capture owed <handle> --captured <iss-N>`, once its issue is filed, to settle the entry (a private one only the person settles).
- `abcd capture promote <iss-N> [--grounds "<token>: <text>"] | promote <rdi-N> [flags]`
  - An example call is `abcd capture promote iss-2609010000000001`.
  - What usually follows:
    - `abcd intent plan <itd-N>`, to plan the draft the promotion filed.
- `abcd capture reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds "<why>" [--open] | --complete <rfm-N> [flags]`
  - An example call is `abcd capture reframe --occasioned-by rdi-2609010000000001 --grounds "the reading showed the construal assumed a single operator" --open`.
  - What usually follows:
    - `abcd capture reframe --complete <rfm-N>`, once the reframe has been worked through.
- `abcd capture remedy <iss-N> <text> [flags]`
  - An example call is `abcd capture remedy iss-2609010000000001 "make the map before the first write"`.
  - What usually follows:
    - `abcd reserve <iss-N> --footprint <path>`, before starting the fix.
- `abcd capture reported <iss-N> <address> [flags]`
  - An example call is `abcd capture reported iss-2609010000000001 https://github.com/owner/repo/issues/12`.
  - What usually follows:
    - `abcd reserve <iss-N> --footprint <path>`, before starting the fix.
- `abcd capture resolve <iss-N> <note> --impact <additive|breaking|fix|internal> [--grounds "<token>: <text>"] [--intent itd-N] [--spec spc-N] [--commit sha] [--shipped-in vX.Y.Z] [--dry-run] [flags]`
  - An example call is `abcd capture resolve iss-2609010000000001 "fixed by the parser change" --impact fix --dry-run`.
  - What usually follows:
    - `abcd reserve <iss-N> --release`, to release the issue's reservation.
    - `abcd land`, to push the branch carrying the fix and queue its pull request.
- `abcd capture surprise --occasioned-by <rdi-N|adm-N|dsp-N> "<what was unexpected>" [flags]`
  - An example call is `abcd capture surprise --occasioned-by rdi-2609010000000001 "the proposal nobody expected ranked first"`.
  - What usually follows:
    - `abcd capture list --open`, to see the ledger the surprise sits beside.
- `abcd capture wontfix <iss-N> <reason> [--grounds "declined: <text>"] [--duplicates <iss-N|itd-N,...>] [--dry-run] [flags]`
  - An example call is `abcd capture wontfix iss-2609010000000001 "the behaviour is the documented one" --dry-run`.
  - What usually follows:
    - `abcd reserve <iss-N> --release`, to release the issue's reservation, if one was held.
<!-- /generated -->

**User input:** $ARGUMENTS
