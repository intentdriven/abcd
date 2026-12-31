---
name: history
description: "Keep session transcripts in the user-level store and read them back: Writes nothing bare, and redacts each one it stores; refuses an unknown sub-verb."
argument-hint: "list [--session <id>] | separation | show <session-id-or-filename> | staged [--all-repos | --root-sha <sha>] | drain | discard <file> --dry-run [--root-sha <sha>] | discard <file> --yes [--root-sha <sha>] | discard --pending <file> --dry-run | discard --pending <file> --yes | capture <transcript-file> | capture --session <id> --all [<path>...] | ingest --into <repo-root> [<path>...] | migrate | resweep [--dry-run | --apply] | reconstruct <session-id>"
block: agents
user-invocable: false
---

# `/abcd:history` — session-transcript store

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain history`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

The native session-transcript store at
`~/.abcd.noindex/transcripts/<root-sha>/records/`, keyed on this repo's root-commit SHA.
The store is **user-level and self-creating**: it belongs to the machine rather
than to any checkout, and the first verb to reach it makes it, so no install
step stands between a wired hook and a stored transcript. `list`, `show` and
`staged` **add nothing to the corpus**: they record no transcript and change no
stored record. They are not side-effect-free, because every verb reaches the store
through the one seam that creates it when it is absent and moves a legacy
corpus into it (below). `capture` and `drain` are the write paths, and both
redact on write — no live secret or absolute home path can survive into a
record. In a repository that armed gitleaks in `.abcd/config/gitleaks.json`,
gitleaks runs over the transcript beside the native scanner and what it finds
is masked too; a gitleaks run that fails refuses the capture. Armed with no
gitleaks binary installed, the transcript is still stored, masked by the native
scanner, and the JSON's `scan_gap` names the missing coverage with the install
step: relay it.

A repo whose transcripts should stay with the repo instead is an **opt-in
pull**, declared in the caller's own home — one absolute checkout path per line
in `~/.abcd.noindex/local-transcript-roots`. A declared checkout keeps its transcripts
at `<repo>/.abcd/.work.local/transcripts/<root-sha>/records/`, inside the
gitignored per-worktree local tier. The declaration is home-scoped so a checkout
can never assert where the machine's session record is kept; a declaration that
is not a regular file this uid owns, or that anyone can write, is ignored and
says so on stderr.

A corpus at the earlier `~/.abcd.noindex/history/<root-sha>/` location is moved into the
store the first time any verb resolves it, reported on stderr, and a
`transcripts.moved` tombstone is left at the old path naming the new one. **Both
leaves move**: the redacted records under `transcripts/`, and `staging/`, which
holds raw text that has not been through the redactor yet. Leaving staging
behind would strand unredacted transcripts at a path nothing reads any more.
Files move one at a time, so a concurrent peer doing the same thing is harmless
and the destination may be on another filesystem; a file that could not be
moved is left where it is and counted in the notice, and the tombstone is
withheld until nothing is left behind.

Capture of a live session is split between staging and redaction. SessionEnd
only **stages** the raw transcript, because redacting at exit costs roughly 0.7s
per MB and the host cancels a shutdown hook rather than wait, which silently
dropped every transcript past a couple of megabytes. It does not even look for
the repository: finding one is git, and the host gives a session-end hook 1.5
seconds in all, so it writes the transcript into one machine-level pending
directory keyed by session id, with the directory the session ran in beside it.
The next SessionStart files each pending transcript in its store, found from
the note the session left when it started or else from that directory, and
names any it cannot place, which stays pending rather than dropped until `discard --pending` removes it. A session that ran outside any repository is never placed, so its raw copy is deleted and the start says so. A finished sub-agent stages
the same way, its own transcript alongside the session's, with the lineage that
says which session and which agent produced it. The next SessionStart drains
staging into the store, taking session transcripts before sub-agent ones and
bounding the pass by bytes as well as count, so a pass that runs out of budget
stores the part that makes the rest legible. Staging is locked and keyed on
content per session and agent: a re-fired hook carrying identical bytes is a
no-op, one carrying different bytes replaces the staged copy, so each has one
staged copy and the newer snapshot wins. `staged` shows what has ended but is
not yet stored, and counts the transcripts still pending; `drain` files the pending ones and finishes the rest without waiting for another session.

A session whose end hook never ran (a killed terminal, a crash, an update
followed by a quit, a hook the host cancelled) is saved by a later start. Each
SessionStart in a repository with a commit leaves a marker under
`~/.abcd.noindex/transcripts/begun/`, holding the session id, the two paths and
the host processes the session is open under, and no transcript text. A
session-end that stages the transcript takes its own host out of the marker,
and the marker goes with the last one. The next SessionStart in any such
repository takes each marker whose hosts have all ended and stages that
transcript as the end hook would have, so it is filed, redacted and stored like
any other. A session open under any running host is left alone, whether it is
idle, resumed or another one beside this one; so is a transcript that changes
while it is read. A start that cannot note its host, or one outside a
repository with a commit, removes the marker an earlier start left for its own
session, since nothing could then tell that the run is over. Where it removed one, or tried to
write one and failed, it says on stderr that the transcript is not saved if its
end hook does not run; where it could not remove the earlier one, it says that
instead or as well. Otherwise it says nothing: a first start with no host
process, or outside a repository with a commit, leaves no marker and no message.

One line says how many sessions whose end had not been recorded were saved and
how many could not be. stderr names each one that could not, with the reason. A
session-end that staged the transcript but could not clear the marker leaves
nothing to count while the staged copy still waits; once that copy has been
filed, a later start counts the session as saved again, and nothing is stored
twice. A save that fails is tried again at later starts and given up after the
fifth failure; one that cannot ever succeed (the marker does not parse, the
transcript is over the size cap or is not a regular file) is given up at once.
A session given up is named once. `history capture` takes its transcript by
hand, with two exceptions: it has the same size cap, so abcd cannot store a
transcript over it, and it refuses a link, so it needs the regular file that
holds the transcript and `--session <id>`. A marker also goes when its
transcript is gone or empty, and when the person discards a staged or pending
transcript of that session; a discard that cannot remove the marker deletes
nothing and says so.

A start waits ten seconds for one transcript. One that does not answer (a volume
that has stopped responding) counts as a failed save, and that start begins no
further one. A marker that names a running session is left without waiting for
its lock; one whose lock another process holds, or that cannot be worked on for
any other reason, is named on stderr as such. Once one save has succeeded, the
start begins no further one after five seconds from abcd's start, and it stops
after five failures and unexamined markers; the rest wait. Only markers are
followed: the host's transcript folder is never searched, so a session that left
no marker is stored with `history capture`.

How long a staged file lives is bounded on four fronts, because for a while it
was not bounded at all: the drain ran only from a hook of the repository the
file belongs to, so a repository nobody opened again kept its raw transcripts
indefinitely. A small drain now also runs on **every prompt of a live session**,
so a session redacts its own sub-agent transcripts as it goes. It starts once
the prompt's root commit is known and runs beside the prompt's rules and
notices. It redacts in parts between transcript records and keeps each
finished part beside the staging lane. A part is whole records and has no
upper size, so one long record (a pasted file, an image) is one part. A
transcript it begins is finished at that prompt, part after part: a part after
the first starts until 110 seconds after abcd started, ten under the host's
120-second limit for the hook, and none starts after that; the next prompt
continues from the parts kept. The first part always runs, whatever its size
and whatever the time, so a transcript that cannot be split (not
line-delimited records, or any transcript where gitleaks is armed) is redacted
whole at the prompt that reaches it. A part, the first or a later one, that
runs past the host's limit ends the hook there without its output, as
redacting the transcript whole did; nothing of that part is kept, and at the
next prompt it is the first part. So the hook's output is delivered when the
part in progress at 110 seconds ends inside the ten seconds left. A transcript
whose drain would have ended before 110 seconds is stored at the same prompt
as when the drain redacted it whole; one whose drain would have ended in the
last ten seconds before the host's limit is stored at the next prompt; and one
that needs longer is finished over several prompts. Redacted whole, one that
outlasted the limit ended the hook and its output at every prompt and was
never finished. The session-start drain does the same, until
220 seconds after abcd started, twenty under that hook's 240, and a transcript
it would have finished in the last twenty seconds waits for the next prompt or
session start. Both bounds count from abcd's own start, while the host counts
from the hook's script, so each margin assumes the script started abcd well
inside it; a first run that downloads abcd is outside that assumption, and a
drain that then uses its whole bound can still lose the hook's output. Parts are reused only under the configuration that made them
(the binary, the home path and the scanner settings), so parts kept by a
session on another build or with other settings are redone, and the
transcript is still stored as one record; two builds draining in turn redo
each other's parts, so a transcript neither could finish within one prompt
waits for a session start that can, for `drain`, or for the builds to stop
alternating. When a part cannot be kept
(its folder refused or unwritable, the disk full), abcd cannot read its own
binary to name it, or gitleaks is armed, a later prompt could not continue
from that point, so the drain finishes that transcript in memory past the
bound and waits for the store's lock as long as a capture does, as it did
before parts; a hook that then outlasts the host's limit loses its output, as
it did then. It says once when a part could not be kept. The record is written once,
whole, and the staged copy stays until it is; `discard` removes a staged
file's kept parts with it. One stderr line says what was left, and `drain`
finishes it now. A staged file
older than **seven days** is reported OVERDUE and drained first — age buys
priority and nothing else, and no transcript is ever deleted or degraded for
being old. A **session start reports every repository in the store**, and
`staged --all-repos` is the read-only verb behind the same survey, so a pile in
a repository nobody is standing in is still visible. A transcript the
fail-closed scanner will never pass is **quarantined** rather than retried
forever, and `discard` is the only thing that removes it. A pile whose
repository's **checkout is gone** (its recorded path no longer exists) can never
be drained, because the drain needs that repository's own redaction settings:
the survey marks it orphaned, a session start names it with its size and the
commands that remove it, and `staged` and `discard` reach it by `--root-sha`
with no checkout to stand in.

## Bare — the store at a glance

`"${CLAUDE_PLUGIN_ROOT}/abcd" history` counts the transcripts stored for this
repository, and those not yet stored: awaiting redaction (cleared by
`abcd history drain`) or quarantined (listed by `abcd history staged`). It
creates no store and moves nothing, unlike the sub-verbs below. `--help` prints
the sub-verbs; `--json` prints the same help.

## List

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history list --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history list --session <session-id> --json
```

Summarise each record newest-first: `captured_at`, `session_id`, where the
transcript came from (`source_kind`, the route, and `source_tool`, the tool that
produced it), and the `redacted_secrets` / `redacted_home_paths` counts. An empty list means
no transcripts are stored for this repo yet.

A record produced by a **sub-agent** carries its lineage as well: `agent_id`,
`agent_type` (what kind of agent it was), `parent_agent_id`, `spawn_depth` and
`spawn_attribution`. All of them are absent on a main-thread record, which is how
one is recognised. Report `agent_type` whenever it is present and say the type is
unknown when an `agent_id` carries none — that record was captured with nothing
to attribute it, which is a fact about the capture rather than about the agent.

`--session <id>` lists **one session's whole set**: its main-thread record and
every sub-agent it spawned, at any depth, the main thread first because the
branches are only legible against the spine that spawned them. Reach for it
whenever the user asks what a session did, or what one of its agents did — a
sub-agent's record holds the full session id, so the session identifier alone is
enough and no filtering by hand is needed. An empty result names the session it
found nothing for, so a mistyped id never reads as a repo with no transcripts.

A text listing that shows any record ends with the session-separation line
described under Separation, computed over the whole store whatever the listing
selected; an empty listing, or a check that fails, prints no such line. The
JSON stays an array of records and carries no such line.

## Separation

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history separation --json
```

Report whether any retained transcript held both a reading and the ledger of
one run. Every reading bundle and every scribe context carries a per-run context
stamp naming its kind, its run and a digest of what it holds; capture records
the stamps a transcript carried as metadata, and this check reads that metadata
and never a body. It says one of three things, and say which to the user:

- **`violations`** non-empty: each names a record `file`, its `session_id` and
  the `run` whose reading stamp and scribe stamp it carries. The verb exits 1.
  That session held both halves of the wall, which is what the scribe verb and
  the reading verb exist to keep apart.
- **Held for what was seen**: no retained transcript carries two stamps of one
  run. Report the `runs` it saw and how many of the `transcripts` were
  `stamped`; it is a statement about those, not about every session that ever
  ran.
- **`unobserved`** true: the store holds no transcript, or none carrying a
  stamp. Report the `reason` and never call it clean. A host that assembles a
  session's context before anything is retained is outside this check's reach,
  and there the scribe definition's protocol remains the gate.

It writes no record of its own (like `list`, it can create a missing store or
move a legacy corpus into it); exits 0 unless a violation was found.

## Show

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history show <session-id-or-filename> --json
```

Fetch one record's metadata and its full redacted `body`, matched by record
filename, by an exact `agent_id`, or by session id — and a session id resolves to
its **main-thread** record, newest first, even when a sub-agent of it was
captured more recently. That is deliberate: a reader who names a session is
asking for its spine. Present the metadata and, if the user wants it, the body.

A sub-agent's record shows which agent produced it and what kind of agent that
was, and points at `history list --session <id>` for the rest of the set. To read
a whole session, take the set from `list --session` and show each record; to
render it as one artefact instead, use `reconstruct`.

## Staged

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history staged --json
```

List transcripts that ended but are not yet redacted into the store. Each entry
is one session, or one sub-agent of one, that ended with its capture incomplete
— the outcome the store alone cannot report, since an absent record otherwise
spans "never ended", "ended before the store existed" and "ended and lost"
alike. Report `session_id`, `staged_at` and `bytes`, plus `agent_id` and
`agent_type` on a sub-agent's entry. **Staged files hold UNREDACTED transcript
text** until drained, so say so whenever the list is non-empty. The text render
also carries a note when the host has fired a sub-agent stop without handing
over a transcript path: on such a host no sub-agent transcript can be captured
at all, so an empty sub-agent corpus is the host and not the sessions. It
carries a second note when transcripts, a session's or a sub-agent's, were
read but could not be staged, with how many, when, and the last one's reason:
those transcripts are not in the store, and the hook that lost them exited 0,
so this note is the only place the loss shows. It carries a third note when a
sub-agent's stop kept a line: how many were ever kept, and the newest fifty,
newest first, each with its time, the sub-agent's type and id, and what it
skipped (the conventions file, the rules command, or both), that it could not be
judged and why, or that its start hook failed, with what the guard did about its
writes. Under `--json` the notes go to
stderr, beside the array, so read stderr as well. Tell the user how many were lost and why. An entry
past the seven-day limit renders as OVERDUE; a quarantined transcript is listed
in its own block, and is not awaiting anything — nothing will retry it.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history staged --all-repos --json
```

Survey **every** repository in the store rather than this one, reporting each
one's `root_sha`, `name`, staged count and bytes, overdue count, and quarantined
count and bytes. This is the only form that can see the case that actually goes
wrong — a pile of raw transcripts in a repository nobody opens, which no
per-repository listing can reach. It resolves no root SHA, so it answers from
anywhere. Report the totals and the named repositories; the survey deliberately
carries no session ids or paths from another repository. An entry with
`orphaned: true` is a repository whose recorded checkout no longer exists: no
drain will ever redact its pile. Say so, and that if the checkout only moved,
opening a session in it drains it.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history staged --root-sha <sha> --json
```

List the pile of the repository with that root-commit SHA instead of this one,
with no checkout to stand in: the way to see an orphaned pile's files before
discarding them. A SHA whose store holds nothing staged or quarantined is
refused.

## Drain

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history drain --json
```

Redact every staged transcript and store it, then delete the raw copy. A
SessionStart drains a bounded number so it cannot stall the first prompt; this
verb runs the backlog to completion. A staged file is removed **only** once its
transcript is in the store: anything that fails to capture is reported in
`failed` and its raw copy is deliberately kept, because it is then the only copy
abcd holds. Exits non-zero when anything failed. `keep_fault`, when present,
names the first fault the drain met keeping a redacted part on disk (its folder
refused or unwritable, the disk full): the drain finished that transcript in
memory instead, so nothing was lost, but a drain the hooks stop could not
continue it later until the fault is fixed.

A failure reports whether it is `permanent`. A transient one — an unwritable
store path, a sidecar an operator can repair — stays staged and stays queued. A
`permanent` one is a transcript the fail-closed scanner refuses over its own
bytes, so every future drain would reach the same answer; it is moved to
`quarantine/` (reported as `quarantined` with its `quarantine_path`) and nothing
retries it. Say which kind a failure is: they ask for different actions.

## Discard

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard <staged-filename> --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard <staged-filename> --yes --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard <staged-filename> --root-sha <sha> --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard <staged-filename> --yes --root-sha <sha> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard --pending <file> --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history discard --pending <file> --yes --json
```

**The dry run comes first, every time.** `--dry-run` makes every check the
discard makes, refusing as it would, and names each path it would delete —
the transcript, its sidecar and quarantine note, the parts a drain kept of
it, and the session's start marker — with `"dry_run": true` and `would_write` (each path with `action: delete`
and its size) and `real_run` (the confirmed command it admits, the file named
by a placeholder, and the instant `before` which it must run) in the JSON, and
deletes nothing. It needs no `--yes`. The real
run plans again, then refuses with `dry-run/required` (exit 2, nothing
deleted) unless a dry run of the same call ran within the last 30 minutes over
the same files: `--yes` and `--json` are not part of the call, every other
flag is. The dry run's receipt is kept in the checkout's local tier
(`.abcd/.work.local/dry-runs/`) and keyed on its HEAD too; a discard by
`--root-sha` or `--pending` acts on no checkout, so its receipt is kept in
abcd's home (`~/.abcd.noindex/dry-runs/`) and keyed on the files alone. A real
run consumes its receipt.

Permanently delete ONE staged or quarantined raw transcript, named by its bare
filename, together with its sidecar and quarantine note. This is the only path
in abcd that destroys a transcript nothing has stored, and it is irreversible.
It exists because a quarantined transcript will never be redacted and never
leaves on its own; without a sanctioned removal an operator would reach for `rm`
in a directory whose neighbouring files they have no reason to know about.

`--root-sha` discards from the repository with that root-commit SHA rather
than the one the working directory belongs to, so a pile whose checkout was
deleted, which nothing else can ever clear, still has a way out. It is the same
one-file act under the same `--yes`; take the file names from `history staged
--root-sha <sha>`.

`--pending` discards a transcript SessionEnd left pending that no
SessionStart could file in any store (a start or `drain` names each one it
cannot place); without it the name is looked for among this repository's staged and
quarantined transcripts. A pending transcript belongs to no repository, so
`--root-sha` cannot go with `--pending`.

**Never run this on the user's behalf.** Run `history staged` first, show the
user what the file is, and let them say the word (to the technical facilitator
on auto, with the line `Only you: delete, the transcript is gone for good`); the verb refuses without
`--yes` for the same reason. Never guess a filename.

## Capture

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history capture <transcript-file> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history capture --session <id> - < transcript.txt
```

Read a raw transcript from a file argument (or stdin with `-`), redact it
through the scanner in a two-stage fail-closed pass, and store the record. The
session id defaults to the transcript's file name without its extension
(`0123abcd-session.jsonl` is stored as session `0123abcd-session`); reading from stdin requires
`--session`. Two separate labels say where the transcript came from. `--kind`
names the route: `native` (the default) is abcd's own capture of the transcript
the host harness wrote, and `import` is a transcript another tool exported.
`--tool` names the tool that produced it, as a lowercase slug: a native capture
that names none records `host`, and an import must name its tool, which is
never `host`. A route word is never accepted as a tool, nor a tool as the route.
A record stored before the two labels were split carries `source_kind` alone and
reads under both: `native` as `native` from `host`, and `specstory-import` as
`import` from `specstory`. The fused `specstory-import` names its tool already, so
`--kind specstory-import` with a `--tool` naming a different tool is refused; name
the two labels separately (`--kind import --tool <tool>`). The write is idempotent on the source's content hash: an
identical transcript already stored under the same session and labels is a no-op. If any hard-fail secret or the
caller's own home path survives redaction, capture refuses to write.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history capture --session <id> --all [<path>...] --json
```

`--all` captures a whole session in one call: the main thread and every
sub-agent transcript it spawned, into this repository's store. It is the
write-side twin of `list --session`, and it is how a run captures its own
transcripts without listing the host's files by hand. `--session` is required
with it. The transcripts are found by what their lines say, never by where a
host keeps them: the sources are the paths given, or the `ingest_roots`
declared in `.abcd/config/history.json`, walked exactly as `ingest` walks them,
and only the files whose lines name that one session are stored. Placement is
`ingest`'s too, so a transcript of the session that another repository owns is
reported as skipped, not stored here. The report has `ingest`'s four
populations — `captured`, `skipped`, `orphans` and `failed` — and a session
found nowhere under the paths says so.

## Ingest

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history ingest --into <repo-root> <path>... --json
```

Bring transcripts that are already on disk, and were never captured, into a
store. **The destination repository is an operand, never the working
directory**: `--into` is required and has no default, and the text report leads
with the repository it wrote into; the JSON carries only the four populations,
so state the destination from `--into`. That is the whole point of the verb's shape — a transcript must be
redacted under the configuration of the repository it is stored in, and an
operator recovering a backlog is not standing in that repository. Never present
the destination as an incidental.

Sources are the paths given, or the `ingest_roots` declared in
`.abcd/config/history.json`; nothing assumes where any host keeps its files. The
owning repository is resolved from the `cwd` recorded **inside** the transcript
lines, per session before per file, so a sub-agent whose isolated worktree is
gone is placed by the session that spawned it. Report all four populations:
`captured`, `skipped` (with its reason and, where one was resolved, the owning
root SHA), `orphans`, and `failed`.

An **orphan** — a transcript whose repository is not on this machine — is
ignored and reported, never guessed at; its recorded `cwd` is shown
home-relative, or by its directory name when it sits outside HOME, as is the
destination the text report leads with. It is stored only when this repository
claims its project name, through `adopt_projects` in the configuration or
`--adopt` for one run, and an adopted record carries `adopted_project` so the
adoption is on the artefact. When the configuration sets `on_orphan` to
`prompt`, the command asks before adopting anything. Ingesting the same material
twice adds nothing.

## Migrate

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history migrate --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history migrate --apply
```

Repair the records written before the store had lineage fields, whose
`session_id` is a composite of a truncated parent session and an agent id. The
full session id is recovered from the record's **own body**, and a body that
does not confirm the stored prefix leaves the record untouched and is reported.

**It reports by default and writes records only under `--apply`** — the store
holds the only copy of these records, so present the report and let the user ask
for the write. Re-running it is a no-op. `--sidecar-root` (or the declared
`ingest_roots`) says where to look for the host's per-agent metadata; where it
answers, the record gains its agent type, spawn depth, spawning tool call and
parent agent, and where it does not, the record says its lineage is unknown
rather than looking like a main-thread record.

## Resweep

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history resweep --dry-run --json
"${CLAUDE_PLUGIN_ROOT}/abcd" history resweep --apply
```

Re-mask the home path in local records written before the current masking,
the way the redacting writers mask it today: the home in every spelling they
read (as the environment writes it, cleaned, through a symlink, in either
Unicode normal form, and JSON-escaped) becomes `~`, and a `/Users/<name>` or
`/home/<name>` folder for the account becomes `/Users/[redacted-user]` or
`/home/[redacted-user]`. It
reads the stores whose writers mask the home at write time and that hold no
digest of their own bytes: the transcript records in
`~/.abcd.noindex/transcripts/`, any left at the earlier
`~/.abcd.noindex/history/<root-sha>/transcripts/`, and this checkout's
`.abcd/.work.local/transcripts/` when the checkout is declared in
`~/.abcd.noindex/local-transcript-roots`, the declaration the store itself
reads; the findings list in
`~/.abcd.noindex/findings/`; the private idea verdicts in
`~/.abcd.noindex/ideas/`; and the memory notes in
`~/.abcd.noindex/memory.json`. Raw staging, the worktree notes archive (each
file's digest is in its manifest), the launch ledger (its writer keeps the
repository's path whole) and every committed record are left alone.

**It is a practice run by default and with `--dry-run`**: it lists each file it
would rewrite with how many spans it would mask, and changes nothing. Run that
first and show the person the list; `--apply` rewrites those files, each
atomically and keeping its permissions, under the lock that store's own
writer takes, and skips one that changed since it was read. A second `--apply` finds nothing. A file git tracks is listed and never
rewritten. A symlink, a store
reached through one included, is listed and never followed; a file that is not
text (not UTF-8, or holding a NUL byte) is listed and left as it is. Files are
named by their path inside the store and the home as `~`, so the output can be
pasted anywhere.

## Reconstruct

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" history reconstruct <session-id> --out <dir>
"${CLAUDE_PLUGIN_ROOT}/abcd" history reconstruct <session-id> --mode spine --out -
```

Render one whole session — the main thread and every sub-agent transcript stored
for it — as **one self-contained Markdown artefact** plus **one machine-readable
telemetry file**, `<session>.md` and `<session>.telemetry.json`, written into
`--out` (default the working directory) or to stdout with `--out -`. The
artefact is meant to be handed to an agent as context and read with the store
and the host's files gone, so it names its records by basename and carries no
path.

**The main thread stays contiguous.** Each sub-agent is marked twice in the
thread that spawned it — where it was launched and where its result came back —
and its own transcript is appended as its own section. Never describe a
sub-agent's findings as available to the turns between those two markers: for an
asynchronous agent they are many turns apart, and every turn in between ran
without its result. The **Agent timeline** table at the head of the artefact is
the only statement the document makes about time; agents whose spans overlap ran
concurrently.

`--mode spine` keeps the main thread whole and reduces each sub-agent to its
opening instruction and its closing turn — the form to reach for when the full
artefact would not fit the context it is being read into.
`--max-block-bytes` caps one rendered tool input or result; what it removes is
marked where it happens and counted in the telemetry.

`--out` defaults to the working directory. It must already exist, and it is
refused when it is reached through a symlink at any level inside a checkout
(a committed link would carry both files elsewhere). In a repo that follows abcd's
three-tier layout, write into `.abcd/.work.local/scratch/` rather than the repo
root — a reconstruction is a derived artefact, and the root is not where derived
artefacts belong.

The telemetry file reports the session's span, turn counts, token usage, a
tool-call count per tool, the models and agent types seen, and a per-agent
breakdown of all of it. Two fields deserve reading together: `api_responses` is
the number of distinct responses counted and `usage_lines_seen` is the number of
transcript lines that carried a usage object. They differ because the host
writes one line per content block and repeats the same usage on every line of a
response — summing lines overstates a session's tokens by a factor that varies
per session. **Always report the token total as it comes out of this file; never
recompute one by summing transcript lines.**

Report the `completeness` block whenever it is not empty. It says what is
missing: a session whose main-thread record was never stored, sub-agents nothing
could place, records found and not used, and truncated captures. A measure that
cannot say what it was missing must not be compared across runs.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain history` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd history [flags]`
  - An example call is `abcd history`.
  - What usually follows:
    - `abcd history drain`, to redact and store every transcript staged for this repository.
    - `abcd history list`, to list the stored transcripts.
- `abcd history capture [<transcript-file> | - | --session <id> --all <path>...] [flags]`
  - An example call is `abcd history capture 0123abcd-session.jsonl`.
  - What usually follows:
    - `abcd history list`, to see the stored transcript among the others.
- `abcd history discard <staged-filename> --yes [--dry-run] [flags]`
  - An example call is `abcd history discard 0123abcd-session.raw --yes --dry-run`.
  - What usually follows:
    - `abcd history staged`, to see the transcripts still staged.
- `abcd history drain [flags]`
  - An example call is `abcd history drain`.
  - What usually follows:
    - `abcd history list`, to see the transcripts it stored.
- `abcd history ingest [<path>...] [flags]`
  - An example call is `abcd history ingest --into .`.
  - What usually follows:
    - `abcd history list`, to see the transcripts it stored.
- `abcd history list [flags]`
  - An example call is `abcd history list`.
  - What usually follows:
    - `abcd history show <session-id>`, to read one stored transcript.
- `abcd history migrate [flags]`
  - An example call is `abcd history migrate`.
  - What usually follows:
    - `abcd history list`, to see the repaired records.
- `abcd history reconstruct <session-id> [flags]`
  - An example call is `abcd history reconstruct 0123abcd-session`.
  - Nothing usually follows: the artefact and its telemetry are written for reading; nothing usually follows.
- `abcd history resweep [--dry-run | --apply] [flags]`
  - An example call is `abcd history resweep --dry-run`.
  - What usually follows:
    - `abcd history resweep --apply`, after a practice run the person has seen, to rewrite what it listed.
- `abcd history separation [flags]`
  - An example call is `abcd history separation`.
  - Nothing usually follows: the report answers the question asked; nothing usually follows.
- `abcd history show <session-id-or-filename> [flags]`
  - An example call is `abcd history show 0123abcd-session`.
  - What usually follows:
    - `abcd history reconstruct <session-id>`, to render the session with its sub-agents as one artefact.
- `abcd history staged [flags]`
  - An example call is `abcd history staged`.
  - What usually follows:
    - `abcd history drain`, to redact and store what is staged.
    - `abcd history discard <staged-filename> --dry-run`, to see what discarding a staged transcript deletes.
    - `abcd history discard <staged-filename> --yes`, only when the person says yes after that dry run, to delete a staged transcript for good.
<!-- /generated -->

**User input:** $ARGUMENTS
