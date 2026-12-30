# `/abcd:history` — Session-Transcript Store

Keep the sessions that produced your work, without keeping the secrets in them.
Every transcript that reaches the store has been redacted on write, so what
accrues is a durable, searchable account of how a repo was built that is safe
to keep, safe to read back, and safe to feed a later distiller. Capture is
automatic: the session's end stages the transcript, the next session's start
files it away. A repository that armed gitleaks (`.abcd/config/gitleaks.json`)
has gitleaks' findings masked too; armed with no binary installed, the
transcript is stored on the native scanner and the capture's `scan_gap` names
what is missing ([dependencies](../02-constraints/02-dependencies.md)).

The store is **user-level** and lives outside every repo at
`~/.abcd.noindex/transcripts/<root-sha>/records/`, keyed on the repo's root-commit SHA.
ahoy's registry stays under `~/.abcd.noindex/history/` and holds no transcripts.
The store is private to the account: each level it creates is `0o700`, and each
record is written `0o600`, including a record a migration rewrites or a legacy
record it moves in. An ancestor level that already exists keeps its mode; the
`records/` leaf is closed to its owner on every resolve, so a leaf an earlier
layout created wider loses its group and other bits, and a leaf another account
owns is refused and left untouched (iss-2609291610432030).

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
| `capture` | — | shipped |
| `discard` | — | shipped |
| `drain` | — | shipped |
| `ingest` | — | shipped |
| `list` | — | shipped |
| `migrate` | — | shipped |
| `resweep` | — | shipped |
| `reconstruct` | — | shipped |
| `separation` | audit | shipped |
| `show` | — | shipped |
| `staged` | — | shipped |


- **Listing** shows what is stored for this repo, newest first, each record
  reporting when it was captured, its session id, where it came from (the
  route and the tool), and how many
  secrets and home paths were redacted out of it. An empty list means nothing is
  stored yet.
- **Showing** prints one record's metadata and its full **redacted** body,
  matched by record filename, by an exact agent id, or by session id, which
  resolves to the session's main-thread record (newest first) even when a
  sub-agent of it was captured later.
- **Capturing** redacts and stores a raw transcript read from a file or stdin.
  It is fail-closed on redaction and idempotent on the content hash, session
  id and source labels together, so re-capturing identical content under the
  same session and labels is a no-op while the same content under a different session id writes a
  new record and a second session is never mis-attributed to the first.
  The caller names the session the record belongs to: it defaults to the
  transcript's file name without its extension, and it is required when the transcript arrives on
  standard input, where there is no filename to read it from. The caller also
  says where the transcript came from, as two separate labels (the product
  thinker's ruling J13, 2026-09-29): the **route** it reached the store by, a
  session abcd captured itself (`native`, the default) or an import of another
  tool's export (`import`), and the **tool** that produced it, a lowercase name
  that defaults to `host` on a native capture and that an import must supply.
  The route is a closed set and the tool never takes a route's name, so neither
  label can stand in for the other, and an import never names the host. The
  tool label passes the redaction scan with the transcript, and a label the scan
  would change refuses the capture. A record stored before the split carries
  the route alone and reads under both labels, derived without rewriting it:
  `native` from `host`, and the fused `specstory-import` as an import from
  `specstory`. The fused value names its tool already, so a capture that pairs
  it with a different tool is refused, naming both and the two-label spelling,
  and a stored record that pairs them is not read; the same tool named twice
  is accepted.
  Asked for a whole session instead, capture stores the named session's main
  thread and every sub-agent transcript it spawned in one call — the write-side
  twin of listing a session — finding them under the paths given, or the
  declared `ingest_roots`, by the session their lines name, and placing them
  exactly as ingesting does, so a transcript another repository owns is
  reported rather than stored here. It needs the session named; nothing infers
  the running one.
- **The staged listing** names transcripts that ended but are not yet redacted into the
  store. A non-empty list means unredacted transcript text is on disk. It
  answers for this repository, or for the one repository named by its
  root-commit SHA, which reaches a pile whose checkout is gone; across every
  repository in the store it gives counts and sizes per repository instead of
  per-transcript names.
- **Discarding** deletes one staged or quarantined raw transcript for good,
  named by its bare filename, with its sidecar and quarantine note. It refuses
  without an explicit confirmation, and it too takes a repository named by its
  root-commit SHA, so a pile whose checkout is gone still has a way out.
- **Draining** redacts and stores every staged transcript, then deletes the raw
  copy. It exits non-zero when anything failed, and this verb runs the backlog to
  completion where the session-start hook drains a bounded number.
- **The separation check** reports whether any retained transcript held both a
  reading and the ledger of one run, which brief invariant 15 forbids. Every
  reading bundle and every scribe context carries a per-run context stamp; capture
  records the stamps a transcript carried as metadata, and the check reads that
  metadata and never a body. It names a transcript carrying the reading stamp and
  the scribe stamp of one run and exits non-zero; otherwise it says the property
  held for the runs it saw, or that it is unobserved when no retained transcript
  carries a stamp, and never that it is clean
  ([adr-2609021016275803](../../decisions/adrs/2609021016275803-no-session-holds-both-a-reading-and-the.md)).
  A listing's text render that shows any record ends with the same one line.

- **Ingesting** — redact and store transcripts that are already on disk, at the
  paths given, and were never captured. The **destination repository is an
  operand, never the working directory**: naming it is REQUIRED and it
  has no default, and the run prints which repository it wrote into, so a
  repository's own redaction configuration governs its own transcripts and can
  never be applied to another's. Naming `.` is a fine answer; an unasked
  question is not. Sources are the paths given, or the `ingest_roots` declared in
  `.abcd/config/history.json`; no vendor directory is ever assumed. The owning
  repository is resolved from the `cwd` recorded inside the transcript lines,
  **per session before per file** — a sub-agent handed a worktree that no longer
  exists is placed by the session that spawned it — and the harness's project
  directory name is never decoded, because that name is not reversible to a
  path. A transcript owned elsewhere is skipped and its owner named by root SHA;
  one recorded in two repositories is skipped rather than split. A transcript
  whose repository is not on this machine is an **orphan: ignored, reported,
  never guessed** (its recorded directory, like the destination, is shown
  home-relative or by its directory name outside HOME, iss-2609281329007423), and adopted only when this repository claims its project name
  in `adopt_projects` or on the command line; an adopted record carries
  `adopted_project`. Setting `on_orphan` to `prompt` makes the CLI ask —
  core never prompts. Ingesting the same material twice adds nothing.
- **Migrating** — repair the records filed under the pre-lineage
  composite session id (`<truncated-parent>--agent-<agent>`). The full parent
  session id is recovered from the record's **own body**, which still carries it
  on every transcript line, and the stored prefix is only the check: a body that
  disagrees leaves the record untouched and is reported. `source_sha256` and the
  filename are not touched, so a migrated record still dedups and every path a
  reader holds still resolves. A record it rewrites is stamped with both source
  labels, the route and the tool, in the form a capture writes. It **reports by default and writes only when told
  to apply**, because the store holds the only copy of these records, and a
  second run is a no-op. A sidecar root (or the declared `ingest_roots`) names
  where the harness's per-agent metadata is searched for, by filename; where it
  answers, the record gains the agent type, spawn depth, spawning tool call and
  parent agent, and where it does not the record says its lineage is unknown
  through `spawn_attribution`.

- **Re-sweeping** — re-mask the home path in local records written before
  the current masking, with the two deterministic sweeps every redacting
  writer runs after its pattern pass: the home in every spelling becomes `~`,
  and an account's `/Users/<name>` or `/home/<name>` folder the
  `[redacted-user]` placeholder. It reads the stores abcd owns whose writers
  mask the home at write time and that keep no digest of their own bytes: the
  transcript records (the user-level store, records left at the earlier
  location, and the checkout's local tier, read only when the checkout passes
  the same `local-transcript-roots` declaration the store's writer reads), the
  findings list, the private
  idea verdicts and the memory notes' machine layer. Raw staging is not a
  record and is redacted when it is drained; the worktree notes archive keeps
  each file's digest in its manifest, so a rewrite would break it; the launch
  ledger's writer masks the home in an entry's reason but keeps the
  repository's path whole by design; and a committed record is git's. A transcript record's
  `source_sha256` is the raw source's digest, not the stored body's, so a
  re-masked record still dedups. It **reports by default**, as a practice
  run that can also be asked for by name: each file it would rewrite, with how
  many spans it would mask, and nothing changed. Told to apply, it rewrites
  each atomically with its own mode, holding the lock that store's writer
  takes across a re-read, a comparison and the rename, and skips one that
  changed since it was read: the lock beside a transcript lane's records, a
  findings root's lock, and the flock the memory notes' writer takes on abcd's
  home folder. The records at the earlier transcript location and the idea
  verdicts have no writer that takes a lock (the one is only moved off, the
  other created once and never rewritten). A second run is a no-op.
  Each store is opened as one directory through the home-scope walk, which
  refuses a symlinked level, and everything inside is reached through that
  directory alone; a symlink inside is listed and not followed, a file git
  tracks is listed and never rewritten, and a file
  that is not UTF-8 or holds a NUL byte is listed and kept. The report names
  a file by its path inside its store and the home as `~`.

- **Reconstructing** — render one session, named by its id, as **one
  self-contained artefact** (`<session>.md`) and **one telemetry file**
  (`<session>.telemetry.json`), written into an output directory (default the working
  directory) or to stdout. The directory must already exist, and it is refused
  when it is reached through a symlink at any level inside a checkout; outside
  every checkout the levels above the last are the operator's own, and a
  symlinked parent is followed. The last component must itself be a real
  directory wherever it is: a symlink there is refused outside a checkout too,
  as not an existing directory. The artefact is Markdown because its
  consumer is a model being handed the session as context; it names its records
  by basename and carries no store path, so it reads with the store gone.

  **The main thread stays contiguous and the sub-agent sections are appended**,
  each marked twice in the thread that spawned it — spawned here, joined here —
  with an agent timeline table at the head carrying every agent's spawn turn,
  span and join turn. The spec asked for the sections to be nested at their
  spawn points; the corpus refuted it. The agents whose id a spawning transcript
  records are the ASYNCHRONOUS ones, and for those the spawn and the join are
  many turns apart, so nesting puts a delegate's conclusions in front of
  main-thread turns that ran before those conclusions existed. Concurrency is
  read off the table; section order asserts nothing about time. An agent nothing
  could place goes under **Unattributed sub-agents**, last and labelled.
  The spine mode keeps the thread whole and reduces each delegate to its
  instruction and its conclusion, for when the full artefact will not fit the
  context it is read into; a block-size cap limits one rendered tool input or
  result, marked where it happens and counted in the telemetry.

  The telemetry file carries the span, turn counts, token usage, a per-tool
  call count, the models and agent types seen, and the same breakdown per agent.
  **Tokens are counted once per distinct response id, never once per transcript
  line**: the host writes one line per content block and repeats the response's
  usage on every one of them, which inflates a naive sum by a factor that varies
  per session — 2.44x on one stored transcript, 5.28x across ten
  (iss-2609090723027424). `api_responses` and `usage_lines_seen` are both
  reported so a consumer can see that the de-duplication happened. A
  `completeness` block says what is missing — an absent main thread, agents
  nothing could place, records found and not used, truncated captures — because
  a derived measure that cannot state its own gaps must not be compared across
  runs.

Bare `abcd history` renders the store and writes nothing: the transcripts
stored, and those not yet stored, awaiting redaction or quarantined, each under
the command that clears it. It is the one reader that does not go through the
resolve seam below, because that seam creates the store; it reads the same
places without creating or moving anything. The global JSON form emits
machine-readable output for every sub-verb.

Listing, showing and the staged listing **add nothing to the corpus**: they record no
transcript and change no stored record. They are not side-effect-free, and the
distinction is worth holding. Every history verb that names a repository
reaches the store through one resolve seam, and that seam creates the store
chain when it is absent and moves a corpus left at the legacy location into it.
So a listing on a fresh machine leaves the whole default chain behind it, and a
staged listing on a machine carrying a legacy corpus leaves that corpus moved
and a tombstone at the old path. Two forms name no repository and skip the
seam: the all-repositories form of the staged listing, and the discard of a
transcript still in the machine-level pending directory. Both create nothing
and move nothing: on a fresh machine each leaves the home directory as it found
it.

## A session whose end hook never ran

The end hook is not certain to run, and the start hook is. So each session start
in a repository with a root commit leaves a marker keyed by session id, naming
the transcript and the host processes the session is open under, in a
machine-level folder of the user-level store. A session-end that stages the
transcript takes its own host out, and the marker goes with the last one. A
session has ended only when every host noted for it is gone. A later start
stages the transcript of every such session through the same pending lane the
end hook writes, so placement and redaction are unchanged, and says in one line
how many it saved and how many it could not, naming on stderr each it could not
(iss-2608210934566224). A save that keeps failing is given up after a bounded
number of tries, so one session cannot hold back the rest or stay for ever.
Discarding a session's staged or pending transcript removes its marker first. It
redacts nothing itself. It follows markers only and never searches the host's
transcript folder, so a lost marker costs one session and can import no backlog.

## Why capture is split across two hooks

The session-end hook entrypoint only **stages** the raw transcript, into a machine-level pending directory rather than beside the records.
Redaction is not free, and the host cancels a shutdown hook rather than wait for
it, so redacting at exit silently dropped every transcript past a couple of
megabytes: the long, dense sessions most worth keeping
(iss-2608230817034768). It runs no git either (iss-2610241519088123): the host
gives a session-end hook 1.5 seconds in all, a timeout a plugin sets does not
raise it, and on a loaded machine the binary's start and the git calls that
found the repository outlasted that, so the hook was cancelled before it staged
anything. It writes the raw transcript into one machine-level pending directory
under the user-level store, keyed by session id, with the payload's working
directory and transcript path beside it. The session-start entrypoint files
each pending transcript in its store's staging lane before it drains, finding
the store from the note the session wrote when it started, or else from the
recorded working directory, and names any transcript it cannot place, which
stays pending and unredacted until a later start can place it or an operator
discards it. A session no store noted, whose directory git says is in
no repository, can never be placed: its raw copy is deleted and the start says
so once, as the hook once captured nothing for it. The subagent-stop entrypoint stages on the same terms when a
sub-agent finishes, writing that agent's own transcript with the lineage that
says which session and which agent produced it — and its exit code matters in a
way `session-end`'s does not, because `SubagentStop` is a BLOCKING event, so
every failure path in the entrypoint is a diagnostic and an exit 0. Before it
stages, it judges the transcript it has read and keeps at most one line for the
sub-agent ("A stopping sub-agent's line" below). The session-start entrypoint
drains staging into the store through the same fail-closed capture path, where
there is a real time budget; it takes main-thread transcripts before sub-agent
ones and bounds the pass by bytes as well as count, so a truncated pass stores
the part that makes the rest legible. It finishes each entry it begins, part
after part, and starts no part and no entry once 220 seconds have passed since
the binary started, twenty under the host's 240-second limit for that hook, so
a backlog it could clear before that point is cleared at that start, and one
entry it would have finished in the last twenty seconds waits for the next
prompt or session start. A part has no upper size and an entry's first part
runs whatever the time, so a part that runs past the host's limit ends the
hook there without its output, as redacting the transcript whole did; the
hook's output is delivered when the part in progress at 220 seconds ends
inside the twenty seconds left. Whatever the budget leaves is reported
rather than dropped, because a repo with a dozen missed sessions must not stall
the user's first prompt.

Both staging entrypoints exit 0 on every path, so their exit code cannot say
whether a transcript was kept, and their error-stream line is prose rather than
a contract. The shell wrappers the host registers for the two events,
`hooks/session-end.sh` and `hooks/subagent-stop.sh`, hand over to the
entrypoint when a binary resolves, and themselves exit 1 when none does: no
plugin binary and no vouched-for one on the search path, or a legacy `~/.abcd`
standing with no plugin binary in the plugin root. With no plugin root set at
all, each exits 0 at once and runs nothing. A programmatic caller asks for the machine-readable form, and each
entrypoint then writes exactly one result line to its output stream on every
path: whether the transcript was captured, how (newly staged, re-staged over
older bytes, or already staged), which session and sub-agent it belongs to, and
why nothing was captured when nothing was. The exit code stays 0, and without
that request the output stream stays empty, the shape the host invokes.

Session start is also the one moment abcd can tell a user about install trouble
before they act on it, so the same hook carries a short notice channel: a
transcript backlog or a drain that failed, a plugin binary out of step with the
surface it was installed from, a binary built behind the checkout it was built
from, and a repo last set up under a different version. The delivery is
deliberate. The session-start entrypoint always exits successfully, because a
notice is not a failure and a failing session-start hook shows the user an
empty error banner with the text thrown away. The shell wrapper the host
registers, `hooks/session-start.sh`, does not: it exits 2 when a legacy
`~/.abcd` stands with no plugin binary in the plugin root, or when no plugin
binary is installed and `hooks/bootstrap.sh` did not fail, and it passes on a
non-zero exit from the entrypoints it runs, or from `hooks/bootstrap.sh` when
no plugin binary is installed. When `hooks/bootstrap.sh` fails but a plugin
binary is already installed, the entrypoints run on it, and the wrapper exits
with their status and names the bootstrap's failure in a notice on the error
stream (iss-2610161125115941). The
notices themselves go to the error stream, where a person reads them. What the hook prints on its output stream is one fixed
sentence and a count, pointing at the verbs that hold the detail: whatever a
session-start hook prints there is folded into the session's own context, and
these notices quote values read off tracked files, which a pull request or a
fork can write.

Staging is the one place abcd holds unredacted transcript text on purpose: mode
`0o700`, files `0o600`. How long a staged file lives is a question the store
answered wrongly for its first weeks — the code claimed "only until the next
session starts", and the drain ran from a hook of the repository the file
belongs to, so a repository nobody opened again kept its raw transcripts for as
long as the disk lasted (iss-2609090722466403). Four such files, thirteen
megabytes, the oldest a fortnight old, were found on the author's own machine.
Three mechanisms now bound it, and a fourth names the case none of them can
clear:

- **A drain runs while a session is LIVE**, not only at its start:
  the prompt-router entrypoint (`UserPromptSubmit`) drains one entry per prompt,
  so a session that spawns sub-agents redacts its own branches as it goes. It
  starts once the prompt's root commit is known and runs beside the rest of
  the hook, and the hook ends when both are done. It redacts a transcript in
  parts of whole transcript records, so one long record (a pasted file, an
  image) is one part: a part has no upper size. It keeps each part it
  finishes. A transcript it begins is finished at that prompt, part after
  part: a part after the transcript's first starts until 110 seconds after the
  binary started, ten under the host's 120-second limit for the hook, and none
  starts after that; the next prompt continues from the parts kept. The first part of the transcript it reaches
  always runs, whatever its size and whatever the time, so a transcript that
  cannot be split (one that is not line-delimited records, or any transcript
  in a repository with gitleaks armed) is redacted whole at that prompt. A
  part, the first or a later one started before the bound, that runs past the
  host's limit ends the hook there without its output, as redacting the
  transcript whole did; nothing of that part is kept, and at the next prompt
  it is the first part. So the hook's output is delivered when the part in
  progress at the bound ends inside the margin. A transcript whose drain would
  have ended before the bound is stored at the same prompt as when it was
  redacted whole; one whose drain would have ended in the last ten seconds
  before the host's limit is stored at the next prompt; and one that needs
  longer is finished over several prompts. Redacted whole, one that outlasted
  the host's limit lost the hook's output at every prompt and was never
  finished.
  The bound counts from the binary's start and the host's limit from the
  wrapper's, so the margin assumes the wrapper started the binary well inside
  it; a first run that downloads the binary is outside that assumption. When a
  part cannot be kept (its folder refused or unwritable, the disk full), abcd
  cannot read its own binary to name it, or gitleaks is armed, a later prompt
  could not continue from that point, so the drain finishes that transcript in
  memory past the bound and waits for the store's lock as long as a capture
  does, as it did before parts; a hook that then outlasts the host's limit
  loses its output, as it did then. It says once when a part could not be
  kept. Two builds draining in turn redo each other's parts, so a
  transcript neither could finish within one prompt waits for a session start
  that can, a drain run outside the hook, or the builds to stop alternating. Everything it says
  goes to stderr, one line for what it left, never to the hook's stdout, which
  is model context.
- **`StagedTTL` (seven days) is the maximum staged age.** Past it an entry is
  OVERDUE: it sorts to the front of every drain and is named in every notice. Age
  buys priority and volume, and nothing else — an overdue transcript is never
  deleted, never redacted down, never degraded. Losing the only copy is worse
  than keeping it, which is the premise staging is built on.
- **Session start reports EVERY repository in the store**, not just the one the
  operator is standing in, and the all-repositories form of the staged listing is the
  read-only verb behind the same survey. A per-repo listing is blind to exactly
  the pile that grows: the one nobody opens. The survey carries counts, sizes and
  repository names — never another repository's session ids.
- **A transcript the fail-closed scanner will never pass is QUARANTINED**, not
  retried forever. A `*RedactionResidualError` is a property of the transcript's
  own bytes, so every future drain reaches the same refusal; such an entry moves
  to `quarantine/` (also `0o700`/`0o600`) with a written reason and leaves the
  queue. It is still raw, and nothing removes it but a person running
  the history verb's confirmed discard on that file. A retryable failure — an unwritable store
  path, a corrupt sidecar an operator can repair — stays staged and stays queued.
- **A discard follows a dry run of the same call** (iss-2611281623098395).
  The dry run makes every check the discard makes and names each path it would
  delete — the transcript, its sidecar, its quarantine note and the parts a
  drain kept of it — deleting nothing, and it needs no confirmation, because it
  is the thing the confirmation is about. It leaves a receipt keyed on the call
  (every flag but the dry run, the confirmation and the output form) and on a
  digest of each of those paths: in the checkout's local tier, with its HEAD,
  for a discard from a checkout, and in abcd's home for one by root-commit SHA
  or from the pending directory, which act on no checkout. The confirmed discard
  plans again, and refuses under `dry-run/required`, deleting nothing, unless
  such a receipt is from within the last 30 minutes and what it read is
  unchanged; it consumes the receipt.

Each staged transcript carries a `.stage.json` sidecar holding its session and
its lineage, so nothing is ever encoded in the filename; a staged file written
before the sidecar existed has none and drains as a main-thread transcript,
which is what it is. The handshake is locked and keyed on content per
`(session, agent)`: a re-fired session end carrying identical bytes is a no-op,
one carrying different bytes replaces the staged copy (the later snapshot of a
session is the one worth keeping), and a drain removes a staged file only while
it still holds the bytes it captured. One `(session, agent)` has one staged
copy, and a fresher copy is never lost (GHSA-xq36-hcgf-9wrj). The lock is
per agent, never per repository: each staged file's key (its agent id, or the
session id for a main thread) has its own lock file under `staging/locks/`, so
a burst of simultaneous sub-agent completions stages in parallel instead of
queuing behind one lock whose timeout would refuse the tail of the burst. A
lock file is removed with the staged file it guards.

The subagent-stop entrypoint does not drop a transcript on a failure that a
second try would clear (iss-2610051434156079). A git call that fails once, as a
fork refused or a git killed early on a loaded machine does, reads as no root
commit, so a burst's first completions, which run before any sibling has noted
the session, once took a repository-shaped working directory for one outside
any repository and staged nothing. When the payload's working directory
carries a `.git` entry but git gave no root commit, the entrypoint asks again
for a few seconds, re-reading the session note between tries. A stage refused
because its lock was held past the lock's timeout is tried again, up to three
more times. The session-end entrypoint does not ask git at all (above), so it
has nothing to retry. A sub-agent transcript read and still not
staged, with the store known, is counted in a marker beside the staging
directory, and the staged listing reports it: the entrypoint must exit 0, and
its stderr reaches only the host's debug log, so the marker is where the person
sees the loss. A working directory with no `.git` entry, whose repository no
store has seen, is not retried and has no store to mark. A session transcript
the session-end entrypoint could not write into the pending directory is
counted in a marker in that directory, and the next session start reports it.

### A stopping sub-agent's line

The `subagent-start` entrypoint tells a sub-agent where the conventions file is
and which commands print the rules, and keeps a fact that it did
([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md#what-a-starting-sub-agent-is-told);
spc-2611251757228271). The subagent-stop entrypoint reads that fact and judges
the transcript it holds (`history.JudgeSubagent`), over the calls the sub-agent
made and no other line of it: a file the host loaded by itself, a brief that
names it, and a copy of a call kept for the host's own use are no reading. The
conventions file is read when a call that is not a write names it, and a build
lane's own brief, which carries it, stands for it; the rules command is run when
a shell call runs `abcd` or `abcd.sh` with `rules`. A sub-agent that skipped
either leaves one line: its type, its id, and which. One whose transcript was
not handed over, could not be read or is over the size abcd reads leaves a line
saying it could not be judged, and why. With no reading, the line also says what
the guard did: that the sub-agent's writes were held, that they could not be
judged and so were not held, or both
([`17-guard.md`](17-guard.md#the-hold-on-a-sub-agents-writes)). A sub-agent only
the guard told is judged on the file alone, since it was never given the
commands. One never told leaves nothing, with one exception: where the guard
could not learn whether the conventions apply, the line is where that is said.
A stop of one already judged leaves nothing either.

The lines are kept in `subagent-readings.json`, beside the marker of missed
stages: a count of every line, the count already reported, and the newest fifty.
The start entrypoint's own failures are counted there too. The next session start
in the repository says once how many lines were kept since it last said so, and
the staged listing prints them, newest first. The reading refuses nothing, and
the entrypoint exits 0 and stages the same with it or without it.

Staging is also **the outcome record the store never had.** Before it, an absent
record spanned "never ended", "ended before the store existed" and "ended and
lost" alike, and nothing could tell them apart, which is why a week of losses
went unnoticed.

## Where a transcript lands

**The default is user-level, and it exists by construction.** A transcript is an
artefact of the machine's session, not a file of the checkout: it must survive
the clone being deleted, must never be a candidate for `git add`, and is worth
consulting as one corpus across every repo a person works in. The
**root-commit SHA is the key**, the same immutable key ahoy's registry uses,
because a checkout moves, is renamed, and is cloned twice on one machine, while
its root commit does none of that. The key is a directory, so each repo's lane
is read directly and no cross-repo filter exists to get wrong.

**The store creates itself.** `internal/core/history` owns the store path and
bootstraps it on first use; no install step is a precondition of capture. This
is the resolution of iss-95: when the ahoy installer had to have run first,
the session-end entrypoint on a machine where it had not logged a line to stderr, exited
0 (a shutdown hook must) and stored nothing, so the store read as wired while
the corpus never accrued. Creation needs no authority the caller does not
already hold, and it keeps the discipline it replaces: every level of the chain
is created individually and re-verified as a real directory on every resolve, so
the store never creates or writes *through* a symlink.

**The per-repo location is an opt-in pull.** `~/.abcd.noindex/local-transcript-roots`
holds one absolute checkout path per line; a declared checkout keeps its
transcripts under `.abcd/.work.local/transcripts/` instead, in the gitignored,
per-worktree local tier, so a pulled-in transcript is never a commit candidate
and never merge-conflicts between concurrent sessions. The declaration is
home-scoped and honoured only when it is a regular file this uid owns that no
one else can write, following the same idiom as abcd's other home-scoped
declarations: a file inside the checkout would let a cloned repo redirect the
machine's transcripts into its own working tree, and an environment variable
clears the letter of that bar and not its spirit, since a repo can ship the
configuration that sets it. A present declaration that is not honoured says so
on stderr, because an ignored opt-in and one never written are otherwise the
same silence.

**A corpus at the earlier location is moved, not orphaned.** The first resolve
after the relocation moves every record and staged file into the store, file by
file, idempotent under a concurrent peer and safe across filesystems, reports the
counts on stderr, and leaves a `transcripts.moved` tombstone at the old path
naming the new one. Reading both locations was rejected: it leaves two stores
diverging from the first capture onward. Refusing was rejected too, because it
re-opens iss-95 from the other end, a machine that *had* installed stopping
capture until a remedy was run. Nothing is deleted except a source file whose
bytes are already at the destination; a file that could not be moved is left
where it is, counted in the notice, and withholds the tombstone.

## Redaction boundary

Capture is a trust boundary: the raw transcript is untrusted input, and the
store is a durable artefact that may later feed the memory substrate. Every
transcript is redacted on write, the redaction counts are recorded on the
record, and a redaction failure refuses the write rather than storing
unredacted content.

Every write path into the corpus redacts but one: a capture, whether the
explicit one or a delegated agent's transcript that `abcd build` and the written
interview store through that same capture; an ingest; and a drain, whether
explicit, at session start, or live on a prompt. The migration above is the
exception, a path into the store reached from every verb rather than from
those, and the one that does not redact: it moves bytes verbatim, because a record at the
legacy path was redacted by the same engine when it was first stored, and a
staged file moves into staging, where the next drain redacts it exactly as it
would a freshly staged one. Relocating a corpus is not the moment to rewrite it.

Staging does not weaken the boundary. Staged bytes are raw, but staging is
**not the store**: nothing reads it but a drain, and what reaches the records
directory is still redacted or absent. A drain that stops part-way keeps the
parts it redacted beside the staging lane, each only after both redaction stages
passed, and writes the record once, whole, from parts covering the whole
transcript; the staged copy stays until that record is on disk, so a drain
killed after a part is kept, after its parts are done, after the record is
written or after the staged copy is removed leaves the staged copy or the whole
record. A part that cannot be kept (its folder refused or unwritable, the disk
full) does not stop the transcript: the drain carries on in memory to the
record, past its bound if it must, and names the fault once. A kept part is used again only while
everything that decided it is unchanged: the exact bytes it covers, the scanner
it was redacted with (its patterns, the identity it redacts, whether gitleaks
is armed, the home path, and the running binary, by a digest of its bytes, or
by a stamp unique to the process when those cannot be read), and, for a part
that ended where the text then ended, the text's length, since a line added
after it could close a block its last line opened. Otherwise that part and
every part after it are redacted again, so parts kept under another
configuration, as by a session on another build or with other settings, are
redone and the transcript is still stored as one record. A part ends only between two
transcript records, and a part whose last line holds a private-key header runs
on to the next cut, so the record is the one a single pass writes; with gitleaks
armed a transcript is not split and no kept part is used. Every directory on the
way to a part is proved a real directory before anything in it is read, written
or removed; a drain, with or without anything staged, removes the parts
whose staged file is gone and nothing else, unless that file's lock is held or
the pass's bound has passed, when a later drain does, and a discard removes its
file's parts with it. A refused drain keeps the staged copy
rather than deleting it, because discarding the only copy abcd holds would
convert a reported refusal into exactly the silent permanent loss staging exists
to end, and the refusal names the kept file as unredacted so it is never left
quietly on disk.

## Composition

The store is the substrate a later harvest is meant to read: history captures
raw sessions, and the design is that the memory store distils curated knowledge out of
them. **Nothing does that yet.** No shipped surface reads the store but
`history` itself, and the memory store's ingest takes a document or a web address, never a
stored transcript. The store is keyed per repo, so transcripts never leak across
projects.

## References

- Plugin command: [`commands/history.md`](../../../../commands/history.md)
- Store and redaction engine: `internal/core/history`
- Install-time provisioning of the **registry**, not of the store:
  [`01-ahoy.md`](01-ahoy.md). Install lays out `~/.abcd.noindex/history/` and opens this
  repo's store so a freshly installed machine has one on disk; the transcript
  corpus itself is `internal/core/history`'s to create, on first use, from any
  verb (iss-95)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd history`

Sub-verbs: `abcd history capture`, `abcd history discard`, `abcd history drain`, `abcd history ingest`, `abcd history list`, `abcd history migrate`, `abcd history reconstruct`, `abcd history resweep`, `abcd history separation`, `abcd history show`, `abcd history staged`.

Flags: none.

### `abcd history capture`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--all` | bool |
| `--kind` | string |
| `--session` | string |
| `--tool` | string |

### `abcd history discard`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--pending` | bool |
| `--root-sha` | string |
| `--yes` | bool |

### `abcd history drain`

Sub-verbs: none.

Flags: none.

### `abcd history ingest`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--adopt` | stringArray |
| `--into` | string |

### `abcd history list`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--session` | string |

### `abcd history migrate`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--apply` | bool |
| `--sidecar-root` | stringArray |

### `abcd history reconstruct`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--max-block-bytes` | int |
| `--mode` | string |
| `--out` | string |

### `abcd history resweep`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--apply` | bool |
| `--dry-run` | bool |

### `abcd history separation`

Sub-verbs: none.

Flags: none.

### `abcd history show`

Sub-verbs: none.

Flags: none.

### `abcd history staged`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--all-repos` | bool |
| `--root-sha` | string |

<!-- surface-appendix:end -->
