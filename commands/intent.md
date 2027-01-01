---
name: intent
description: "File a draft intent from quoted text, or render the intent store's status bare: Writes the draft into drafts/; refuses a lone word."
argument-hint: "[text] [--title \"<title>\"] [--impact <additive|breaking|fix>] [--production-mode <mode>] | ready <itd-N> [--grounds \"<pursued|deferred|declined>: <conjecture>\"] | plan <itd-N> [<itd-N>…] [--bundle <name>] [--impact <additive|breaking|fix>] [--target <vX.Y.Z|next>] [--production-mode <mode>] | reclassify <itd-N> --kind <standalone|bundle-member --bundle <name>|superseded --by <itd-M|adr-N> --reason \"<why>\"> | hold <itd-N> --reason \"<text>\" | unhold <itd-N> | target <itd-N> <vX.Y.Z|next> | link <itd-N> <spc-N> | edge <itd-N> [--blocked-by <itd-M,...>] [--unblock <itd-M,...>] [--builds-on <itd-M,...>] [--drop-builds-on <itd-M,...>] | prepass <itd-N> [--findings-json <file> [--dry-run]] | interview <itd-N> [--answers <file>] [--answered-in <place>] | audit [<itd-N>] | audit ingest --verdict-json <file> [--dry-run] | audit --owed [--max <n>] | audit --issue-drift [--strict] | consistency [<itd-N>] | consistency ingest --findings-json <file> [--findings-json <file>…] [--dry-run] | condition <itd-N> [<cond-id> --disposition <survived|narrowed|falsified|untested> --occasioned-by <rdi-N|itd-N> --grounds \"<why>\" [--narrowing \"<what now holds>\"]]"
block: people
---

# `/abcd:intent` — intent lifecycle

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain intent`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

`abcd --help` lists `intent` in the person's records group. `intent audit
ingest`, which applies a host-produced audit verdict, `intent consistency
ingest`, which files host-produced consistency findings, and `intent prepass`,
which the planning interview runs either side of the host's own judgement, are
in the agents-and-hosts block of `abcd --help --agent`, and their lines there
name this page. So does `spec`, the store of the specs an intent is planned
into, whose lifecycle this page carries for a person.

The write side of the intent record store under `.abcd/development/intents/`.
Every intent gets a stable `itd-N` id and directory-as-truth lifecycle state
(`drafts/`, `planned/`, `shipped/`, `disciplines/`, `superseded/`). Bare
invocation **performs zero writes**.

## Status (bare)

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent --json
```

Summarise the JSON for the user: counts per bucket, open/closed spec counts,
the intent↔spec links, and `reviews_owed` — the shipped intents whose fidelity
review is owed, the same total bare `intent audit` lists (below). The `intents`
array lists every intent with its `id`, `title`, `bucket`, `ac_state` (`real`
when its Acceptance Criteria hold at least one bullet, `seeded` when they are
still the placeholder, so it cannot be planned yet) and `filed` (the date a
timestamp id encodes; null for an ordinal id): a planning sweep reads it rather
than opening the files. Nothing is created or moved by this invocation.

In a terminal, `abcd intent` without `--json` draws a summary from the board's
own readiness read: the intents ready to build and those parked, each with its
share of the intents not yet shipped, parked broken into drafts not yet planned
and planned intents not yet ready, any a lane is building, and the shipped ones
with the reviews owed beneath, each row with the command that moves it in grey,
and the build of the next intent up as the command to run:

      abcd intent

      ✓ Ready to build   40 (13%)
      ✗ Parked          268 (87%)
         ├─ Drafts, not yet planned    264
         │  abcd intent plan <id>
         └─ Planned, not yet ready       4
            abcd intent ready <id>
      ✓ Shipped         167
         └─ Review owed    11
            abcd intent audit <id>

      Run abcd build itd-2610240823055889

Outside a checkout abcd manages the readiness is not read: a warning says so,
and every planned intent is counted as parked. The links, the disciplines, the
superseded and every intent are `--json`'s; the routing lines below are in
`abcd explain intent`.

**Every `intent` verb addresses the checkout's store, from anywhere in the
tree.** The verb resolves the repository root before it reads or writes, so the
counts are the checkout's and a reported `path` is relative to that root, not to
the directory you happen to be standing in. Outside a repository there is no
intent store to address, and the verb refuses (exit 2) rather than reading an
empty one or laying a new one where it stands — a draft filed outside every
checkout is committed by nothing, read by nothing, and its spec can never be
closed against it. Resolving is a question, not a write, so bare invocation still
performs zero writes. If an intent store also exists below the repository root,
the verb names it on stderr and leaves it alone; relay that line, because records
sitting there reach no gate and no release cut.

**Which ledger?** A half-formed observation, question, or nitpick goes to
`/abcd:capture "…" --remedy "…"` (every new issue names the fix it proposes); a user-facing change you want to ship goes to
`/abcd:intent "…"`. For a big, unproven idea there is an optional third route:
`/abcd:ideate` runs the admission gauntlet and records the verdict either way.
It is a pointer, never a precondition — filing a draft without it is a normal
thing to do.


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
A linked worktree meets a refusal over git's answer about the files the verb
writes: it says they are ignored, or it gives none (below). The one other case
is a fault in abcd, a verb missing from its table of what each writes, which
exits 1. A person typing at a terminal, with no agent host's session marker
set, is refused only in a checkout two or more live sessions share, so a person
working alone is not held up; no flag or setting clears the refusal for a
cooperating agent. An agent that clears its own session markers (`env -u`) is
not told from a person: that limit is known (iss-2612111810450785). The
session-start hook records which checkout each session starts in, and a session
stops counting when its host process ends. Reads are never refused.

**Where git ignores the records.** A repository set up with public visibility,
while git tracks no record under `.abcd/` (a tracked settings file is not one), ignores `/.abcd/`, so a record written in a linked worktree there reaches no
commit. A call that would write one exits 3 and puts no file down. Its message
says which ignore file holds the rule and on which line, quoting the pattern
when that is short and plain, and then points to the main checkout of the
repository, with what to type in it (an ingest is instead told to begin that
work afresh there). A bare repository has no such checkout, and the message
states as much. Only a folder or file this verb writes counts. A practice run of
ingesting an audit verdict or consistency findings is refused the same way, and
so is a linked worktree where git cannot answer. An agent's session in the main
checkout, and anyone in one two or more live sessions share, is given the same
way out in place of a worktree. Pass the refusal on and suggest no other route:
running that command falls to the person, who does it in the main checkout from
a terminal of theirs (iss-2612232149566399).

## Decompose before filing (itd-84, hand-run)

One proposal is rarely one record. Before running the create command below,
run the itd-84 decomposition as an advisory analysis the human confirms, under a `Product` chip —
capture routes the pieces, it never files a monolith:

1. **Route.** Split the proposal into parts and route each to its record
   home — user-facing capability → an intent; trust-boundary rule → an ADR
   (plus a brief invariant); standing stance → a principle; plumbing → the
   brief. Render the result as a table: part | type | home.
2. **Link.** Surface the existing records the proposal touches, with typed
   links — `supersedes` / `reverses` / `duplicates` / `refines` — never
   "related". A reversal ("this reverses invariant X") is *flagged for the
   human to confirm*, never auto-classified.
3. **Verdict.** Propose one of three outcomes — FILE-AS-IS / SPLIT / HOLD.
   The human adopts the routing, asked under a `Product` chip; only the part they confirm as an intent
   proceeds to the create command, and the other parts go to their homes in
   the same session (or are captured so they are not lost).
4. **Grade.** Append the confirmed table — and whether the initial routing
   survived the human's confirmation — to the dated decomposition-calibration
   note under the development record's `research/notes/`, a folder no install
   scaffolds, so create it where the record has none. abcd's own corpus (about
   50 graded captures) is what gates the automated rung.

**Partly automated.** The lexical candidate pass of step 2 runs at filing:
the create command below matches the draft against the record and writes a
`duplicates:` or `refines:` link for each likely double (itd-2609212137116617).
The routing, the atomicity smell, the reversal flag and the verdict are future
rungs of the itd-84 discipline; until they ship, this documented protocol is
the gate for them.

## Create a draft

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent "<text>" [--title "<title>"] [--impact <additive|breaking|fix>] [--production-mode <hand-written|dictated-and-formatted|scribe-transcribed>] --json
```

Files `drafts/itd-N-<slug>.md`. **The text is the press release**: the whole
of it seeds the `## Press Release` section as prose, so write it as the user
moment — the paragraph a shipped intent opens with. The H1 title is the text's
first sentence: the split is at the first `.`, `!` or `?` followed by
whitespace or the end of the text, the terminator is dropped from the title,
and a sentence longer than 60 characters is cut on a word boundary.
`--title "<title>"` replaces it with a heading of your own — one line,
non-empty, redacted like the text. The slug is derived from the text either
way. `## Why This Matters` is seeded with a prompt, not with the text again.
Report the new `id` and `path`, and tell the user the seeded Why This Matters
and Acceptance Criteria sections are placeholders that must be replaced — the
criteria with real Given-When-Then bullets, via the planning interview below —
before the draft can be planned.

Before the draft is written, its title and press release are matched against
every open and resolved issue and every intent, by the same lexical heuristic
`/abcd:capture` uses: a record at or above `match.threshold` (`0.6` by default)
is written onto the draft as `duplicates: [<id>]` (the same proposal filed
again) or `refines: [<id>]` (the other record is broader), at most three links.
The create is never refused by the match. The JSON's `match` object carries the
matches, the `near_misses` below the threshold with their scores, and `skipped`
when nothing was compared. Relay each match and ask the product thinker to
confirm it, with the mode set to them first (`abcd mode product-thinker`); a
wrong link is removed by deleting
its line, which leaves an ordinary draft.

A single whitespace-free word is refused (exit 2, nothing written): a lone
token reads as a mistyped sub-verb, never as a draft title. A near-miss of a
real sub-verb is refused the same way, with the correction named. So is a word
followed by a record id — `abcd intent shipit itd-5` is a sub-verb call by <!-- facts-lint: historical -->
shape whatever the word is, so it is refused whether or not any sub-verb is
close enough to suggest, and a refusal with nothing to suggest lists the
sub-verbs the verb has. What still files is prose: several words, or one quoted
argument carrying a space.

Report `redacted` whenever it is non-zero: words were replaced before the draft
was written, so send the user to its `path`.

`--impact` is optional: a draft is "not judged yet", so an unset impact writes
no field. When you do set it, the value is validated (one of `additive`,
`breaking`, `fix` — never `internal`, since an intent is user-facing by
definition) and stamped onto the draft, where it travels unchanged through
planning to `shipped/`, which the `intent_impact_valid` gate requires. A draft
filed without one is judged later, at the planning interview — and `abcd intent
plan <itd-N> --impact <value>` is the verb that stamps it then, at the same
bar (see step 10 of the interview). Never hand-edit the field in: the verbs
carry the validators.

## Disclosure: where a record came from and how its text was produced

Intent, spec and issue records carry two frontmatter keys, written by the
commands that mint them, and no flag carries either as free text. Records of
other families carry neither.

`origin` is **derived from which command ran** and has no flag at all. A draft
filed from quoted text is `researcher-authored`; a draft `abcd capture promote
<iss-N>` mints is `extracted-from-record`; a draft `abcd capture promote <rdi-N>`
mints from an accepted reading item is `contributed-by-reading <rdg-N>/<rdi-N>`,
naming the item's run and id, because a reading item is something an instrument
returned rather than something a person noticed. It is stamped at mint and never
rewritten — linking an existing draft with `capture promote --intent` writes the
`related_issues` back-edge and leaves the `origin` where it was.

`production_mode` is the closed choice `--production-mode` carries:
`hand-written`, `dictated-and-formatted`, or `scribe-transcribed`. Any other
value is refused and nothing is written. An absent flag takes the repo's
declared default from `.abcd/config/provenance.json` (or, in a repository not
yet migrated, the `production_mode` of its `.abcd/config/identity.json`),
falling back to `hand-written`. `abcd intent plan` takes the same flag, which stamps the **spec**
it mints; the intent's own stamp was written when its draft was created and is
never rewritten.

Neither key touches authorship: they are disclosure at field granularity, on the
same footing as the `Assisted-by:` trailer at commit granularity. Population is
forward-only, so a record written before the keys existed carries neither, and
nothing backfills it. The `record_provenance` record-lint rule reports a
record carrying the pair in a shape no write path produces — but a hand edit
that types a legal value in a legal combination is byte-identical to a command's
write, so it catches implausible hand edits, not all of them.

## THE RULE: no implementation without a planned, specced intent

Before implementing ANY `itd-N` — or whenever the user asks you to "build",
"implement", or "work" an intent — run the gate first:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent ready <itd-N> --json
```

- **Exit 0 (ready):** proceed. The linked spec's body is the design record to
  build against.
- **Exit 1 (not ready): DO NOT IMPLEMENT.** Do not improvise acceptance
  criteria, do not write code toward the intent, and do not run
  `abcd intent plan` on your own authority. Tell the user plainly:
  "`<itd-N>` is not specced, so it cannot be implemented yet", present each
  failing check's `detail` and `remedy` from the JSON, and **offer the
  planning interview** below.
- **Exit 2 (fault):** the id is malformed, the intent is unknown, a record is
  unreadable, or the working directory has no repository above it (or one git
  will not answer for), so there is no intent store to address — report the
  diagnostic; there is nothing to gate.

## Grounds: why this is being pursued

The gate also records the CONJECTURE behind the decision, at the granularity of
the thing being pursued rather than of the architecture:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent ready <itd-N> --grounds "pursued: <conjecture>" --json
```

The vocabulary is closed — `pursued`, `deferred`, `declined` — and the text is
free prose. Grounds are recorded on a draft or a planned intent alike, and
refused on a shipped or superseded one. The flag writes one entry to the
record's `## Grounds` section and then reports the gate exactly as it would
without it: the report is unchanged by
the flag, the exit code is the gate's own, and a failed write exits 2 rather than
borrowing the gate's exit 1.

**With the flag, `--json` emits an envelope, not the bare readiness result:**

```json
{ "grounds": { "intent_id": "…", "path": "…", "token": "pursued",
               "text": "…", "entries": 1, "redacted": 2 },
  "ready":   { "…the usual ReadyResult…" } }
```

Read the verdict from `ready`, and report `grounds.path` and `grounds.entries`
so the user knows a record was written. **Report `grounds.redacted` whenever it
is present** — the text is scanned before it is committed, and the user needs to
know their wording was changed. The key is omitted when the count is zero, as
every write verb's `redacted` count is, so an absent key means nothing was
rewritten. There is no `degraded` member here: a scanner
that cannot be built, or whose pattern set a per-repo override weakened, refuses
the write at exit 2 rather than writing under a weakened detector. Without the
flag the payload is the readiness result unchanged.

The write is also announced before the gate runs — on stdout in the text render,
on stderr under `--json` — as `recorded grounds on <path> (<n> entries)`. Relay
it. Recording is append-only, so a caller who retries after missing the receipt
adds a second entry rather than replacing the first.

**The gate reports a planned record that carries no entry, and does not refuse
it.** The `grounds` check is the eighth row of the report and is
advisory: its remedy names this exact command, and the verdict ignores the row
until the rethink of the reading work settles what a human is asked for here
(iss-2609091009111294). Relay the row; do not treat it as a refusal. The ninth
row, `open_questions`, is the build's own open-questions check, and it gates.
The tenth and last, `kept_decisions`, is the build's kept-decisions check, and
it gates too: it names each decision the person's review kept that the intent
or its open spec still cites as in force, with the criteria or sections citing
it, and the plan is reworked until every mention left reads `<dcn-id> (kept)`
(`commands/decide.md` says how). Terminal buckets are exempt on the same rule the claim checks follow:
`shipped/` and `superseded/` records are never backfilled, and a discipline
record carries no conjecture of its own. The write enforces that rule too: this
verb REFUSES a `shipped/` or `superseded/` record, so no grounds this tool
writes can ever land on one.

That is a statement about the TOOL, not about the corpus. Most shipped intents
carry a `## Grounds` section, because grounds recorded on a draft or a planned
record move with it to `shipped/`. Three of them, itd-177, itd-182 and itd-188,
are the migration exception: Each carries a section relocated by hand from the
pre-tooling `## Grounds (pursued)` section on the matching spec. A relocation
is not a backfill: the text was authored at the moment of pursuit and nothing
was reconstructed. The refusal covers both, deliberately, because nothing in the
enforcement can tell relocated text from invented text — which is why the state
those three records are in is not reachable through this verb.

**Ask the product thinker for the expectation and its falsifier** (with the
mode set to them first, `abcd mode product-thinker`). "Planned it because it is next"
restates the decision and records nothing; "planned it because we expect a
stamped identity to survive rewording, which nothing else does" is a conjecture
somebody can later find wrong. abcd refuses only the degenerate texts — empty,
too short, or the vocabulary word repeated back — and text the site cannot
render, such as an unclosed backtick, an image or raw HTML, because the entry is
append-only and the record must still build; it cannot tell a conjecture from a
restatement. That part is yours: put the question to the product thinker and
record what they expect, restated in your own plain words and named as theirs
(the product thinker expects ...), never quoted, and never replaced by a
description of the route taken. A hand-typed bullet is
held to the same floor: `- pursued: yes` is not an entry, and the gate reports
the record as carrying none.

Recording is append-only: a second decision on one record adds an entry beside
the first, because the earlier conjecture is what a later reader checks the
outcome against.

## The claim recording gradient

An intent carries up to three kinds of claim, and the gate holds each to its
own recording requirement:

| Claim | Section | Requirement |
| --- | --- | --- |
| Criterion | `## Acceptance Criteria` | Mandatory — at least one top-level bullet, written as Given-When-Then (a shape the gate does not check) |
| Mechanism | `## Mechanism` | Prompted, nullable — an absent section passes; a heading with nothing under it is named on an advisory row |
| Context | `## Scope Conditions` | Reported — top-level bullets, or the explicit nullity; an absent or malformed section is named on an advisory row and never withholds readiness (iss-2609091009111294) |

The nullity is one exact token, `None stated.`, alone on its line under the
heading — the same grammar for both sections. Three byte states carry three
meanings and are never collapsed: an absent section is a claim not carried, an
empty section is a gate fault, and the token is a claim considered and
declined. Discipline-kind records are exempt: their template carries no claim
sections, and both checks report the exemption.

Each scope condition carries a stamped identity marker
(`<!-- cond: cond-<16 digits> -->`) so a later disposition attaches to the
condition rather than to a sentence that may since have been reworded. The
marker is read anywhere in the bullet, so rewrapping the text cannot orphan it.
Two markers in one bullet, a near-miss of one, a fenced block or an HTML comment
in the section, or a second `## Scope Conditions` heading are each reported by
name. A fenced or commented section and a duplicated heading are refused by the
stamp outright; a bullet carrying two markers, a near-miss, or an identity
another bullet already uses is skipped by the stamp and named by the gate. Either
way the gate never names a remedy that cannot run. **The
markers are stamped by `abcd intent plan`, never hand-typed**, and the gate
refuses a missing or duplicated one by name rather than repairing it — a
reporter that writes is a reporter whose output depends on who ran it. That
remedy runs on a planned record too: `abcd intent plan <itd-N>` on an intent
already in `planned/` does the identity step alone — it mints for every
unmarked bullet, moves no bucket and touches no spec — so a condition written
after planning still reaches the mint. That re-run also takes `--impact`,
under the rules step 10 gives, so a planned record filed without a judgement
gets one before its close through the verb rather than an editor. With nothing
unmarked (and no judgement to add) it refuses and says so, rather than exiting
quietly having done nothing. A planned intent whose `spec_id` is null — planned
before the spec seam existed — is the one exception: the same call mints and
links its spec as it would for a draft, on the same Acceptance Criteria bar,
and still moves no bucket; the readiness gate's remedy for a missing spec names
that call. The
identities are rendered by `abcd intent ready <itd-N> --json` under
`conditions`, which is where a consumer reads them; bare `abcd intent` is a
corpus-wide count-and-link status and carries no per-record body.

Population is forward-only: `shipped/` and `superseded/` records are never
backfilled, because an absent stamp is information — so both checks report as
not applicable there rather than naming work nobody may do. An unanswered
scaffold prompt is reported as unanswered, never as a recorded claim.

## Planning interview (host-run, with the human present)

The interview turns a draft into an intent the product thinker has signed off.
The sign-off is the product thinker's; set the mode before the first question
and reset it whenever the hat changes, as the rule below says. Run it only in a live session with the product thinker; deferral of
any question is a valid answer, but silence is not consent.

<!-- generated: asking-rules -->
<!-- Written by `make asking-sync` from internal/core/question; edit asking.go or limits.go there, never this block. -->
**How every question is asked (the GRILL rule domain).** These are the rules the GRILL domain carries into every repository abcd manages, and the question check refuses a question that breaks the layout they set:

- Ask one thing at a time, through the host's interactive question tool, never as a numbered list in a message. The parts of one thing (the criteria of one feature, the paragraphs of one text) are asked as tabs, up to four on a screen, each short, and the rest on the next screen. A question whose answer depends on an earlier one is asked alone, after that answer. A host with no question tool asks one question per message, in the same order and the same words.
- A question is put to the person only where two or more answers are each defensible on the record; where the record settles the answer, stating it is reporting, not recommending. The options are exactly those defensible answers plus the decide-later answer, never alternatives made up to fill a set. A decision with one defensible answer is not asked: It is recorded as a decision line naming the answer and why no question was put.
- The thing being decided is quoted in full in the question itself, in paragraphs and lists, never referred to: The criterion before "does it stand?", the paragraph before "confirm or change?", the open question before "resolve or defer?". Prose written between tool calls is invisible while the question shows, so a question about text the person cannot see cannot be answered. Material too long for one question never goes into a message before the question or into a preview: One decision's material is quoted shorter and faithfully, keeping every answer's gain and cost, and only material holding several decisions or too many answers is split into parts.
- Every question has one layout, and abcd's question check refuses a question that breaks it, naming the part, the value, and the limit; fix each part and ask again. The header is at most twelve columns and is abcd's number for the question: "Q1", "Q1a", or "Q2/5", a letter after the number for one part of a question split in parts, and a total after the slash only when the interview's length is known; the header is what the check knows abcd's question by, and the older form with a role word first ("Product Q2", "Tech Q3", or "Setup Q1/4", the role one of Product, Tech, or Setup) is still read. The question text gives the material first, then a line starting "Now:" and a line starting "Change later:" (each saying "not applicable" where it does not apply), and ends with the question on its own line. It offers two to four options, the last "Decide later" or "None of these"; each label is at most five words, and each description at most two sentences. There is no bold (no ** or __) and no side preview, and one question, or one tab, fits thirty-two rows at eighty columns, counting the header, the host's frame, the question text, and every option's label and description. The rows limit is the one the check does not refuse on: a question over it is shown, and the agent is told afterwards to keep the next question within it. A repository may set `question.rows` from twenty-four to sixty, `question.label_words` from four to eight, and `question.description_sentences` from two to four in its `.abcd/config.json`. A person's own `~/.abcd.noindex/config.json` may set each lower, never higher.
- In abcd's own interviews, write each question through the abcd:question-drafter agent, abcd's question writer: hand it whom the question is for, then the material to quote, in that person's words and never in internals for the product thinker, then the decision and the defensible answers, the `Setup` or `Product` chip where the command page gives one, and, where the question is the technical facilitator's and `facilitator.mode` is auto, the act reserved to the person that it asks about, with why. It writes the question to these rules, runs `abcd guard question` on each draft, fixes every fault the check names, and checks again until the check is clean, then returns the question with the rows the check counted. Ask only the question the writer returns, and never write or edit a question yourself. When it refuses, fix the brief and redraft it without telling the person: The writer's refusals and retries are the agent's own work, and the next thing the person sees is the question itself; a question abandoned after a refusal is followed by `abcd mode managed`, since nothing asked will reset the mode. A host with no agents writes the question itself, to the same rules, and checks each draft with `abcd guard question` before asking it.
- Every question carries one example of the thing being decided, in the question text, and each option's description says what choosing that option means in practice. An abcd question carries no side preview: While a preview shows, the host hides every option's description and cuts the preview to the rows it has, so the meaning goes where it always shows. A question that offers a choice between two forms explains the difference between them, so an answer is never given on wording alone.
- Each option's description names its gain and its cost, never one option's alone, so the trade-offs between the options read in the same neutral form.
- An option is never marked, styled, or ordered as recommended: No "(Recommended)" label, no star, no recommended option first. The host's own instruction for its question tool asks for a recommended first option; abcd's rule reverses it. A recommendation appears only when the person asks for one, given in prose beside the question, never as an option. One exception is made without being asked for: A verdict a verb records with `--by` naming the person (an embargo triage verdict on a report of the project's own while the technical facilitator is not on auto; under auto an agent records that one as the technical facilitator's and asks no one) is put to them to confirm even where the record settles it, never recorded as a decision line, because it is recorded under their name. The question text itself quotes each item's evidence, the verdict the record supports, and one line on why each other verdict does not fit, one item per tab or question, and the verdict is recorded only on their yes. Where two or more verdicts are defensible on the record, the question is asked neutrally among them, as any real choice is. None of this reaches a security report from outside the project, in either mode, and one whose author is not known counts as outside: do not open it or quote any of it, tell the person it waits for them, and record only a verdict they type to you themselves after reading it, under their name.
- Deferral is a real answer and is recorded as one; silence is never consent, and a step whose answer is missing is asked again rather than assumed.
- In abcd's own interviews, address the person in their register: The product thinker gets outcomes and choices in product terms, with no record ids, no code, and no internals; the technical facilitator gets the mechanism, the ids, and the trade-offs. While facilitator.mode is auto, every technical question carries one line `Only you: <class>, <reason>` saying which act keeps it with the person, or it is decided and recorded with `abcd decide` instead.
- In abcd's own interviews, when it is not known which role the person holds, the first question asks that, and the mode records the answer so the next question does not ask again.
- What each person can be assumed to know, the knowledge floor an explanation is measured against, is stated in full at .abcd/development/brief/glossary/interview/knowledge-floor.md under abcd's plugin root (in abcd's own repository, at that path from its root). abcd's question check refuses a question to the product thinker that uses a word listed there as below their floor, unless the word is introduced in one sentence before its first use.
- In abcd's own interviews, before a stop that is not a question (a hand-off, or a step the person runs), record whose answer is owed with `abcd mode facilitator` or `abcd mode product-thinker`, and set it back with `abcd mode managed` once the answer is in. Where the host has no status surface, the set form prints one line naming the addressee; relay it verbatim, because that line is the whole of the fallback.
- In abcd's own interviews, classify each question's addressee first (the product thinker or the technical facilitator), and set the mode to that person with `abcd mode product-thinker` or `abcd mode facilitator` before the question is written, so its check reads the person it is for: the number in the header names no person, and the answer sets the mode back to managed. The status line names the person the question on screen is for, so the tabs of one question are for one person, and a mixed interview re-sets the mode per question, never once at the start.

The figures stated here are abcd's defaults, in force where neither `.abcd/config.json` nor the person's own `~/.abcd.noindex/config.json` sets `question.rows`, `question.label_words`, or `question.description_sentences` within the bounds named above; `abcd guard question` reports the values in force in its `limits` field, and whoever writes a question takes them from there, never from either file.

The knowledge floor every explanation is measured against: [knowledge-floor.md](../.abcd/development/brief/glossary/interview/knowledge-floor.md).
<!-- /generated -->

**Prerequisite — two adversarial reviews.** Before the interview, the draft
has been through two independent adversarial reviewers with different lenses
(design/feasibility and record-discipline are the proven pair), and their
surviving findings are applied or explicitly rejected — per
`adversarial-review-scales-with-blast-radius` in the development record's
principles. An unreviewed draft does not reach the interview; the readiness
gate that will refuse the move mechanically is a recorded seed until built.

**Opening: the pre-pass (itd-42).** Before the first question, the interview
is prepared from the record rather than from memory. The binary assembles and
checks; the judgement is yours, as the host.

- Run `"${CLAUDE_PLUGIN_ROOT}/abcd" intent prepass <itd-N> --json`. It prints
  the pass's input and writes nothing: the draft, the brief's numbered
  invariants, each principle's rule, a one-line index of every other intent
  with its shelf, the four answers an overlap is asked with, the `rules` the
  findings are held to, and an `input_digest`. It refuses, on exit 2, a record
  that is not a draft.
- Judge the input under its `rules`. A conflict names one invariant by its
  number or one principle by its path, and quotes the anchor's line and the
  draft's line verbatim. An overlap names a sibling from the index; a
  recommendation, when there is one, names one answer and its reason. A
  concern with nothing to anchor it is an `unanchored` question. Never assert
  a conflict you cannot quote.
- Write the findings (`_type` `abcd/intent-prepass-findings/v1`, the `intent`,
  and the `input_digest` copied from the input) to the local tier, at
  `.abcd/.work.local/scratch/prepass/<itd-N>.findings.json`, then run
  `"${CLAUDE_PLUGIN_ROOT}/abcd" intent prepass <itd-N> --findings-json
  .abcd/.work.local/scratch/prepass/<itd-N>.findings.json --json`. It validates
  them against the input as it stands, and refuses them on exit 2 with nothing
  written when their shape is wrong or an input moved since the pass (run the
  first step again). It writes
  `.abcd/.work.local/scratch/planning-briefs/<itd-N>.md`, the only file the
  pre-pass writes: a conflict or an overlap it cannot anchor becomes a question
  marked unanchored, with the reason, and a brief written by hand at that path
  is never replaced.
- Open the interview from `planning-briefs/<itd-N>.md`: its summary back and
  its decomposition feed steps 1 and 2 below, and its `### Qn` questions are
  asked first, in order, one at a time under the rule above, each quoting the
  lines the brief quotes. An overlap is asked with its four answers (keep both,
  bundle, supersede, refine) and the null answer; the brief's lean, when it
  has one, is said in prose apart from the question, never as a marked option.
  Record each answer where its `Lands as:` line says before the next question:
  a decision line in the draft's `## Decisions`, a change to the draft's text,
  or a typed link through `abcd intent reclassify`. A bundle answer is carried
  to step 10's bundle form, which is the sign-off act. A question the product
  thinker defers is recorded as deferred in the draft; skipping it is not a
  deferral.

1. Read the draft record; summarise it back: the press release, why it
   matters, the current Acceptance Criteria (say explicitly when they are
   facilitator- or agent-seeded and unconfirmed), and any open questions.
2. **Decomposition (itd-84):** run the hand-run table above over the draft —
   parts → homes, typed links, advisory reversal flags. A part that is not
   this intent moves to its home (or is captured) before planning proceeds;
   grade the run into the calibration note either way.
3. **Press release:** confirm or refine the user moment with the product
   thinker, under a `Product` chip, quoting the press release in the confirming question itself.
4. **Open questions:** resolve each with the product thinker, or record an explicit
   deferral in the draft. An open question that gates scope blocks planning.
5. **Mechanism claim (prompted, nullable):** ask the product thinker why the
   authors expect this to work, and record the answer in `## Mechanism` as a falsifiable "we
   expect X because Y" — not the outcome restated. Declining is a real
   answer: record it as the exact token `None stated.` alone on its line.
   Silence is not a decline, and the draft's scaffold line is not a claim.
6. **Scope conditions (required):** elicit the population, platform, scale, or
   assumptions the claim holds under, one per top-level bullet under
   `## Scope Conditions`, so a later reuse outside them is a visible
   re-decision. If the human states none, record the same exact token. Leave
   the identity markers to `plan` — never type one; a condition added after
   planning is stamped by re-running `abcd intent plan <itd-N>`.
7. **Grounds (advisory at the gate):** ask why this is being pursued NOW —
   the expectation, and what would show it wrong. Record the human's answer
   with `abcd intent ready <itd-N> --grounds "pursued: <their answer>"`,
   written in your own plain words and named as theirs, never quoted. A
   conjecture that is being left for later is `deferred:`; one being turned
   down is `declined:`. Never write the restated decision; if the honest
   answer is "it is next in the queue", say so to the human and ask what they
   expect the work to prove.
8. **Acceptance criteria:** walk EVERY Given-When-Then bullet, one question
   per criterion with the criterion quoted in the question; the human
   accepts, edits, or strikes each, and adds what is missing. Each question
   also carries one concrete example of what the criterion means in practice,
   and a question that offers a choice between two forms explains the
   difference between them, so an answer is never given on wording alone.
   Seeded criteria are proposals, never approvals.
9. Edit the draft file to the confirmed content.
10. Only after the human explicitly confirms the criteria are theirs, run:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" intent plan <itd-N> [--impact <additive|breaking|fix>] [--target <vX.Y.Z|next>] [--production-mode <mode>] --json
   ```

   This invocation IS the product thinker's sign-off act — never run it unattended
   or infer consent. The one unattended door is `abcd build <itd-N> --auto-plan`
   (`/abcd:build`), which plans only a draft whose decisions are all recorded,
   after two plan reviews, on the substitute adr-2610310235000654 records; it is
   run only when the person asked for it. It mints the spec stub, links both sides, stamps an
   identity onto every unmarked scope condition, and moves the intent
   `drafts/ → planned/`. Every relative markdown link that named the draft's
   path, from any file in the tree, is repointed at `planned/` in the same
   operation; the JSON lists each rewrite under `relinked` (`file`, `line`,
   `from`, `to`) — report them.

   **`--impact` is the judgement the interview settled**, stamped here because
   this is the moment it is made: a draft filed without one gets it now, in the
   same shape the create path writes (`impact: <value>`), validated at the same
   bar — one of `additive`, `breaking`, `fix`, never `internal`. Ask the product
   thinker for the class if the draft does not carry it, and pass their answer; never
   type it into the frontmatter. The rules are the close's: a value that
   disagrees with one the record already carries is refused before anything
   moves (a plan does not revise a recorded judgement — the human edits the
   record they meant to change), the same value is accepted as a no-op, and
   without the flag the verb leaves the field as it found it, so the judgement
   stays owed to the close that ships. On an intent already in `planned/` the
   flag works the same way alongside the identity stamp.

   **Several drafts as one bundle.** When the interview settles that two or
   more drafts are distinct user moments that only make sense delivered
   together, they are planned as one bundle: ONE shared spec, every member
   moved together. Ask the product thinker for the bundle's name — a short kebab-case
   name, which every member carries as `bundle: <name>` and which becomes the
   shared spec's slug — and pass their answer; never invent one. The CLI
   refuses several intents without `--bundle`, and `--bundle` with one:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" intent plan <itd-A> <itd-B> [<itd-C>…] --bundle <name> [--impact <additive|breaking|fix>] --json
   ```

   It mints one spec whose frontmatter lists every member (`intents: [itd-A,
   itd-B]` beside `intent: itd-A`, and `bundle: <name>`), stamps
   `kind: bundle-member`, `bundle: <name>`, the scope-condition identities and
   `spec_id` on each, and moves them all `drafts/ → planned/`. `--impact`
   applies to every member under the rules above. A member that names another
   in `blocked_by` is refused naming the edge — a bundle cannot contain its own
   blocker, since its members ship at one moment — and so is a member that is
   not a plannable draft, is held, already names another bundle, or is already
   realised by a spec, and a name another record already carries. Every refusal
   leaves every member where it was and mints nothing. The JSON carries the
   `bundle`, the shared `spec`, and each member under `members`.

   **"Plan" means this act and nothing else here.** The build plan the phase
   docs hold, a dated design plan, and a session's planning brief are three
   other senses — see the glossary entry
   [`plan`](../.abcd/development/brief/glossary/core/plan.md).
11. **Spec build:** replace the minted spec body's `_Draft:` placeholder with
    the real design record — scope, approach, and how it satisfies each
    acceptance criterion. Where the work is larger than one implementer can
    hold and land, list its steps under the minted `## Steps` section (see
    [Steps](#steps-the-unit-below-a-spec)); a spec that lists none is one step.
    With two or more steps, declare each step's needs: `- needs:` and the
    earlier steps it waits for by number, or `- needs: none` for a step that
    waits on nothing. A step without the line waits for every step before it,
    so a spec whose steps declare none runs fully serial, and `abcd intent
    ready` warns on it.
    Fill the minted `## Footprint` section: `- packages:` the packages the
    spec expects to touch, comma-separated, and `- tests:` the tests that will
    show it works. `abcd build next` scores a spec's test path and footprint
    from it, and reads a spec without it as carrying no footprint.
    A question the spec leaves open goes under its own `## Open Questions`,
    as an intent's does: `abcd intent ready` reports the intent not ready
    (`spec_body`) while the section, a sub-heading of it included, holds an
    item that is not settled (marked `resolved:` or `**Deferred**`, or under
    a section opening `_All resolved …_`), and while the spec has a sentence
    opening "Not READY" or "NOT READY", READY in capitals (at a line's or a
    table cell's start after any blockquote, heading `#`, list marker, task
    box `[ ]`, emphasis or opening bracket, after a ".", "!", "?", ":" or ";"
    and a space, after a dash with a space on each side, after an opening
    bracket, or with a line break between the two words), a bold "Open:"
    label (`**Open:**`, `**Open**:`, `__Open:__`, or the same with
    "question(s)", "point(s)" or "design question(s)" after the word, in any
    letter case) on any line but the one an open question's item opens on, a
    paragraph or a table row under that section included, a fence or HTML
    comment that never closes, or fences or comments whose extent turns on
    the layout around them; record-lint's `spec_unsettled` rule refuses those
    four in an open spec, and its `intent_layout` rule names the last two in
    a draft or planned intent, at warn. The phrase match is a filter for a mistake, not a
    way to hold a spec: lower-case "not READY", "Not ready", and the phrase
    elsewhere in a sentence are not matched, and the declared holds are the
    spec's `blocked_by` and its open questions. The frontmatter, inline code
    spans that open and close on one line, fenced blocks (one at up to three
    columns under a list item included) and HTML comments are not read; an
    indented code block is read. A comment opener inside a one-line code span
    opens no comment, and a backtick behind an odd run of backslashes opens no
    span. A line that leaves a backtick run with no closer of its length later
    on that line may pair it, on the page, with a backtick on a line below, so
    on the lines below it, to the next blank line (a line of nothing but
    spaces and tabs), inside a fence or comment as well as outside, the reader
    blanks no span, and it reads a span over a line break as prose; the run's
    own line keeps its spans. On those lines a comment opener that is the
    first thing on its line, at up to three columns, opens a comment whatever
    the lines above leave open. Any other opener there, or after the run on
    its own line, has its comment read as text when it closes on its line, and
    when it does not, the line is named and the text from there on is read; on
    the lines below the run, a comment opener quoted in a one-line code span
    with no closer after it on its line has its line named the same way. So a
    phrase quoted rather than said goes in an inline code span that opens and
    closes on one line. The reader pairs a backtick inside an HTML tag, an autolink, an
    inline link's destination or title, or a processing instruction,
    declaration or CDATA section in the middle of a line, as if it stood in
    text; opens a comment at an opener inside a tag's attribute; reads a
    one-line comment whose text holds two hyphens as a comment; blanks a
    one-line span or comment inside an indented code block or an HTML block
    and a span over a table cell's `|`; takes a backslash before a backtick
    inside an indented code block, an HTML block or a tag, where the page
    shows the backslash, as making the backtick literal; and does not end a
    line at a carriage return alone. Only an
    ATX heading (`#`) opens or ends the section; a setext or HTML heading does
    not. The reader reads ATX headings, fences, HTML comments and inline code
    spans that open and close on one line, below a backtick run a line leaves
    open as above; any other raw HTML block is read as ordinary text, line by
    line. A
    closed spec, and an intent in `shipped/`, `superseded/` or `disciplines/`, is
    not judged. An intent the design waits on goes in the spec's own
    `blocked_by`;
    `abcd intent ready` does not report it, and the build refuses the run
    until that intent is settled.
12. Re-run `abcd intent ready <itd-N>` and report READY to the user.

### In a plain Terminal

With no host session, the person runs the planning interview from a Terminal:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent interview <itd-N> [--answers <file>] [--answered-in <place>] --json
```

The `planning-interviewer` runs on the runner the person routed it to in their
own machine's config (`roles.planning-interviewer.runner`, with that runner
enabled under `runner.<name>`), once per question; it edits the record after
each answer with its contract's tools, abcd draws each question and records
each answer in the answers record in the local tier, and the verb ends by
reporting the readiness gate. With `runner.sandbox.off: false` in that same file
the verb exits 2 before anything runs and starts no process, since abcd does not
yet start an agent inside the fence on macOS and has no Linux fence; with `true`
it says once, on stderr, that the agents it starts are not fenced. The role may change the intent's record and
nothing else: any other path that changes while a turn runs stops the
interview, exit 1, naming each, whether git tracks it, ignores it (the local
tier's handover and push receipts included) or keeps it in its own directory (a
hook, an info file but `info/refs`, which no local git command reads, the
git configuration, HEAD and the branch it names, an operation in progress in this checkout (what a rebase, an am, a cherry-pick or revert sequence, a merge, cherry-pick or revert left for its commit, or a bisect keeps, and ORIG_HEAD), a submodule's
hooks, configuration, HEAD and refs, this checkout's own worktree entry: its
HEAD, common directory, working-tree path, own configuration and lock; and,
of another worktree's entry, its common directory, working-tree path and own
configuration), and whatever wrote it, since abcd cannot tell the role's
writes from another program's: a second interview run in the same checkout
stops this one. A change that lets the person's next push of this checkout's
HEAD skip the preflight stops it too, saying so in plain words: a push
receipt for HEAD written in the local tier of any worktree the pre-push gate
reads (a worktree registered during the turn among them), or a
remote-tracking ref outside the gate's receipt-less prefixes made to hold
HEAD. The gate is judged as the pre-push hook judges it: history as stored,
whatever a replacement ref says, and a receipt counted only where the hook
counts one. A worktree whose path holds a newline stops the interview, since
the hook reads git's worktree listing a line at a time and would take that
path for more than one worktree. A symbolic ref made, changed or removed under
the repository's `refs/` stops it too, whatever the gate reads, since git
follows one when the gate asks which remote-tracking refs hold a commit, so one
naming the checkout's own branch or `refs/stash` would hold the next commit or
stash: every one is read from the files, by its name and the ref it names, and
only a remote-tracking ref naming another ref of its own remote that the gate
counts, outside its receipt-less prefixes, as `git remote
set-head`, a clone or a fetch writes `refs/remotes/<remote>/HEAD`, is left out.
A link under `refs/` is never left out, one leading to a directory is refused,
and so is a repository that keeps its refs in a reftable; the packed refs hold
no symbolic ref. A branch that is itself a symbolic ref is read through every
ref it leads to. Work in another worktree of the repository
is that worktree's own and does not stop the interview: a commit, a branch
switch, a rebase or a fetch there, a worktree added or removed beside it with no upstream tracking set,
and a push receipt its preflight mints in its own local tier for its own
commit. A worktree entry that appears carrying its own configuration
(`config.worktree`), a `commondir` leading to another common directory, or no
`commondir` at all stops it; so does a worktree added in a repository with
per-worktree configuration on (`extensions.worktreeConfig`, which `git
sparse-checkout init` turns on), since `git worktree add` copies the
`config.worktree` of the worktree it runs in into the new entry; and so does
any write to the shared git configuration: a worktree
added with upstream tracking (`git worktree add -b <branch> <path>
origin/main`), a `git push -u` and a `git branch --set-upstream-to` each
write the branch's tracking there. Only the run's own turn directory is
the role's to write, and two paths that execute nothing are not watched: a
file named `.DS_Store`, and `.claude/scheduled_tasks.lock` (every other path
under `.claude/` is). A link where git follows one (a hook, the hooks
directory, a worktree's entry, this checkout's push-receipts directory) is
read where it leads, and a hooks directory `core.hooksPath` names outside the
tree and this checkout's push receipts are read where they stand, within
1,024 entries and 64 MiB for all of it in one reading; a reading past that
stops the interview, exit 1, naming the link, the `core.hooksPath` value or
the receipts directory. git's own directory and common directory are the ones
the interview's first reading found: a linked worktree's `.git` file or a
`commondir` file changed during a turn stops the interview, naming the file,
and neither git nor abcd reads where it leads; a working tree git names other
than the first reading's (a `core.worktree` set since) stops the interview
before git reads it. What one reading hashes (the
paths git lists, git's own directory) is held to 2 GiB, and the files git
reads whole on every command (`HEAD`, `commondir`, the configuration in
`config` and `config.worktree`, the packed refs, `info/exclude`, in git's own
directory and in each submodule's) are sized
against the same 2 GiB before git runs; a reading
past it stops the interview, exit 1, naming the file (the largest, when the
paths git lists hold more). A large untracked file of the person's own belongs
in `.gitignore`: an ignored path is read by its size and modification time,
never its content; a large tracked one is restored or committed. The changed-paths
refusal is `refused: "unexpected_changes"` under `--json`, with every path
changed in the turn in `changed_paths`; relay the paths to the person to read
and restore. The plan act (step 10) stays the product thinker's, at the command
line. With no route of the person's to a runner it
refuses, exit 2, writing nothing. Never run it from this page in place of the
interview above: in a host session the interview is yours.

When the draft has a planning brief, abcd reads it before each turn and puts a
copy in the run's turn directory, and the turn's seed names that copy. Only a
brief that is not there counts as none. One abcd cannot read (a permission, a
link, a folder in its place, a file over 4 MiB or one git tracks) refuses,
exit 2, before anything runs, naming it. One gone or unreadable before a later
turn ends the interview, exit 1, with no runner started for that turn, and so
does the role saying in its receipt that it could not read a file it was given:
each names the file and the command to run again, and the answers already given
are kept. A name the role gives that the seed does not is not repeated: the
message says only that it is none of the files abcd gave it. Relay that message; never take the interview as done.

A question the role writes that breaks an asking rule, or a closing summary
abcd's check refuses, is not shown to the person: it goes back to the role in
its next brief, with every finding, to write again. `interview.redrafts` in the
repository's `.abcd/config.json` (`{"interview": {"redrafts": 2}}`) says how
many times in a row: a whole number from 0 to 10, 3 when no file sets it, and 0
shows a refused question at once. At the bound the question is shown as it
stands, repaired where abcd can repair it, and a closing summary still refused,
or a question abcd cannot draw, ends the interview with a message naming what
happened and the command to run again; the answers already given are kept. A
question over the rows limit alone is shown, not redrafted. A value outside
that range refuses the interview before its first question, naming the key, the
value and the file. The key is the repository's alone, as the route is the
person's: set in `~/.abcd.noindex/config.json` it bounds nothing, and an
interview drawing its questions in a Terminal says so in one line naming both
files, and draws its lists numbered.

Off a terminal the questions are answered from an answers file by ordinal
(`{"schema_version": 1, "interview": "planning", "answers": [{"id": "Q1", "value": "..."}]}`);
an entry that names no `answered_in` takes `--answered-in`, `Terminal` by
default. When the person's answers were given here, through the host's question
tool, and are replayed through the verb, pass `--answered-in "Claude Code"`.

## Steps: the unit below a spec

A spec may split its work into **steps**: ordered, independently landable
pieces, each one lane and one pull request (adr-2609212115255771, decision 4).
The author writes them; nothing proposes a split. `abcd intent plan` mints every
spec with an empty `## Steps` section, and a spec that lists no step is built as
one step. The section is a numbered list, each step's title on its numbered
line and its footprint indented beneath it:

```markdown
## Steps

1. The parser
   - packages: internal/core/spec
   - tests: the parser over a stepped and an unstepped spec
   - landed: #123
2. The remainder copy
   - packages: internal/core/intent
   - tests: the remainder carries the unlanded steps
   - needs: 1
```

`- landed:` names what landed the step, a pull request or a commit; a step
without it is not landed. `- needs:` names the earlier steps a step waits for,
by number, or `none`; a step without the line waits for every step before it,
so the build runs a step beside earlier ones only when its line says it may.
Declare each step's needs whenever the spec lists two or more. Any other line
indented under a step is the author's and travels with it. `abcd intent ready`
reports the section's shape on its advisory `steps` row: the steps listed and
how many have landed, or none and so one step. A section that is not a numbered
list is named there with the shape above, and a spec with two or more steps still
to build, none after the first declaring `needs:`, draws a warning there, saying the steps run fully
serial and naming the fix; record-lint's `spec_steps_serial` rule names the same
open specs at warn. Neither ever withholds readiness. The close below reads it too: a
`--remainder` close carries the steps not marked landed into the spec it mints,
and refuses, writing nothing, when the section cannot be read as steps.

In the build loop, "step" names this and nothing else: the loop (`/abcd:build`) lands each
step as one lane and takes the lane through its **stages** — `worktree`,
`brief`, `implement`, `validate`, `land`; `abcd implement step` performs one
stage, and its payloads name the lane's stage under `stage` and the spec's step
under `spec_step`.

## Ship: close the spec in the change that lands the work

The loop has a last step, and nothing runs it for you. `abcd intent plan` moves
a draft to `planned/`; the only verb that moves a planned intent to `shipped/`
is the spec store's close, which ships the linked intent as its close-hook —
but only on the close after which no open spec names it:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" spec close <spc-N> --dry-run --json   # first, every time: what the close would move, rewrite and write, changing nothing
"${CLAUDE_PLUGIN_ROOT}/abcd" spec close <spc-N> --json    # open/ -> closed/, and planned/ -> shipped/ when it was the last open spec
"${CLAUDE_PLUGIN_ROOT}/abcd" spec close <spc-N> --impact fix --json   # …stamping the judgement the record lacks
"${CLAUDE_PLUGIN_ROOT}/abcd" spec close <spc-N> --remainder <slug> --json   # partial delivery: close this spec, mint the rest, leave the intent planned
```

**A close follows its dry run.** Every close moves records and rewrites the
files that link them, so it stands on a dry run of the same call: the same
arguments, `--impact` and `--remainder` included, with `--dry-run` added. The
dry run makes every check the close makes — the issue links, the doc-fidelity
gate, the impact, the hold — so it refuses exactly as the close would, with the
same code and exit, and it changes nothing. It names each write the close would
make: the spec's move to `closed/`, the close-hook's move of the intent to
`shipped/` (or of each bundle member), a remainder spec it would mint, the
intent's Audit Notes gaining the OWED marker, the review request it would write
under `.abcd/.work.local/reviews/`, and every file whose links it would
repoint; `--json` carries them under `would_write` beside `"dry_run": true`,
the routing of the owed review under `would_do`, and the close it admits
under `real_run`. The dry run leaves a
receipt in `.abcd/.work.local/dry-runs/`, keyed on the call, the checkout's
HEAD and the bytes of every file it would touch. The close plans again, then
refuses with `dry-run/required` (exit 2, nothing moved) when no such dry run
ran within the last 30 minutes, or when HEAD or any of those files changed
since, naming which; a close consumes its receipt.

**A close that ships needs its issue links settled first.** A close that would
ship an intent whose `related_issues` names an issue not in `resolved/` refuses
with exit 1, naming each one, and nothing moves: resolve the issue if the intent
delivers it, or move the link to the intent that will. `--remainder` ships
nothing, so it is not asked.

**A close that ships needs a docs review for HEAD first.** In the repository
whose brief describes the binary (one carrying
`.abcd/development/release/surface.json` and
`.abcd/development/brief/04-surfaces/`), every `spec close` runs the
doc-fidelity gate: A close that ships nothing, a `--remainder` close included,
still refuses a surface no brief chapter names, and a close that ships an
intent also refuses with "run the docs review first" until one is saved. In any
other repository the gate judges nothing. The review is saved with:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs fidelity record --verdict-json verdict.json   # the reviewer's verdict, labelled with HEAD
```

`/abcd:docs` (its `fidelity` section) says how to compose the verdict. A commit
after the review that changes the tree makes it stale, so review the commit you
close on; a head with the reviewed tree stands on the review, and the close says so.

**An intent owns one or more specs.** Where the work did not fit one piece of
scheduled work, the spec that delivered part of it is closed on its own terms
and a new spec is minted for the remainder and attached to the same intent —
`--remainder <slug>` does both in one command, and the visible state afterwards
is exactly what happened: spec closed X, spec open Y, intent still `planned/`.
The remainder carries the closing spec's steps not marked landed, renumbered
from one, and the close names each step it carried; a landed step stays with the
spec that landed it.
The intent is never narrowed to match what was built; it stands as written, and
it ships on the close after which no open spec names it. A close that ships
nothing refuses `--impact`, because that judgement is written only at the close
that ships (adr-2609151513118583, invariant 17). Report the specs the close
names as still open — they are the reason the intent did not move.

**A bundle's shared spec ships every member together.** Closing the spec a
bundle plan minted moves every member whose `bundle:` matches the spec's
`planned/ → shipped/` in the one close, each under the impact rule a single
intent's close applies, and emits one fidelity-review request per member —
review runs per member against the same delivery. The members move together or
not at all: a member the impact rule refuses, a held member, or a member still
realised by another open spec stops the close before anything moves (close that
other spec first; it ships nothing while the bundle's spec is open). A member
superseded out of the bundle is passed over and named. `--remainder` is refused
on a bundle's spec, because a remainder belongs to one intent. The JSON lists
each member under `members` (with its move and receipt) and the passed-over
ones under `skipped`.

**The close repoints every link that named a record it moved.** A record's
folder is its status, so the close renames two files — the spec out of
`open/`, and on the close that ships, the intent out of `planned/` — and in the
same operation it rewrites every relative markdown link in the tree that named
either old path: a spec already closed that pointed at `../open/<the spec>`, an
ADR or a plan naming the intent's `planned/` path, a draft naming both, and the
closed spec's own links, which were written from `open/`. A link that never
resolved is left as written. The JSON lists each rewrite under `relinked`
(`file`, `line`, `from`, `to`), and the text render prints them; report them,
because they are files the close changed beyond the two records. The tree the
close leaves passes record-lint's `links_resolve` with no hand repair. If the
repoint fails part-way, the close still stands and a warning on stderr says so.
After an attempt that failed before or during the repoint, re-running the same
`spec close` repoints every link other files still hold to either old path. The re-run reads the moved records' own links from the folders
they are in, because they may have been edited there since the move, so it
never rewrites them; any of those the failed attempt left unrewritten is one
`links_resolve` names, to repair by hand.

Run it in the **same change** that lands the intent's work — the commit or
pull request that makes the acceptance criteria true — the way a captured
issue is resolved in the change that fixes it. The reason is the release cut:
`abcd launch ship` composes the changelog from the records in terminal
folders, and a planned intent is not a refusal, it is simply not seen. An
intent whose code is on `main` but whose spec is still open ships with no
changelog line and exits 0 doing so; two intents delivering a breaking CLI
change were caught that way only by a reviewer. So the change declares the
delivery in a commit trailer, the way it declares an issue it resolves:

```text
Delivers: itd-N
```

The merge gate (RS005, beside RS001 in `scripts/check-issue-resolution.sh`)
refuses a change whose `Delivers:` intent does not enter `shipped/` in that
same change, and names every spec still open that names it, each with its
`abcd spec close`. The trailer takes the intent id, never the spec id, and it
means the change FINISHES the intent: a partial delivery closed with
`--remainder` leaves the intent planned and carries no trailer. A change that
declares no delivery is refused nothing, so a planned intent nobody claims to
have built stays the ordinary state of the backlog. The close that ships needs the
intent's `impact` — `shipped/` is the bucket `intent_impact_valid` requires one in, and
there is no default, because the judgement decides the derived version. A
record that already declares it — at create time, or where the interview
settled it, at `abcd intent plan --impact` — needs nothing; a record that does
not takes `--impact additive|breaking|fix` on the close, which stamps it before the move
(`internal` is a category error on a press-release-first intent, and is
refused). The close refuses rather than shipping a record with neither, and it
refuses a `--impact` that disagrees with one already written down: a close does
not revise a recorded judgement. It also refuses when the linked planned
intent is held (see Hold below), naming the reason and `intent unhold`, with
nothing closed and nothing moved. `spec close` is CLI-only — there is no
`/abcd:spec` page.
Bare `abcd spec` writes nothing; its text is a summary: the open specs counted
over a tree by where each one's intent stands (building, ready to build, planned
and not ready, not planned), each with the command that moves it in grey, the
closed specs counted, and the build of the next intent up as the command to run.
`--json` carries the counts and every spec, unchanged.

      abcd spec

      42 open specs
         ├─ Intent ready to build        39
         │  abcd build <itd-id>
         └─ Intent planned, not ready     3
            abcd intent ready <itd-id>
      180 closed

      Run abcd build itd-2610240823055889

Both spec verbs — the close and the bare `abcd spec` status render — resolve the
repository root first, so they address the checkout's spec store from anywhere in
the tree and refuse with exit **2** outside a repository, where there is no spec
store to address; a spec store found below the repository root is named on
stderr and left alone.
Report the returned pair (the spec's new path, the intent's new path), then
queue the audit below.

## Autonomous runs

In an unattended run, exit 1 from `ready` is a SKIP: journal the rendered
findings and move to the next item. While the person is away (`abcd mode
autonomous`), an `open_questions` row is settled rather than left: Decide a
technical or product question yourself with `abcd decide` and mark it resolved
citing that decision, queue one only the person may answer with `abcd mode
queue`, and take the next ready item meanwhile. The planning interview,
acceptance-criteria authoring, and `abcd intent plan` are human-session-only
acts.

An unattended run MAY prepare an interview without performing it: for a
plannable draft, it runs the pre-pass the interview opens with — `abcd intent
prepass <itd-N> --json`, the host's judgement under the input's rules, then
`abcd intent prepass <itd-N> --findings-json <path>` — which writes the
planning brief to the local work tier
(`.abcd/.work.local/scratch/planning-briefs/<itd-N>.md`). The brief holds the
summary-back, which says which acceptance criteria are seeded and which are
human-confirmed and carries any proposed criteria and open-question
resolutions; the itd-84 decomposition as an ungraded proposal; the numbered
questions, each saying where its answer lands (every conflict with an
invariant or a principle quoted from both sides, every overlap with a sibling
asked with the four answers, every concern with no anchor marked unanchored);
and any blocks-planning flags. No verb runs a SOTA fit-challenge: Where one is
wanted (`prefer-sota` in the development record's principles), an evaluator
outside the loop runs it as a separate pass, kept beside the brief. The
pre-pass reads the draft, the invariants, the principles and the sibling index
— a contradiction with a recorded invariant is exactly what it exists to
catch — and writes only the brief. It never edits the draft, never files the
routing, and never runs `plan`; the interview then starts from the brief
instead of a cold read, and grading into the calibration note still happens
only when the human confirms the routing.

## Hold

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent hold <itd-N> --reason "<one line: why>" --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent unhold <itd-N> --json
```

A hold is a frontmatter **state**, not prose: `hold` writes `held: "<reason>"`
onto a record in `drafts/` or `planned/`, and `unhold` removes the line. While
it stands, every lifecycle move refuses before anything moves, naming the
reason and `intent unhold` as the remedy: `abcd intent plan <itd-N>` — the
draft's plan and the planned record's identity-only re-run alike —
`abcd intent reclassify <itd-N>`, a kind change and a supersession alike, and
`abcd spec close <spc-N>` on a spec realising the held record (no spec is
closed, no intent moves, the key is never stripped). `abcd <itd-N>` reports
the hold as the first next move. The hold is the mechanism under the "never
run `plan` unattended" convention: a lane that follows its own brief rather
than this page meets it.

The reason is required, one line, and redacted through the store's scanner
before it is written; report `redacted` from the JSON when it is non-zero, the
way the other write verbs do. A record already held is refused naming the
standing reason — an updated reason is `unhold` then `hold`, so the lift is a
visible act. Both verbs refuse a shipped, superseded or discipline record: a
hold on a record nothing will plan means nothing. `ready` is unchanged by a
hold — readiness is about the spec and the criteria.

The value is written by the verb, and a hand-typed `held: "<reason>"` is
byte-identical to that write, so nothing can tell the two apart and both stop
`plan` and `spec close`. What record-lint's `record_provenance` rule reports
is a `held` value in a shape the verb never writes — blank, null, a list, a
map, a block scalar, or a legal value on a record in a bucket the verbs refuse
— and `plan` refuses those too (fail closed) while `hold` and `unhold` send
you to the line to repair it by hand. A key spelled by hand in a way the reader
accepts but the verb never writes (`held : "…"`, a space before the colon) is
honoured as a hold and refused by `unhold` as a hand repair, never reported as
a lift that did not happen.

## Target

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent target <itd-N> <vX.Y.Z|next> --json
```

A planned intent may name the release it must land by: `target` writes
`target_release: <value>` onto a record in `planned/`, where the value is a
release tag `vX.Y.Z` or `next` (the next release, whatever version it
derives). The target is the product thinker's to name: ask them, with
the mode set to them first (`abcd mode product-thinker`), and never infer one. A second
target replaces the first and the JSON names it under `previous`; the same
target again writes nothing and reports `written: false`. A draft takes its
target as it is planned, with `intent plan <itd-N> --target <value>` (one
intent only: a bundle is planned without one and each member targeted after);
`plan --target` on a record already planned is refused and names this verb.

Refused with nothing written: a draft, a shipped, superseded or discipline
record, and a value that is neither shape. A target is a report, never a gate:
`launch --dry-run`, which previews the cut, and the release cut (`launch ship`)
list every targeted intent still planned, and neither refuses on one. The cut moves
every target it passes — `next`, or a tag at or below the release it cuts — to
`next`, whatever the following release is numbered, in the same write as the
changelog, and the dated section names the move. Closing the
spec that ships the intent drops the line, as superseding it does, and
record-lint's `record_schema` rule refuses a `target_release` left on a shipped
or superseded intent.

## Reclassify

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent reclassify <itd-N> --kind standalone [--reason "<why>"] --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent reclassify <itd-N> --kind bundle-member --bundle <name> [--reason "<why>"] --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent reclassify <itd-N> --kind superseded --by <itd-M|adr-N> --reason "<why>" --json
```

The one verb that changes a record's kind after planning set it, so a late
change is one command rather than a hand edit that leaves a one-way link. Every
change is appended to the record's `reclassification_history` as
`{ date, from, to, reason }`; the reason is one line, redacted before it is
written.

- **A kind change**, `standalone` ↔ `bundle-member`, on a draft or a planned
  record: the shelf stays, and the kind (and `bundle:`, set or cleared) is
  rewritten. Joining a bundle names one another record already carries; a
  new bundle is planned with the bundle form of `plan`, never started here. A
  planned member whose spec is its bundle's shared spec does not leave the
  bundle this way — that would dissolve it, which this verb does not do.
- **A supersession**, `--kind superseded --by <itd-M|adr-N> --reason`, on any
  live record: the record moves to `superseded/` with `superseded_by`,
  `kind_at_supersession` (the kind it had) and the supersession note under its
  title, and the successor's `supersedes` gains the record **in the same
  write**, so the link is never one-way. The successor must be present and in
  force. Superseding one member of a bundle of two leaves the other a
  `bundle-member` whose history says the bundle now has one member, and the
  retired member keeps the bundle it left as `bundle_at_supersession` with
  `bundle: null`.
- **A shipped intent never changes kind.** `--kind discipline` on a shipped
  record is refused with the remedy: file a discipline that supersedes it, then
  supersede the shipped record by that discipline. The verb writes no
  discipline on any shelf — a discipline is a `## Rule` record, not a
  relabelled press release.

The write is all-or-nothing under the intent store's lock: every refusal comes
before the first write, and a failure part way through puts back every file
already written. Report the paths from `moved` and `written`, the `survivor`
when there is one, and any `open_specs` — an open spec still naming a record
just superseded is a fact to act on (close it, or retire it by hand), not
something the verb decides. After that write, a supersession repoints every
link that named the record's old path: Report each rewrite under `relinked`
(`file`, `line`, `from`, `to`). A repoint that fails leaves the supersession
standing, with one stderr warning, and record-lint's `links_resolve` names each
link left behind.

## Edge: add or remove a dependency edge

An intent names the intents it depends on in two lists: `blocked_by` (it
cannot ship before them) and `builds_on` (it is cheaper or better if they exist
first). The build's pre-start check refuses an intent whose `blocked_by`, or whose
open spec's `blocked_by`, names one not yet settled: a blocker is settled when it is shipped or a discipline,
or when its supersession chain ends at a shipped intent, a discipline or an
accepted decision. Record-lint's edge rules read both of an intent's lists; a
spec's `blocked_by` is read by the build's pre-start check, which the status
board also runs to mark an intent startable, and record-lint checks only that
each record it names exists. `edge` is the verb
that writes them, the intent counterpart of `capture link`:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent edge <itd-N> --blocked-by <itd-M,...> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent edge <itd-N> --unblock <itd-M,...> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent edge <itd-N> --builds-on <itd-M,...> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" intent edge <itd-N> --drop-builds-on <itd-M,...> --json
```

The flags combine in one call. For each list the removals are applied
**before** the additions, so the same id on both sides is a net no-op, and an
id the list already holds collapses, so a repeated edge succeeds unchanged.
Report `intent_id`, `path`, `blocked_by` and `builds_on` (both lists **after**
the write) from the JSON.

Every refusal writes nothing: an id that is not `itd-N`, a record naming
itself, a target no intent store holds in any bucket, and a removal of an edge
the list does not currently hold, which is refused naming the current list.
Naming a shipped, superseded or discipline intent is legal: existence is what
the edge claims, and the build's check follows a superseded blocker to the
record that replaced it. The subject may sit in any bucket and never moves. An
emptied list is written `[]`, the shape a new draft carries, and a list spelled
as a block sequence (one `- itd-N` per line) stays one.

## Link

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent link <itd-N> <spc-N> --json
```

Retroactively writes a planned intent's `spec_id` when a spec already claims
it (the one-sided-link remedy `ready` reports). Report the linked pair.

## Review / ingest

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit --json                               # list the owed fidelity reviews (read-only)
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit --owed [--max <n>] --json            # drain them oldest first (see Drain below)
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit <itd-N> --json                       # re-emit a shipped intent's review request
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit ingest --verdict-json <file> --json  # apply a host-produced verdict
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit ingest --verdict-json <file> --dry-run --json  # check it; write nothing
```

**Practise an input before it counts.** `intent audit ingest`, `intent
consistency ingest` and `intent prepass --findings-json` each take `--dry-run`:
the input is judged through the same validator the real run uses, and the run
prints what it would write (each path, created or replaced, and its size) and
what it would ask the issue ledger to do, or the refusal the real run would give,
in the same words and with the same exit 2. Nothing is written anywhere. A record
the ledger would file is named with `<id>` where its minted id goes, and an open
issue it would link instead (the one already carrying an owed audit check) is
named by its own id, so a re-ingest the real run leaves unchanged plans nothing. A
failed verdict with no open carrier that would hold the next release plans the
new `major` and each issue it would decline, and a passing verdict's plan shows each issue
it would move from `open/` to `resolved/`. With
`--json` the usual result carries `"dry_run": true`, `would_write` and
`would_do`. A verdict the ingest would quarantine plans the quarantine.

**Bare `intent audit` lists the debt and writes nothing.** Every `spec close`
that ships an intent parks an OWED review marker, so a fidelity review is owed
by construction. The listing reads the first marker of every intent in
`shipped/` and returns one entry per shipped intent (`intent_id`, `state`,
`receipt_id`, and `re_emit` where the review is owed), with the totals `owed`,
`dead_lettered`, `ingested` and `hand_audited`. The owed set is `OWED` plus
`none`: a shipped intent with no marker at all owes the review too, and its
re-emit mints the receipt, unless its Audit Notes read as a hand-written audit:
one of its paragraphs or list items names an acceptance criterion (`ac-2`,
`criterion 2`, or an item of a numbered list) and gives one of the auditor's
verdicts in capitals (`MET`, `MET_WITH_CONCERNS`, `NOT_MET`, `INCONCLUSIVE`).
Such an intent's state is `hand-audited`: it is counted in `hand_audited`,
carries no receipt and no re-emit, and is not owed. Any other note, a ruling's
amendment line among them, leaves the intent owed. A `DEAD_LETTER` review is listed under its own heading, unreviewed,
with the reason the quarantine recorded, and is not counted as owed. An
`INGESTED` review whose verdict left a check owed carries `audit_owed: true`,
the `audit_owed_issue` carrying it and its `re_emit`, is counted in
`audit_owed` (and in `ingested`), and is listed in the text form under its own
heading with its issue and its re-run command; any other `INGESTED` one is not
listed in the text form. Report the owed total and, for
each owed intent, its receipt and its re-emit command. The listing names the
re-emit, never the request file: the request lives in the gitignored local tier
and may have been swept. It exits 0 whatever it finds; no gate reads it.

An intent this checkout does not hold is refused; when a peer holds it (a
sibling worktree or a local branch, see `/abcd:peers`) the refusal names the
peer's branch, path and bucket instead of answering not found.

Ingest is fail-closed: report the returned status (`ingested`, `dead_letter`,
or `noop`) and, for `dead_letter`, the reason. Report `redacted` whenever it is
non-zero: words of the verdict were replaced before they were written, so send
the user to the intent's Audit Notes. The `--json` result's `recorded`
says what the ingest wrote into the record: `verdict`, `quarantine` or
`nothing`. The acceptance rollup and the disposition split (`criteria`, `met`,
`met_with_concerns`, `not_met`, `inconclusive`, `conditions`, `survived`,
`narrowed`, `falsified`, `untested`) appear only beside a recorded verdict; a
quarantine carries `conditions_untested` (every scope condition it recorded
untested), `dead_letter_path` and `reason` instead. A second ingest for a receipt
already ingested is a `noop` when its payload renders to the block on the record,
replaces that block in place when it renders differently (`ingested`, reported
as `replaced`), and is refused with nothing written when it does not validate:
a bad re-ingest never dead-letters a verdict already ingested. A verdict whose
prose cites a record id that names no record is refused too, naming the id, with
nothing written, wherever the repository's record-lint gates prose citations in
the intent store: re-word the prose to describe the record and ingest again.
Each review block closes on its own `<!-- abcd-review-end receipt=rcp-… -->`
line, and only a marker on a live line of `## Audit Notes` counts: a note written
below a block stays when the block is replaced, and a marker quoted in a fenced
example or an HTML comment is not review state.

**Model-tier routing.** Both `intent audit <itd-N>` and `intent audit ingest`
dispatch the `intent-auditor` agent, and each resolves that agent's model tier
before anything else runs: an invocation override, over the repository's
`.abcd/config/oracle-routing.json`, over the machine's
`~/.abcd.noindex/oracle-routing.json`, over abcd's bundled proposal (which applies only
once a table is accepted). The override is `--route
<agent>=<tier>[@<connection>][?k=v,...]`, naming the one agent this invocation
dispatches (a second `--route` is refused, not merged), with the tier one of
`local`, `economy`, `frontier` or `host-decides`; it governs this run alone. The
emit's `--json` result carries the request block as a `routing` member (`agent`,
`tier`, `fan_out`, `source`, `origin`, `override`, `connection`, `fallback`),
its text a `routing:` line, and the request file a `## Routing` section after
the provenance block: run the auditor at that tier where the harness lets you
choose one. The section sits outside the hashed prompt, so it never moves
`prompt_hash`. The request `spec close` emits when it ships an intent carries
the same section; a routing table that cannot be read leaves that request
without one, one stderr warning names `intent audit <itd-N>` as the re-emit that
adds it, and the close stands. The bare listing and `--issue-drift` dispatch no agent and refuse `--route`. The
ingest's `--json` result carries a `route` receipt (`tier_asked`,
`connection_tried`, `connection_used`, `fallback_reason`, `override`,
`settings_sent`, `model_reported`, `provider_call`, null until a provider adapter answers the step, and
`unpinned`, the fields the receipt could not pin, each with its reason) and its text a `route:` line; relay it with
the result. When no configured provider can serve the tier, one stderr line says
the step goes through the harness instead. A `--route` naming an agent this
invocation does not dispatch, a tier outside the set, a connection this machine
has not configured, or a routing table that cannot be read exits 2 before
anything is written. With no table accepted and no `--route`, the step asks for
`host-decides` on the harness and no stderr fallback line is printed; the
`routing:` line still reports `host-decides`, decided by `none`, via `harness`.

**No provider is sent the audit of one intent.** Its request carries the
auditor's instructions and the intent's criteria, not the delivered code, and a
provider call has no tools to read it. So when `oracle.roles.intent-auditor` in
`~/.abcd.noindex/config.json` points at a provider, keyed or not, `intent audit
<itd-N>` and `intent audit --owed` exit 2 before anything is written or sent,
and an ingest of a verdict exits 2 too. Relay the refusal, then run the step on
the harness with `--route intent-auditor=host-decides`, on the request and on
the ingest. `spec close` warns on stderr with that command and sends nothing:
the close stands and the review stays owed.

**A consistency pass routed to a provider has already run.** `intent
consistency` sends the request and the corpus it emitted, which carry the texts
it judges, ingests the answer, and prints the ingest's result with a `route`
receipt whose `connection_used` names the provider and whose `provider_call`
names the provider, the model asked for and the model it reported. **When
`route.connection_used` is not `harness`, the step already ran: do not dispatch
the intent-auditor and do not ingest anything; relay the result.** A provider
that holds a key takes only self-contained agents (ruling DR5 of 2026-09-29),
and the intent-auditor reads files, so on one the pass is refused at exit 2
before anything is written or sent, naming the rule and
`oracle.bundled_context_providers`; relay the refusal. A provider that could not
be reached leaves the request to you with one stderr line, and the `routing`
block then names the harness. An ingest handed findings you produced while the
agent is routed to a provider is refused at exit 2; `--route
intent-auditor=host-decides` keeps one run on the harness.

**Hand the auditor the whole request file.** `intent audit` writes it to the
reported `request_path`. It states the criteria count, lists every scope
condition under the `cond-…` identity the verdict disposes it by, and carries a
`## Verdict shape` section rendered from the structure the ingest decodes, so a
reviewer working from the request alone has the shape to write against. The
result's `status` names the receipt's state and `request_written` the act: a
re-emit of an owed receipt rewrites its request (`already_owed`,
`request_written: true`, text `request rewritten:`), a re-emit of a receipt
whose ingested verdict left a check owed rewrites it for the re-run
(`check_owed`), and a re-emit of any other ingested or dead-lettered receipt
writes none and names no `request_path`. Its
`## Provenance` block states the `rubric_hash` and `prompt_hash` the host
computed. The auditor echoes both
verbatim into `policy`; it never computes either itself. The ingest recomputes
them and refuses a verdict carrying any other value, leaving the receipt parked
so the request can be re-emitted and the audit re-run — so a made-up hash costs
a whole review rather than quietly writing provenance nobody issued.

The verdict also disposes the intent's scope conditions, keyed to the `cond-…`
identity each one carries: every condition receives exactly one of `survived`,
`narrowed`, `falsified` or `untested`, and a `narrowed` condition states what it
now holds under. Coverage is exact in both directions — a conditionless intent
takes an empty block, a conditioned one a full one — so a partial or invented
disposition quarantines the whole payload rather than applying half of it.
Report the returned split alongside the acceptance rollup.

**A failed or undecided audit leaves the intent shipped and flagged.** When the
verdict judges any criterion `NOT_MET` or `INCONCLUSIVE`, the intent stays in
`shipped/` and its changelog entry stands; its Audit Notes block carries an
audit-owed flag naming each such criterion, the receipt, the remedy and the
issue carrying the check. The ingest captures that issue itself — a `major`
`bug` for a failure, a `minor` `inconsistency` for an undecided verdict, with
the remedy "fix, then re-run the audit" or "re-run the audit" — and a later
undecided audit of the same receipt links to it while it is open, concurrent
ingests included. A later failed audit links to it only where the release's
findings gate would stop the next cut for it: `major` or `critical`, outside the
standing backlog, and not deferred for this cut. Otherwise the
ingest files a new `major` (`critical` where an issue it replaces is), which
names what it replaces, declines the old one as its duplicate and names the new
one in the flag, since a failed re-run is new evidence for this cut. Where the
tag or its ledger cannot be read, or an open carrier is deferred past a release
tag this clone does not hold (`git fetch --tags` brings it), the ingest is
refused and nothing moves. The ingest also draws its own dry run of each issue
it resolves or declines, all before the first move, and each again immediately
before its own. One that cannot be read whole, a linking file or a path it
cannot read, refuses the ingest (exit 2, `dry-run/required`) with no issue
moved. So does a record or a linking file that changed in between, naming the
paths, and the issue ledger is put back. Settle what it names and ingest the
verdict again. `--dry-run` shows the moves beforehand; no such run is required.
Where several open issues carry one receipt's check, the most severe that may be
linked is kept, the oldest among equals, and the others are declined as its
duplicates (`owed_issue`, `owed_issue_linked`, `audit_owed` in the JSON;
`audit owed:` and `captured`/`carried by` lines in the text). Commit the
captured record, and the move of any issue declined, with the intent. To pay
the check, fix what failed, run `intent audit <itd-N>` (status `check_owed`:
the request is rewritten for the re-run), hand the request to the auditor,
and ingest its verdict: one that judges no criterion `NOT_MET` or
`INCONCLUSIVE` clears the flag with a dated line and resolves every open issue
carrying that check (`flag_cleared` names the flagged one).

**A refused verdict moves nothing.** The whole Audit Notes block is composed
and checked (its citations, its size, its redaction) before the ledger is
asked, so a refusal leaves every issue where it was. The record is written
under the ledger's lock and the intent store's, once an owed check's flag names
an issue that still carries it, or a passing verdict's check has no open issue;
where another run moved them meanwhile, the ledger is asked again. A write that
fails after the ledger has moved puts the issues back, except what another run's
recorded verdict rests on (an issue its flag names, or whose flag it cleared),
and a ledger
that cannot file or resolve refuses the ingest; ingest the verdict again once
the cause is gone. A
refusal that could not put the ledger back says so and names no unwritten
state: read the records under `.abcd/work/issues` before committing.

## Drain: pay the owed reviews, oldest first

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit --owed --max <n> --json
```

`--owed` is the bounded command that pays the review debt. It returns `queue`
— the owed reviews, oldest shipped first (`shipped` is the day the intent
entered `shipped/`, and `shipped_state` says which fact holds: `dated`;
`uncommitted`, shipped in the working tree and not yet committed, with no day
and last; or `unknown`, when the history could not be read, which leaves every
day unknown and the queue in mint order), at most `max` of them — with `owed`, the whole total, and
`remaining`, how many the cap left out. `next` names the oldest one's
`request_path` and its `routing`: the command has just emitted that request,
exactly as `intent audit <itd-N>` does — its routing section included, and a
`--route intent-auditor=<tier>` override applied the same way — minting the
receipt if the intent had none. An entry whose request cannot be emitted (a
malformed `spec_id`, an unreadable file) carries `emit_error`, and `next` is
the first entry after it that emits, so one bad record never blocks the drain;
no `next` while `owed` is above zero means no listed entry could be emitted.
It writes: the emit parks the OWED stub in a markerless intent, a committed
record, so even a look leaves a diff; bare `intent audit` is the read-only
listing. It runs no reviewer, and an auditor routed to a provider is refused as
for one audit. Nothing owed is `owed: 0` and no `next`; report it and stop.
`--max` without `--owed` is refused, as are `--owed` with an intent id or with
`--issue-drift`.

Run the loop one audit at a time, never in parallel — the cap and the one
auditor at a time are what bound the cost:

1. **Check for an auditor first.** The `intent-auditor` agent must be in the
   host's agent listing. When it is not, or its launch is refused, run no
   audit: every entry stays owed, nothing is marked failed or dead-lettered for
   want of a reviewer, and the summary says why nothing ran ("0 audited; 12
   owed left owed: no intent-auditor available — <what the host said>"). A
   refused launch part-way through stops the loop the same way, and the
   summary names the entries it did not reach.
2. **For each entry in `queue`, in order:** an entry carrying `emit_error`
   is not audited — report it with its error, as needing a hand fix, and take
   the next. Otherwise run `intent audit <itd-N> --json`, with the same
   `--route` when the drain was given one (for the entry `next` names the
   request is already written, and the re-emit is idempotent), hand the whole
   request file to the `intent-auditor` agent, write the verdict it returns to
   `.abcd/.work.local/scratch/`, and run
   `intent audit ingest --verdict-json <file> --json`, with that `--route` too:
   without it the ingest takes the machine's route. The verdict lands exactly
   as a single audit's does — the Audit Notes block, the receipt, the scope-
   condition dispositions. Report the ingest's status, then take the next
   entry; start the next audit only after this ingest has returned.
3. **A NOT_MET or INCONCLUSIVE verdict is captured by the ingest, never
   fixed here.** Every intent the drain reaches has already shipped, so a
   criterion it did not meet, or could not decide, is a check still owed
   against delivered work: the ingest flags the intent and captures the one
   issue carrying it (its `owed_issue`), so file nothing by hand — report the
   issue id and continue the loop. The drain changes no code and un-ships
   nothing; the fix round belongs to whoever takes the captured issue. A
   `dead_letter` ingest is reported with its reason and is listed apart by
   bare `intent audit` from then on.
4. **Summarise:** how many were audited, the ingest outcome of each, the
   issues the ingests captured or linked for an owed check (their ids), the entries skipped for an
   `emit_error`, how many stay owed — the command's `remaining` plus any entry
   the loop did not reach — and why the loop
   stopped: the queue ran out, the cap was reached, or no auditor was
   available.

A host without this page drives the same pair by hand: the text form prints
the ordered list and the `next:` request path, and after the verdict is
ingested the next `--owed` run finds the queue one shorter. Nothing starts the
drain on its own: the spec close still only parks the OWED marker, and no hook,
gate or schedule runs a reviewer.

## Condition: disposition one scope condition from a reading or a delivery

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent condition <itd-N> --json          # read-only: each condition's standing
"${CLAUDE_PLUGIN_ROOT}/abcd" intent condition <itd-N> <cond-id> \
    --disposition <survived|narrowed|falsified|untested> \
    --occasioned-by <rdi-N|itd-N> --grounds "<why>" [--narrowing "<what now holds>"] --json
```

The verdict ingest above is one writer into a shipped intent's scope-condition
dispositions; this is the second. It records that a reading item, or a later
delivery, changed an assumption's standing, keyed to the `cond-…` identity the
condition carries rather than to its wording, and joined to what occasioned it.

- **With the intent alone** it writes nothing. Report every condition's standing
  disposition and the block it came from (`from verdict rcp-…` or
  `from condition <occasion>, <date>`), or `untested (no block)`. `--json`
  carries the whole history under `dispositions` and the fold under `standing`.
- **With a condition id** it appends one dated block to `## Audit Notes`:
  the identity, the value, the occasion and the grounds, with the narrowing
  under a `narrowed` value. The occasion is a reading item at any position, or
  an intent in `shipped/` whose delivery changed the condition's standing. Ask
  the product thinker, who reads as the researcher here, for the value and the
  grounds, with the mode set to them first (`abcd mode product-thinker`); the
  reading names the tension
  and never marks the condition itself.

A condition's standing is its latest reading-occasioned block where it has one,
and otherwise its latest verdict: a fidelity verdict leaves a reading-occasioned
block standing unless the verdict's rationale names that block's occasion,
wherever the two sit in `## Audit Notes`. The verdict ingest reports each block
it leaves standing (`still standing: …`); an auditor who meant to override one
names its occasion in the rationale and ingests again for the same receipt,
which replaces the ingested verdict (reported as `replaced`).

Every refusal exits 2 with nothing written: an intent not in `shipped/` (the
refusal names its bucket), a condition id the intent does not carry or carries
twice, a value outside the four, grounds below the substance floor, `narrowed`
without `--narrowing` or `--narrowing` with any other value, an occasion that
does not resolve (an absent reading item, or an intent that is absent or not in
`shipped/`), and the intent named as its own occasion. The grounds and the
narrowing are redacted before the write; report a `redacted` count when there
is one. When the reading item's `constraint_in_play` cites a different
condition's identity, the result carries `occasion_citation` and the render a
`note:` line: report it as a question for the researcher, never as a refusal.

## Issue drift: does every promote join read from both ends?

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit --issue-drift            # warnings on stderr, exit 0
"${CLAUDE_PLUGIN_ROOT}/abcd" intent audit --issue-drift --strict   # exit 1 on any finding (CI)
```

An intent promoted from a ledger record names it in `related_issues`, and the
record names the intent back in `related_intents` (`/abcd:capture promote`
writes both). The drift check walks the intent store and the ledger, readings
included, and reports each join that does not hold: `one_sided` (an intent names
a record that does not name it back; from a reading item's end, the reverse —
an issue's one-way `related_intents` is a loose relation and is not reported),
`dangling` (either end names a record the tree does not hold),
`shipped_unresolved` (a shipped intent names an issue that is not in
`resolved/`), and `retired_field` (a record still carrying a retired back-link
key — `/abcd:capture migrate --apply` rewrites it). Report the finding count,
each finding's kind and records, and the receipt path the run left under
`.abcd/.work.local/logs/audit/`. The ledger is per checkout, so the check names
the one it read: a stderr line `abcd intent audit --issue-drift: ledger of
<checkout> on branch <branch>`, or with `--json` a `ledger` member carrying
`checkout` and `branch`. It writes to neither store. `--strict` without
`--issue-drift` is refused.

## Consistency: where do two records contradict each other?

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" intent consistency --json                               # the brief and every intent
"${CLAUDE_PLUGIN_ROOT}/abcd" intent consistency <itd-N> --json                       # one intent against the rest
"${CLAUDE_PLUGIN_ROOT}/abcd" intent consistency ingest --findings-json <file> --json # file the findings
"${CLAUDE_PLUGIN_ROOT}/abcd" intent consistency ingest --findings-json <file> --dry-run --json # check them; file nothing
"${CLAUDE_PLUGIN_ROOT}/abcd" intent consistency ingest --findings-json <chunk 1> --findings-json <chunk 2> --json # every chunk of an overflow
```

The cross-document pass (the intent-auditor's Role 2). The first form reads the
whole corpus — every brief page, and every intent outside `superseded/` as its
title, press release, scope, decisions and rule — and the second narrows it to
one intent against the rest. Neither judges anything: each assembles the corpus
into `corpus_path` and writes the request to `request_path`, both under
`.abcd/.work.local/reviews/`, names the commit the tree stood at
(`review_of_commit`), and writes nothing else. The request carries a
`## Findings shape` section rendered from the structure the ingest decodes. A superseded or unknown intent is
refused. The corpus is read from the working tree, so when a corpus document is
edited, untracked or deleted relative to that commit the emit says `dirty: true`,
names the paths in `dirty_paths`, and the report carries the mark beside its pin
rather than refusing. The ingest reads the tree again against the pinned commit
and marks the report with every path either reading names, so a mark edited out
of the request, or an edit committed since the emit, never leaves the report
clean.

**The request limit.** The emit measures the corpus file it would write, in
bytes, against `consistency.max_request_bytes`: read from the repository's
`.abcd/config.json`, else `~/.abcd.noindex/config.json`, else 524288 (512 KiB).
A value below 65536 or above 1048576 (the most a provider dispatch sends), or a
misspelt key under `consistency`, refuses the emit naming its file. A corpus
within the limit is one request and one corpus file, and the result carries no
`overflow`. A corpus over it is reviewed in chunks, and the whole corpus file
is not written: the result's `overflow` states `corpus_bytes`, `limit_bytes`,
the `groups` the documents were packed into in path order, the `chunks`, and
the `unreviewed` documents (each `path` with its framed `bytes`, too large for
any chunk, so no chunk reads it; the emit and the ingest each warn on stderr
naming every one). `chunks` lists each chunk's `index`,
`receipt_id`, `request_path`, `corpus_path`, `documents` and `bytes` (its
request and corpus file together), and `chunk_bytes` totals them;
`request_path` and `corpus_path` at the top are then empty, and `receipt_id` is
the emit's. A plan of more than 128 chunks is refused with nothing written,
naming its count and a larger `consistency.max_request_bytes` to try (or, when
none up to 1 MiB plans within it, a run scoped to one intent). A run
over the whole corpus writes one chunk for every pair of groups, so every pair
of documents is read together in at least one chunk; a run scoped to one intent
puts that intent in every chunk beside each group of the rest, and refuses
when the intent alone cannot fit the limit. Each chunk is an ordinary request
and corpus pair: its manifest lists that chunk's documents only, so a finding's
ends must both be in the chunk.

Then run the pass, one request at a time (one per chunk when the corpus
overflows):

1. Dispatch the `intent-auditor` agent with its **Role 2** section, handing it
   the whole request file and the corpus file it names. Relay the request's
   `## Routing` tier where the harness lets you choose one; `--route` works as
   it does for the audit above.
2. Save the single JSON block it returns to a file, unedited.
3. Run the ingest on that file and report its result. For a chunked corpus,
   run every chunk first and ingest all of their files in one call, one
   `--findings-json` per chunk: the ingest refuses, writing nothing, unless it
   holds exactly one valid payload for every chunk of one emit (a chunk
   missing or given twice, chunks of two emits, or a chunk beside an unchunked
   payload). Findings of different chunks that share a key are one finding,
   numbered in chunk order. Each pair of documents is owned by one chunk, whose
   request alone asks for it; a finding on a pair another chunk owns is set
   aside rather than filed, and `set_aside` counts it.

On a provider route, the emit states the chunk count and their bytes on
stderr, then sends the chunks one after another and ingests them together; if
any send falls back to the harness, every chunk is left to the host, and it
says so on stderr. Each answer the provider returned is kept as it arrives, at
`.abcd/.work.local/reviews/<chunk receipt>.findings.json`, and the fallback
names those files: give them to the ingest for their chunks beside the ones
the host runs, or run again on the provider route, which sends only the chunks
whose kept answer is missing, no longer validates, or came from another
connection or model than the route now names. Once a set is ingested, by
either path, its kept answers are removed, so a later run asks the model
again. To make the next run ask again before then, delete the kept files
(`<chunk receipt>.findings.json` and `<chunk receipt>.route.json`). Each chunk is a request
paid for on its own, so a plan with more than `--max-chunks` (default 8)
chunks still to send is refused there at exit 2, with nothing written or sent,
naming that count and its bytes (a chunk a kept answer serves is not counted);
run again with `--max-chunks <count>` to send them. A harness emit is
not capped by it.

The ingest validates before it writes anything. It refuses, with nothing
written: a receipt no request here was issued for, a corpus that moved since the
request (re-emit and run the pass again), provenance hashes the host does not
issue for the receipt (likewise: a request an earlier binary wrote no longer
matches, so re-emit and run the pass again), a class or severity outside its set, an end whose path is not a corpus
document or whose quote is not in it (twelve characters at least), and a
finding with fewer or more than two ends or one that repeats another. A scoped
run also refuses a finding with no end in its intent. And a finding it would
file whose text cites a record id that names no record is refused, naming the
finding and the id, wherever the repository's record-lint gates prose
citations in the issue ledger: every finding is checked before the first is
filed, so re-word the prose to describe the record and ingest again.

Every finding carries a stable key (`finding_ref` in each `--json` row), `cfk-`
and sixteen hex digits, derived
from its class, its two ends' paths (with an intent's bucket, an issue's status
folder and a spec's `open`/`closed` folder dropped, so a record moving between
them keeps the key) and their quotes with whitespace collapsed: the same
contradiction carries the same key on every run.

A payload that validates is written in two places. Each finding is filed as one
issue (`inconsistency`, from an `agent-finding`, located at its first end, with
the report as its evidence, carrying the key as `finding_ref:`) — unless a
record already holds it. A record in `open/` carrying the key links the
finding to it; failing that, a record in `resolved/` or `wontfix/` carrying the
key marks the finding `addressed`, naming that record, and files nothing; and
failing both, an open record that quotes either end and names its document
(one filed before keys existed) links it. Linking and marking write nothing to
the record. A finding it files runs the capture verb's filing-time match on its
summary and explanation, never against a record the same pass filed, and
carries a `duplicates:` or `refines:` link naming each likely double; each row
reports it as `match`. And one dated report lands on the reviews shelf,
`.abcd/work/reviews/<date>-consistency[-<itd-N>]/00-summary.md`, pinned to the
commit the pass read (for a chunked corpus, one report covering every chunk,
whose header states the overflow, the unreviewed documents and every chunk's
receipt, and whose `receipt` is the emit's), listing every finding with its key, both ends quoted and
located, and the record it was filed as, linked to (`already open`) or
addressed by (`addressed: resolved` or `addressed: wontfix`); a second run the
same day takes the next free suffix. A summary is held to the 1 MiB the reviews
board reads: when every finding in full would take it past that, the summary
keeps its header and the findings table, which every record's evidence line
points into, and each finding in full goes to `01-findings.md` beside it, under
the same number. A pass whose table alone would pass the limit is refused before
the first finding is filed, so no record cites a report that was never written;
run it over one intent against the corpus instead. Each row's `state` is `filed`, `linked`
or `addressed`, and an addressed row's `addressed_by` names the record and its
folder. Report `status`, `report_path`, and the `filed`, `linked` and
`addressed` ids, and `redacted` whenever it is non-zero: words were replaced in
the report or a filed record before it was written, so send the user to them.
The same findings ingested again are a `noop` naming the report.
The brief and the intents are never edited: act on a finding through its issue.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain intent` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd intent [text] [flags]`
  - An example call is `abcd intent "let a reviewer read the board from a phone"`.
  - What usually follows:
    - `abcd intent plan <itd-N>`, to plan the draft.
    - `abcd intent hold <itd-N> --reason "<text>"`, when the draft must wait on a ruling.
- `abcd intent audit [<itd-N>] | audit --owed [--max <n>] | audit --issue-drift [--strict] [flags]`
  - An example call is `abcd intent audit itd-2609010000000001`.
  - What usually follows:
    - `abcd intent audit ingest --verdict-json <path>`, once the host has run the audit and composed its verdict.
- `abcd intent audit ingest --verdict-json <path> [--dry-run] [flags]`
  - Reads `--verdict-json`, the intent audit verdict, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain intent audit ingest --input verdict-json` prints its shape.
  - An example call is `abcd intent audit ingest --verdict-json verdict.json`.
  - What usually follows:
    - `abcd intent condition <itd-N>`, to disposition the shipped intent's scope conditions.
- `abcd intent condition <itd-N> [<cond-id> --disposition <survived|narrowed|falsified|untested> --occasioned-by <rdi-N|itd-N> --grounds "<why>" [--narrowing "<what now holds>"]] [flags]`
  - An example call is `abcd intent condition itd-2609010000000001`.
  - What usually follows:
    - `abcd intent condition <itd-N>`, to disposition the next condition.
- `abcd intent consistency [<itd-N>] [flags]`
  - An example call is `abcd intent consistency`.
  - What usually follows:
    - `abcd intent consistency ingest --findings-json <path>`, once the host has returned its findings.
- `abcd intent consistency ingest --findings-json <path> [--findings-json <path>...] [--dry-run] [flags]`
  - Reads `--findings-json`, the consistency findings, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain intent consistency ingest --input findings-json` prints its shape.
  - An example call is `abcd intent consistency ingest --findings-json findings.json`.
  - What usually follows:
    - `abcd capture list --open`, to see the captures the findings filed.
- `abcd intent edge <itd-N> [--blocked-by <itd-M,...>] [--unblock <itd-M,...>] [--builds-on <itd-M,...>] [--drop-builds-on <itd-M,...>] [flags]`
  - An example call is `abcd intent edge itd-2609010000000001 --blocked-by itd-2609010000000002`.
  - What usually follows:
    - `abcd intent ready <itd-N>`, to see whether the intent is ready with its new edges.
- `abcd intent hold <itd-N> --reason "<text>" [flags]`
  - An example call is `abcd intent hold itd-2609010000000001 --reason "waiting on the product thinker's ruling on scope"`.
  - What usually follows:
    - `abcd intent unhold <itd-N>`, once the ruling the hold waits on is made.
- `abcd intent interview <itd-N> [--answers <file>] [--answered-in <place>] [flags]`
  - Reads `--answers`, the interview answers.
  - An example call is `abcd intent interview itd-2609010000000001`.
  - What usually follows:
    - `abcd intent ready <itd-N>`, to see whether the intent is ready once the interview is answered.
- `abcd intent link <itd-N> <spc-N> [flags]`
  - An example call is `abcd intent link itd-2609010000000001 spc-2609010000000002`.
  - What usually follows:
    - `abcd intent ready <itd-N>`, to see whether the intent is ready to implement.
- `abcd intent plan <itd-N> [<itd-N>…] [--bundle <name>] [--target <vX.Y.Z|next>] [flags]`
  - An example call is `abcd intent plan itd-2609010000000001`.
  - What usually follows:
    - `abcd intent interview <itd-N>`, to run the intent's planning interview.
    - `abcd intent ready <itd-N>`, to see whether the planned intent is ready.
- `abcd intent prepass <itd-N> [--findings-json <path> [--dry-run]] [flags]`
  - Reads `--findings-json`, the pre-pass findings, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain intent prepass --input findings-json` prints its shape.
  - An example call is `abcd intent prepass itd-2609010000000001 --json`.
  - What usually follows:
    - `abcd intent plan <itd-N>`, once the planning brief is written.
- `abcd intent ready <itd-N> [--grounds "<pursued|deferred|declined>: <conjecture>"] [flags]`
  - An example call is `abcd intent ready itd-2609010000000001`.
  - What usually follows:
    - `abcd build <itd-N>`, when it reports the intent ready.
- `abcd intent reclassify <itd-N> --kind <standalone|bundle-member --bundle <name>|superseded --by <itd-M|adr-N> --reason "<why>"> [flags]`
  - An example call is `abcd intent reclassify itd-2609010000000001 --kind superseded --by itd-2609010000000002 --reason "absorbed by the later intent"`.
  - What usually follows:
    - `abcd intent`, to see the intent store with the change.
- `abcd intent target <itd-N> <vX.Y.Z|next> [flags]`
  - An example call is `abcd intent target itd-2609010000000001 v0.11.0`.
  - What usually follows:
    - `abcd intent ready <itd-N>`, to see whether the intent is ready for its release.
- `abcd intent unhold <itd-N> [flags]`
  - An example call is `abcd intent unhold itd-2609010000000001`.
  - What usually follows:
    - `abcd intent plan <itd-N>`, to plan the intent the hold kept back.
<!-- /generated -->

**User input:** $ARGUMENTS
