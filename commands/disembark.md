---
name: disembark
description: "Pack a repository into a lifeboat, probing and planning first: Writes nothing in the source, only inside the lifeboat; refuses an unknown sub-verb."
argument-hint: "pack <source-repo> <dest> [--replace] | plan [<source-repo>] | probe [<source-repo>] [--list] | coverage <report.json>... | review <lifeboat-dir> <source-repo> [--review-json <file|->] [--dry-run] | principles <lifeboat-dir> [--principles-json <file|->] [--dry-run] | press-release <lifeboat-dir> [--press-release-json <file|->] [--dry-run] | graveyard <lifeboat-dir> --lessons-json <file|-> [--dry-run]"
block: people
---

# `/abcd:disembark` — pack a lifeboat

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Mine a repository's record into a portable lifeboat at `<dest>`. The source is
**never written** — a probe and plan read it read-only, and the pack writes only
to the destination. This is the out-of-tree model (adr-35): point it at any repo,
touch nothing, write elsewhere.

## Bare — the sub-verbs

`"${CLAUDE_PLUGIN_ROOT}/abcd" disembark` lists the eight sub-verbs, each with
one command, and names `abcd disembark probe .` to run first. A lifeboat sits
wherever it was packed and nothing records where, so there is no state to
count. It writes nothing. `--help` prints the usage; `--json` prints the same
help.

## Probe first (coverage readout)

See which brief sections a lifeboat could ground from the source, without writing
anything. The repo argument is optional and defaults to the current directory:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark probe <source-repo> --json
```

This is the coverage experiment's read-only readout: every brief section comes
back marked `grounded`, `partial`, or `blank`, alongside what was searched, and
every `partial` carries a `reason` naming what was found and what would ground
it. It writes nothing into the source and runs in a small fraction of a full pack's time
(no delegated model work). `coverage.{json,md}` are written only by `pack`.

In a terminal, `abcd disembark probe` without `--json` draws a summary: the
sections grounded (with their share), partial and blank, number first, then the
repository's commits with where the probe read from on a grey line beneath, and
the plan as the command to run next:

      abcd disembark probe

      ✓     24  sections grounded (100%)
             0  partial
             0  blank
        16,378  commits
                From git, conventions and abcd's record

      Run abcd disembark plan .

A partial or blank count above zero is marked and points at `abcd disembark
probe --list`, which prints every section with its status, tier, confidence and
evidence (`scope: WIDE` heads it after `--include-ignored`, which the summary
says as a warning). A repository named by path is `<repo>` in the Run line,
since the path typed is never repeated. The summary is never wider than 52
columns, and `--json` is the same report with or without `--list`.

## Dry run next (recommended)

Show the exact file set a pack would write, without writing anything:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark plan <source-repo> --json
```

Report `file_count`, `total_bytes`, `manifest_sha256`, and any `omissions` (what is
left out: records too large or unreadable to carry, the hand-written brief
chapters, files in the principles folder that are not principles, and any record
folder that is present but would not open for listing).

The plan runs the secret scan pack runs and reports it as `secret_scan`: `ran`,
`total`, `matches`, each a `path`, `line` and `kind`, never the matched text, and
`advice`, what to do about them. A match with `in_name` is in a file's name and
has no line.
A `total` above zero means pack will refuse, so relay the matches and let them be
fixed first. `ran: false` carries a `reason`, and then the plan says nothing
about whether pack would refuse. The plan exits 0 either way. When nothing
stands in the way, pack for real.

## Scope: what the scan reads

The free-text tree scan — the one that grounds evidence and open-question
markers by reading source files — honours `.gitignore` by default. A file the
user told git to ignore is out of that scan, because a lifeboat cites its
evidence by `path:line` and is meant to be shared, so a scan that read ignored
files could carry a repository's scratch, logs and local notes into the
artefact. Declared record families (ADRs, issues, intents, specs, the
decision records under `.abcd/work/decisions/` with the
`.abcd/work/DECISIONS.md`, frozen, where there is one, the hand-written
principles under `.abcd/development/principles/`, and every
release retrospective under `.abcd/development/retrospectives/<release-tag>/`,
packed as `retrospectives/<release-tag>/README.md`) are a separate path: `pack` copies them verbatim from their canonical locations
whether or not git ignores them, so a gitignored record still travels — keep a
record you do not want shared out of those locations, not merely in
`.gitignore`.

The salvage case is the other way round, and it is the case `disembark` exists
for: a **dead or archived** repository whose uncommitted residue is often the
most valuable thing left. Reach that with an explicit flag on any of the three:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark probe <source-repo> --include-ignored --json
```

**Offer it; never assume it.** Widening the scan is the technical facilitator's
choice to make, not a default to infer from a repo looking abandoned. When a
probe comes back thin over a repo that plainly had work in it, say the scan
honoured `.gitignore`, and ask the technical facilitator, under a `Tech` chip
(while the facilitator is on auto, with the line `Only you: other-reserved, commands/disembark.md leaves widening to you` in the question),
whether to widen — do not re-run wide on your own judgement.

The wide scan declares itself: the report carries `included_ignored: true`
(`scope: WIDE` in the `--list` rendering, a warning in the summary), and, when the marker scan finds no
markers, its `searched` line says which scope it ran at. A default report says nothing, because the narrow scan is
what every reader already assumes. This flag reports the tree scan's scope only —
it does not track the record-family copy above, which runs the same either way.

## Coverage (aggregate probe reports)

Aggregate one or more saved probe reports into the cross-repo section×repo
coverage table — the experiment's evidence that the packer's section list holds
across a rich-record repo and a git-only one:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark coverage <report.json>... --json
```

Each positional argument is a probe report emitted with `probe --json`.

## Pack

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark pack <source-repo> <dest> --json
```

Summarise the JSON result for the user:

- `dest` — where the lifeboat was written, with the home directory as `~`.
- `files_written` / `bytes_written` — the size of the lifeboat.
- `manifest_sha256` — the pinned hash over every file (matches `<dest>/_provenance.json`).
- `voyage_appended` — whether the operator-level voyage ledger recorded the pack
  (`~/.abcd.noindex/voyage/<source-root-sha>/disembark/history.jsonl`); `voyage_note`
  explains a skip (e.g. a source with no root-commit SHA).
- `omissions` — what the design record holds and the lifeboat does not, each with
  its reason: declared rather than dropped. Relay them to the user.
- `removed` — what a `--replace` pack deleted that packing does not write, a
  folder ending in a slash. Name each to the user.
- `kept_aside` — present only when something in the old lifeboat arrived,
  changed or could not be removed while it was being replaced: the old folder is
  still there, at that path, holding it. Tell the user.
- `left_aside` — folders beside `<dest>` that an earlier pack moved aside and
  left there (`<dest>.abcd-prev-…`). The pack does not touch them. Tell the user.
- `left_aside_unseen` — present where the folder holding `<dest>` could not be
  listed, so such a folder would not be named. Tell the user.

## Packing over an earlier lifeboat

Packing replaces the whole folder. Over a lifeboat that holds only what a pack
writes, it goes on with no question, whether or not the source has changed since.

The steps that run after a pack write into the lifeboat what packing cannot make
again: the press release, the principles, the review and the graveyard lessons. A
pack over a lifeboat holding any of those, or any file or folder abcd did not
write there, is refused before anything is written (exit 2). The refusal names
each file or folder it would lose. Where the lifeboat's files no longer match its
manifest, abcd cannot tell an edited copy from an old one, so it names every file
the new pack would not write back unchanged. The `.DS_Store` file a macOS file
manager leaves behind never makes it ask.

It names every such file too over a lifeboat whose `source_root_sha` differs from
this source's: another repository, or a shallow clone of this one, which reports
the oldest commit it holds as the root. Where neither source has a root commit (a
folder with no git history), differing folder names count the same. A fork that
shares the root commit is not told apart from the repository it was forked from.

There are two ways on, and the choice is the user's: pack to another folder, or
remove what was named with `--replace`:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark pack <source-repo> <dest> --replace --json
```

**Never add `--replace` on your own.** Relay the list, and pass the flag only
when the user says those files may go (to the technical facilitator on auto,
with the line `Only you: delete, these files are written over`). It overrides this refusal and the one below,
and no other.

A pack stopped while it replaced a lifeboat can leave nothing at `<dest>` and the
old folder beside it. The next pack is then refused (exit 2) and names the folder
by the end of its name: renaming it to `<dest>` puts it back, and packing to
another folder leaves it as it is. `--replace` also goes on while nothing stands
at `<dest>`; never pass it after renaming the folder back, since over a lifeboat
it removes what that one holds.

## What the pack refuses

The **destination safety gate** protects real work. A pack refuses unless `<dest>`
is absent, an empty directory, or an existing lifeboat abcd produced (it carries a
parseable `_provenance.json`). It also refuses a symlinked destination, a
destination reached through a symlink at any level inside a checkout (a
committed link; outside every checkout the path is taken as given), one inside
a `.git/` directory, or one that overlaps the source tree. The lifeboat operand
of every later verb is proved the same way. And it **refuses on a
hard-fail secret** in the planned bytes — a secret is fixed at source, never
redacted into the artefact. In a source repository that armed gitleaks in
`.abcd/config/gitleaks.json`, gitleaks scans the planned bytes too, and an armed
gitleaks whose binary is not installed refuses the pack (exit 2), as it refuses
a launch. The refusal names each hard-fail match by file, line and kind, never
the matched text, and lists at most 50 of them with the total. A verbatim copy is
named by its source file; a match in text the pack composes is named by its
lifeboat path, and the message says where such text comes from. The source name
in `_provenance.json` and `coverage.*` is the checkout's folder name, so for a
match in it the message says to rename the folder or pack from a clone under
another name. The planned file
names are scanned too, and matched text is masked wherever a path is shown, the
plan's file list and omissions among them; where the scan did not run, names are
shown as they are. A line in a copy that lost abcd's
marker block is counted without the block, and the message says so.
Relay the refusal message so the user knows what to fix.

The later verbs that write a host payload into the lifeboat (`graveyard`,
`principles`, `press-release` and `review`) secret-scan the bytes they would
write before any write, and a hard-fail secret refuses the whole call (exit 2),
leaving the lifeboat as it was. A packed lifeboat carries no scanner settings
of its own, so abcd's built-in rules judge. `review` is handed the source
repository, so it also scans with that repository's settings, as `pack` does:
its own extra patterns and its gitleaks opt-in. It refuses what either scan
refuses, so nothing the source declares can clear a hit the built-in rules make.

## Graveyard interpretation (layer 3)

A packed lifeboat carries a **graveyard** of what the project tried and left
behind: `graveyard/archaeology.json` (deterministic git evidence — reverts,
unmerged branches, deleted paths, removed dependencies, wholesale rewrites) and
`graveyard/abandoned.json` (what the record itself declared dead — superseded
intents and ADRs, wontfix issues, rejected options). These are evidence only; no
interpretation.

To add interpreted lessons, run the `graveyard-interpreter` agent over those two
files, have it emit a lesson JSON document (each lesson **citing** the finding ids
it rests on), write that document to a file, then:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark graveyard <lifeboat-dir> --lessons-json <path>   # or - for stdin
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark graveyard <lifeboat-dir> --lessons-json <path> --dry-run   # check it; write nothing
```

**Practise before it counts.** `--dry-run` on `graveyard`, `principles`,
`press-release` and `review` runs every check the real run makes, the secret
scan included, and writes nothing into the lifeboat: it prints each file the
verb would write (its path inside the lifeboat, created or replaced, and its
size), each file it would remove, and the report the real run would give; a
refused payload gives the real run's refusal and exit 2. On the three
synthesis verbs it works with or without the payload flag, since the
deterministic mode writes too.
With `--json` the result carries the usual fields plus `"dry_run": true`,
`would_write` and `would_do`.

The verb is a **cite-or-be-dropped** gate. A lesson survives only if at least one
of its `evidence` refs resolves to a live finding id from layers 1/2; a lesson
that cites nothing (or only dead refs) is **dropped** — reported in the result,
never fatal. Surviving lessons are written to `graveyard/lessons.json`, sorted by
id. A lesson marked `confidence: "low"` is routed to
`graveyard/low-confidence/<id>.json` instead, kept apart from the confident set.
Re-ingesting **replaces** the prior interpretation: each run rewrites layer 3
from the current payload's survivors, so a lesson promoted low→high or dropped
from a later payload leaves nothing stale behind.

Report the result to the user: `written` (into `lessons.json`), `low_confidence`
(routed aside), and `dropped` (with the reason for each). The verb **exits 0 even
when every lesson was dropped** — an honest "nothing cited" is a valid outcome.
It exits non-zero only on a structural fault: the directory is not an abcd
lifeboat, its graveyard files are unreadable, the lesson payload is
unreadable, oversize, or malformed, or it carries a hard-fail secret. The lesson
files are a later, mutable interpretation and are **not** part of the
lifeboat's `manifest_sha256`.

## Principles (distilled from the record)

A packed lifeboat can carry **principles** — the load-bearing decisions the project
settled, each citing the record it rests on. Run the `principle-distiller` agent
(`agents/principle-distiller.md`) over the packed `docs/adrs/` and
`activity/issues/`, have it emit a principle JSON document (each principle
**citing** the record ids — `adr-N`, `itd-N`, `iss-N`, `dcn-N` — or the lifeboat paths it
distils from), write that document to a file, then:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark principles <lifeboat-dir> --principles-json <path>   # or - for stdin
```

Every principle carries three typed claims beside its evidence: `claim_type`
(`criterion`, `causal` or `context`), `reference` (what the principle is about)
and `comparison` (what was compared to produce it). A claim the record does not
settle is `null`; an entry missing one of the keys is dropped, and a `mechanism`
claim type is written back as `causal`. The payload is `schema_version` 2.

**Without the flag** the verb runs deterministic mode: it writes an evidence-only
`principles.json` composed straight from the packed ADRs' own stated decisions —
no agent, no interpretation, byte-identical across re-runs. Each principle's
`reference` is the ADR it came from, and its claim type and comparison are `null`,
because the fallback carries what it can establish and invents nothing.

With the flag it is a **cite-or-be-dropped** gate. A principle survives only if at
least one of its `evidence` refs resolves to a live record/finding id or a packed
lifeboat path; one that cites nothing resolvable is **dropped** — reported in the
result, never fatal. Surviving principles are written to `principles.json` (sorted
by id) and rendered to `principles.md`; a delegated ingest **fully replaces** the
prior file. Report `written` and each `dropped` (with its reason). The verb
**exits 0 even when every principle was dropped** — the file is written with an
empty list, an honest "nothing distilled". It exits non-zero only on a structural
fault (not an abcd lifeboat, or a payload that is unreadable, oversize,
malformed, or carries a hard-fail secret). `principles.json`/`.md` are a later,
mutable synthesis layer and are **not** part of the lifeboat's
`manifest_sha256`.

## Press release (the embark interview contract)

The lifeboat's **press release** is the one-paragraph "what this project is"
statement a future embark interview reads back. Run the `press-release-composer`
agent (`agents/press-release-composer.md`) over the packed `brief/`,
`rescue/spine.md`, and `principles.json`, have it emit a press-release JSON
document whose `evidence` cites those inputs, write it to a file, then:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark press-release <lifeboat-dir> --press-release-json <path>   # or - for stdin
```

**Without the flag** the verb composes deterministically from the packed brief
press-release section (falling back to the spine, then to a grounded-nothing
placeholder) and writes `press-release.json` + `.md`. Always written,
byte-identical across re-runs.

A press release is a **single document**, not a list, so the citation rule is
whole-document: its `evidence` must carry at least one ref resolving to `brief/**`,
`rescue/spine.md`, or `principles.json`. A delegated document that cites **nothing
resolvable is refused** — the verb exits non-zero and leaves the previously derived
press release untouched (there is no per-entry granularity to drop). Report the
result: `mode` and `evidence_refs`. It also exits non-zero on a structural fault
(not a lifeboat, or an unreadable/oversize/malformed payload, or one carrying a
hard-fail secret). The press-release files are a mutable synthesis layer and
are **not** part of `manifest_sha256`.

## Review (content fidelity + verdict)

The **review** assesses a packed lifeboat against the source repo it was mined from
and issues a registered verdict — `SHIP`, `NEEDS_WORK`, or `MAJOR_RETHINK` — with
findings that each cite a lifeboat file. Run the `lifeboat-reviewer` agent
(`agents/lifeboat-reviewer.md`) over the whole packed lifeboat versus the source,
have it emit a verdict JSON document (verdict + findings, each **citing** a packed
lifeboat path), write it to a file, then:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" disembark review <lifeboat-dir> <source-repo> --review-json <path>   # or - for stdin
```

The `<source-repo>` argument is **required**; the review reads none of its
content — the binary gates it as a real directory, and the secret scan above
reads only its scanner settings and git identity (and runs gitleaks where the
source opted in), so the review stays deterministic and safe even when the
source is gone. The binary always **stamps the attestation
fields itself** (source name, manifest hash, manifest-verified flag, coverage
summary) — they are never taken from the agent's payload.

**Without the flag** the verb computes a deterministic verdict from manifest
verification plus the packed coverage summary: a lifeboat whose bytes no longer
match its seal is `MAJOR_RETHINK`; one that cannot attest coverage, or whose blank
sections outnumber its grounded ones, is `NEEDS_WORK`; otherwise `SHIP`. A manifest
mismatch is a **verdict input, not a failure** — the review is still written and the
verb exits 0.

With the flag, the model's `verdict` is **membership-checked** (an out-of-enum
verdict is refused, exit non-zero) and its findings are **cite-or-be-dropped**
against the packed path set. The review lands at
`review/review-<manifest12>.json` + `.md`, named from the manifest hash (no
timestamp), so a deterministic run and a later delegated run write the **same**
file — a clean replacement, no stale twin. Report the `verdict`, `written`
findings, and each `dropped` (with its reason); the verb exits 0 even when every
finding was dropped. It exits non-zero only on a structural fault (not a lifeboat,
a `<source-repo>` that is not a real directory, or an unreadable/oversize/malformed
payload, or one carrying a hard-fail secret). The audit files are a mutable
synthesis layer and are **not** part of `manifest_sha256`.

**Model-tier routing.** Each delegated ingest (`graveyard`, and `principles`,
`press-release` and `review` given their payload flag) dispatches its agent, and
each resolves that agent's model tier before anything else runs: an invocation
override, over the repository's `.abcd/config/oracle-routing.json`, over the
machine's `~/.abcd.noindex/oracle-routing.json`, over abcd's bundled proposal (which
applies only once a table is accepted). The override is `--route
<agent>=<tier>[@<connection>][?k=v,...]`, naming the one agent this invocation
dispatches (a second `--route` is refused, not merged), with the tier one of
`local`, `economy`, `frontier` or `host-decides`; it governs this run alone.
There is no emit step here, so run the agent at the tier you mean to and pass
that route as `--route` to the ingest, which records it as an override. Without
its payload flag a synthesis verb runs its deterministic mode, dispatches no
agent, and refuses `--route`. The ingest's `--json` result carries a `route`
receipt (`tier_asked`, `connection_tried`, `connection_used`, `fallback_reason`,
`override`, `settings_sent`, `model_reported`, `provider_call`, null until a provider adapter answers the step, and
`unpinned`, the harness leg's list of the fields it could not pin, each with its reason, and null on a provider leg, whose `provider_call` carries its own) and its text a `route:` line;
relay it with the result. When no configured provider can serve the tier, one
stderr line says the step goes through the harness instead. A `--route` naming
an agent this invocation does not dispatch, a tier outside the set, a connection
this machine has not configured, or a routing table that cannot be read exits 2
before anything is written. With no table accepted and no `--route`, the step
asks for `host-decides` and nothing is printed.

**No lifeboat agent is sent to a provider.** The four agents read the packed
lifeboat's files, and abcd builds no request carrying them, so a person who
points one of them at a provider in `~/.abcd.noindex/config.json` finds its ingest
refused at exit 2, naming the setting to remove; `--route <agent>=host-decides`
keeps one run on the harness. Relay the refusal.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd disembark [flags]`
  - An example call is `abcd disembark`.
  - What usually follows:
    - `abcd disembark probe <repo>`, to see which brief sections a lifeboat could ground.
- `abcd disembark coverage <report.json>... [flags]`
  - An example call is `abcd disembark coverage probe-report.json`.
  - What usually follows:
    - `abcd disembark pack <repo> <dest>`, to pack a repository the table shows is ready.
- `abcd disembark graveyard <lifeboat-dir> --lessons-json <file|-> [--dry-run] [flags]`
  - Reads `--lessons-json`, the graveyard lessons, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark graveyard --input lessons-json` prints its shape.
  - An example call is `abcd disembark graveyard ../lifeboat --lessons-json lessons.json`.
  - What usually follows:
    - `abcd disembark principles <lifeboat-dir>`, to distil the lifeboat's principles.
- `abcd disembark pack <repo> <dest> [--replace] [flags]`
  - An example call is `abcd disembark pack . ../lifeboat`.
  - What usually follows:
    - `abcd disembark review <lifeboat-dir> <source-repo>`, to review the packed lifeboat against its source.
- `abcd disembark plan [repo] [flags]`
  - An example call is `abcd disembark plan .`.
  - What usually follows:
    - `abcd disembark pack <repo> <dest>`, to write the file set the plan showed.
- `abcd disembark press-release <lifeboat-dir> [--press-release-json <file|->] [--dry-run] [flags]`
  - Reads `--press-release-json`, the lifeboat press release, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark press-release --input press-release-json` prints its shape.
  - An example call is `abcd disembark press-release ../lifeboat`.
  - What usually follows:
    - `abcd embark probe <lifeboat-dir> <target-dir>`, to see what the lifeboat would write into a target.
- `abcd disembark principles <lifeboat-dir> [--principles-json <file|->] [--dry-run] [flags]`
  - Reads `--principles-json`, the lifeboat principles, at schema_version 2; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark principles --input principles-json` prints its shape.
  - An example call is `abcd disembark principles ../lifeboat`.
  - What usually follows:
    - `abcd disembark press-release <lifeboat-dir>`, to compose the lifeboat's press release.
- `abcd disembark probe [repo] [--list] [flags]`
  - An example call is `abcd disembark probe .`.
  - What usually follows:
    - `abcd disembark plan <repo>`, to see the file set a pack would write.
- `abcd disembark review <lifeboat-dir> <source-repo> [--review-json <file|->] [--dry-run] [flags]`
  - Reads `--review-json`, the lifeboat review verdict, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain disembark review --input review-json` prints its shape.
  - An example call is `abcd disembark review ../lifeboat .`.
  - What usually follows:
    - `abcd disembark graveyard <lifeboat-dir> --lessons-json <file>`, to validate the lifeboat's lessons.
<!-- /generated -->

**User input:** $ARGUMENTS
