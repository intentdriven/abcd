# Release gate — the pre-tag procedure

Every `v*` release must clear this gate before the tag is pushed. The gate spans
**two enforcement planes**, by design: deterministic checks run in CI (they need
no model); semantic checks run **host-side in the agent harness** (they need a
model, which CI does not have). This runbook is the single human enumeration of
both planes; it owns the semantic half and defers to
[`release.yml`](../../../.github/workflows/release.yml) as the source of truth
for the deterministic half.

Design of record: [`../plans/2026-07-11-iss35-semantic-release-gate.md`](../plans/2026-07-11-iss35-semantic-release-gate.md).

## Deterministic gates (CI-enforced)

The [`release.yml`](../../../.github/workflows/release.yml) `verify` job runs
these, in order, on Linux (`ubuntu-latest`). `release.yml` is authoritative;
this list is the human-readable mirror. The macOS suite runs beside `verify` on
the same commit (see *The macOS gate* below).

1. Merge queue check passed on the released commit (fail-closed)
2. Record-lint (design-record drift gate)
3. Docs-lint (docs-currency gate)
4. Reviews-charter discipline (RD001-RD004)
5. Plugin archive reproduces the committed pin (fail-closed)
6. The release tag names the released CHANGELOG version (fail-closed)

`verify` runs no Linux test of its own. The merge queue already ran `ci.yml`'s
`check (ubuntu-latest)` job (format, build, vet, the plain and race passes) and
its `smoke` job on exactly the commit a release cuts, because the queue merges
the commit it tested. Running them again cost 55 to 85 Linux minutes a release
attempt, and the only `verify` failures in a month were flaky tests on trees the
queue had passed (iss-2612031238180751). Gate 1 reads that run instead, with
the job token's `actions: read` alone, in two REST reads. The first lists this
repository's workflow runs for the released commit that the `merge_group` event
started, every page of them, and keeps each run of `.github/workflows/ci.yml`
in this repository at that commit. Exactly one such run must remain: none
refuses, and so do several, rather than choose between them. A re-run is
another attempt of the same run and keeps its id, so re-running a job does not
add a run. The second read lists that run's jobs in its latest attempt, and
Gate 1 requires **both** `check (ubuntu-latest)` and `smoke` there: exactly one
job of each name, each in that run, on the released commit, completed with
success, and each the job of its own check run in this repository. Only a job
of the run counts; a check run made through the Checks API is never one. A
pull-request or dispatched run, another workflow file, another repository or
commit, a job that failed, was skipped or cancelled or has not finished, a job
missing from the run, a read that fails, and a commit with no such run all
refuse, before anything is checked out. A commit that never went through the
queue is the last case: a rehearsal dispatched on a branch head is refused here
by design, and one dispatched on the default branch's tip, which the queue
tested, passes. The refusal tags nothing; land the change through the queue,
and its push starts the release again.

Gate 1 finds the run from the commit's runs, not from its check suites, so the
nightly, dispatched and retried runs that gather on a default-branch tip that
does not move never crowd it out: a late re-release of an old tag reads the same
single queue run. The one ambiguity it refuses is two distinct `merge_group`
runs of `ci.yml` on one commit: a queue entry starts one run, and its re-runs
are attempts of that run.

The ruleset still requires `smoke` and `check (ubuntu-latest)` at merge
(`.abcd/work/rulesets/main-protection.json`); Gate 1 checks both again on the
released commit, so a ruleset change that dropped either from the required list
would not let a commit whose run did not pass it reach a release.

Gate 6 runs on a real release only too: it refuses unless the release tag is
`v` plus the version `record-lint --released-version` reads from the released
tree, the reader the semantic receipts are bound with. Gate 5 refuses such a
tag first on this repository's own release; gate 6 is the check a scaffolded
repository, which has no archive gate, relies on (iss-2609251945586202).

Gate 5 runs on a real release only (a rehearsal has no release tag to bind). It
re-renders the release's plugin archive from the tagged commit and refuses unless
its SHA-256 is the one the ship pinned in `.claude-plugin/marketplace.json`
([adr-2609231048308186](../decisions/adrs/2609231048308186-the-catalog-pins-the-latest-release-s.md)).
The gate also checks that the pinned address is this repository's own release
(`plugin.json`'s `repository`, from which the address derives, can name another
repository after a rename, a transfer or a fork). On the normal path it runs
before the tag: `auto-release.yml` calls `release.yml`, whose `tag` job needs
`verify`. The pushed commit is not always the one the ship rendered: a
merge-queue batch carries the ship with any other queued pull request, and one
that touches the payload renders another digest. A refusal tags nothing and
leaves the version free — land a follow-up pull request that re-pins (the
refusal names the rendered digest) or reverts the payload change, and its push
retries. Prove it on the release branch first: `go run ./cmd/abcd launch
archive --out "$(mktemp -d)" --tag vX.Y.Z --verify --repository <owner/name>`,
naming the repository the tag will be pushed to, exits 0 when the release will
pass. Without `--repository` a pin whose address names another repository (a
fork, a rename, a transfer) passes locally and is refused after the tag,
consuming the version. From the ship's merge
until the Release is published, the catalog on `main` names a zip that
is not there yet; an install or update in that window fails closed and leaves an
installed plugin on its previous release, so where the `release` environment
carries a reviewer, approve the release deployment promptly.

This list is machine-checked: the `gate_lockstep` `record-lint` rule blocks if it
diverges from `release.yml`'s `verify` job steps (setup steps excepted). Edit both
together — the mirror cannot silently drift.

## The macOS gate

Each release cut runs its own macOS suite on the commit it is about to tag,
whatever the nightly run said
([dcn-2611042202509334](../../work/decisions/dcn-2611042202509334-the-product-thinker-ruled-on-2026-11-04.md)).
The merge queue tests on Linux, so nothing else tests that commit on macOS before
it ships. `release.yml` runs five jobs, `macos-suite-1` to `macos-suite-5`, beside
`verify`. Each calls `macos-suite.yml`, the workflow `ci.yml`'s nightly suite calls,
so a shard runs the same steps, over what `cmd/ci-shard` assigns it (the last
three each a part of `internal/core/implement/loop`'s tests), under the same
ceiling, the `timeout-minutes` of `macos-suite.yml`'s shard job (160 minutes,
dcn-2611170900489974), except that the release path restores and saves no Go cache.
A shard still running past an hour is a slow runner, not a stuck one, until that
ceiling ends it. The
jobs hold `contents: read` and no secret.

The `macos-gate` job reads each shard's result, and `tag`, `release` and `site` all
need it. A shard that failed, was cancelled or never got a runner (result
`abandoned`, the job's annotation reading "not acquired by Runner") fails the gate,
which names the shard and what became of it. The run has tagged nothing at that
point, and on a fresh cut the version stays free. **Re-run the failed jobs of that run** (`gh run rerun
<run-id> --failed`): the green jobs keep their results, and the tag and publish jobs
run once the gate passes. If a test fails again, land its fix; the push that lands
it starts the release again.

The five shards take every macOS runner the account has, so shard n of a cut and
shard n of the nightly suite take turns in the concurrency group `macos-shard-<n>`,
which queues them first in first out and cancels neither. A cut that meets a
nightly shard running waits for it before its own starts: about 45 minutes for a
healthy shard, and up to that shard's 160-minute ceiling for a hung one. Cancelling
the waiting release shard and re-running it puts it at the back of the group's
queue. To hurry a cut past a hung nightly shard, cancel the nightly run instead, and
the waiting release shard starts.

A job's `timeout-minutes` starts when a runner takes it, so the wait for a macOS
runner has no ceiling of its own. While a run waits, a later push to `main` queues
behind it in `auto-release`'s concurrency group, and the window in which the catalog
on `main` names a zip that is not there yet stays open. A rehearsal
runs the suite as well, so a green rehearsal has exercised the gate. A scaffolded
repository's workflows carry none of this: it asked for no macOS jobs, and a private
repository pays for each macOS minute.

## Enforced at merge only

`verify` reads two of the merge gate's checks and does not repeat them, and the
rest of what CI enforces at merge it does not re-check at all: the
merge gate additionally runs the issue-resolution gate (RS001-RS003 plus its
cases), the site-render gate, secret scanning, the workflow audit, dependency
review, `govulncheck`, the attribution gate and the external review. The macOS
suite is not among them: `ci.yml` runs it nightly on the default branch and on
demand, `check (macos-latest)` on a queue entry says that none ran, and the release
path runs its own (above). The
normal release path (`auto-release` tagging the main tip) re-checks
nothing those gates have not already passed on the exact tagged commit; a
hand-pushed tag on a commit outside `main` forgoes them, which is one more
reason the runbook's branch → PR → merge path is the supported one. It is also
the only path that publishes: every provenance check verifies release
provenance against `release.yml` on `main` and the released commit, which only
auto-release's call provides, so a run started by a hand-pushed tag is refused
by its first job (`pushed-tag`) before anything is checked out, built or
signed. A pre-release tag (`vX.Y.Z-…`) is refused by the release job's tag
check, since the site run publishes full releases only.

The Release is created as a draft holding the binaries, the plugin archive and
`checksums.txt`; the site run attaches `site.tar.gz` and then publishes it, so
a Release is public only once every asset is attached and no asset is added
after publication. The release job hands the site run the draft's numeric id,
and both address the Release by that id alone, refusing when more than one
Release carries the tag. Immediately before publishing, the site run downloads
every asset again by its id and checks it against `checksums.txt`, against the
archive the render attached and against the release provenance policy; it
marks the Release latest only when no published release carries a higher
version, and fails if the assets differ afterwards from the ones it checked. A run that stops before that leaves a draft and nothing
public: re-run the failed jobs of that run. A later push to `main` does not
re-cut it, because a run started by that push releases a different commit:
`auto-release`'s `detect` fails and names this remedy instead.

## Semantic gates (host-run, before the tag)

CI cannot run these — they spawn LLM agents. Run them in the agent harness
against the exact commit to be tagged:

1. **`docs-currency-reviewer`** — verifies every user-facing claim still matches
   the code (the semantic complement of `lint docs`; see
   [`../brief/04-surfaces/10-docs.md`](../brief/04-surfaces/10-docs.md)).
2. **Brief↔surface cross-check** — [`brief-surface-crosscheck.js`](brief-surface-crosscheck.js),
   the Direction-A semantic half of the iss-35 graduation: the brief's surface
   *prose* (flags, sub-verbs, exit codes, schema fields, counts) vs. the shipped
   binary's actual behaviour. The deterministic Direction-B half is the
   `surface_coverage` `record-lint` rule, a row-level presence check that runs
   in CI. A chapter's flags and sub-verbs are not prose: they sit in its
   generated appendix, which a drift test holds to the command tree. Its scope and
   depth are pinned by [`manifest.json`](manifest.json) — see *Pinned inputs and
   tiered depth* below.

## Recording the semantic verdict

**A receipt names the commit its reviewer READ, and lives in a LATER commit** —
it can never sit in the tree of the commit it names, because adding it would
change that commit's sha. Under changelog-driven auto-release (adr-37) the
release branch is therefore the CHANGELOG roll (the release-content commit
the reviewers read), then the semantic receipts naming it, then, when a review
defers a finding, the captures: one open issue record per deferred finding,
committed after the receipts (see *Dispositions* below). On merge, the released tree carries the receipts, and `release.yml` derives
the *content* commit from the **receipts directory** it carries — the receipts
name the commit they gate, so `record-lint --derive-content-sha` reads the
`.abcd/work/reviews/<sha>/` entry on the released lineage and returns that `<sha>`
— not the merge commit, and not `<merge>^2^` ancestry, which a batched
merge-queue push can point at an unrelated PR's commit (`github.sha` is the batch
tip, iss-355). The entry must also belong to THIS release: the commit it names
carries the released tree's own newest dated CHANGELOG version, or the derivation
fails closed — the nearest entry on a release that recorded no receipts of its
own is the previous release's, whose valid receipts would otherwise admit it
unreviewed (iss-2609251755386183). Entries carrying another version are passed
over before the nearest is taken, so a co-batched pull request's own sha-keyed
entry cannot tie with or shadow the roll's (iss-2609251939460232), and an entry
must be named by the full sha (iss-2609251939466588). The released tree's newest
release heading is read strictly: a pre-release or undated head, or a tree that
names no dated release, refuses, because there is no version to bind the receipts
to (iss-2609251939468296, iss-2609251939461459) — which is why the rehearsal
rolls a plain `## [0.0.0]` heading. `subject.digest.gitCommit` therefore still
matches the armed commit exactly and the gate stays strict. (Before this, the gate armed with the tagged merge commit, whose
tree can never hold a receipt naming itself — an unsatisfiable self-reference.
Dormant while the repo was private, it surfaced at the first public release and
fail-closed it, v0.3.0, iss-108.)

Each semantic pass records its outcome as a **commit-sha-keyed receipt** — a
Verification Summary Attestation (VSA) shape carrying `verificationResult`
(PROMOTE / HOLD), the pinned judge-model snapshot, the detector version, and the
failing categories. Receipts live at `.abcd/work/reviews/<commit-sha>/<gate>.json`;
[`receipt.example.json`](receipt.example.json) is the concrete shape, with a
placeholder where a real receipt carries the computed `manifestHash` (see
below). The
`receipt_gate` `record-lint` rule verifies, before a tag, that each required gate
has a PROMOTE receipt whose subject digest is the target commit, whose
`policy.detector` names that gate, and which pins a judge model; a missing,
mismatched, malformed, HOLD, model-less, or wrong-detector receipt **blocks** the
release (fail-closed — an un-run semantic pass is never a silent pass). Pinned
is checked by shape: `judgeModel` must carry a version or date component
(`claude-opus-4-8`, a dated snapshot id) and must not be a rolling alias — a
bare family name (`opus`) or anything naming `latest` is refused, because a
receipt that cannot say which judge produced it cannot be re-run against that
judge.

A receipt is bound to its gate by its `policy.detector` value, not by its
filename: the `<gate>.json` at `.abcd/work/reviews/<sha>/` must carry
`policy.detector` equal to `<gate>`. This stops one genuine PROMOTE receipt from
being copied across every gate's path to satisfy them all — each gate needs its
own receipt from its own detector.

## Pinned inputs and tiered depth

The cross-check runs against a **committed input manifest**,
[`manifest.json`](manifest.json), which pins the reproducibility inputs: the
brief-doc list (every `04-surfaces/` chapter plus the constraints, internals
and delivery chapters that count or enumerate the shipped surface), the
`commands` and `agents` rosters (every `commands/` page and every `agents/`
prompt), the two directions (A: brief→surface, B: surface→brief), and the
prompt (context plus both direction templates, with the prompt's own `sha256`
over the three parts joined by blank lines). The detector fills the context's
`${commands}` and `${agents}` from the rosters, as it fills `${doc}` and
`${s.name}` for each checker, so `promptHash` covers the wording and changes
only when the wording does; the rosters are pinned with everything else by the
`manifestHash` a receipt echoes. The context says that a surface claim found
outside the pinned chapters is in scope. The checker count, one per brief doc
plus one per surface, follows from the lists and is not stored.
Two honest runs of the same tier therefore examine the same scope — no run
chooses its own. The
[`brief-surface-crosscheck.js`](brief-surface-crosscheck.js) detector consumes
this manifest as its input rather than composing an ad-hoc list. Two keys may
ride beside the manifest in the invocation's arguments without touching the
file or its hash: `concurrency`, a positive integer bounding how many checkers
run at once (a run under an agent ceiling passes its own), and `results`, an
array of hand-gathered checker returns that the script merges without spawning
any checker, so a hand-run uses the script's own dedup rather than a copy. The
script refuses a `concurrency` that is present but not a positive integer, and
a result without a `discrepancies` array, naming the value or the entry, rather
than running unbounded or reading the entry as a clean checker.

Pinning fixes the inputs, not the findings. The checkers are LLM agents, so two
runs of one tier over byte-identical inputs return different findings: three
full-tier runs on 2026-08-23 against one manifest returned 125, 126 and 147,
and the two whose brief was byte-identical differed by 21 findings, with
per-chapter counts moving in both directions (iss-2608231409595789). Which
chapters a run implicates is broadly stable across runs; how many findings each
holds, and which class each takes, is not. A receipt's `failing` count is
therefore an observation from one run, not a metric: comparing it with another
release's count says nothing about whether drift grew or shrank, and a finding
class's count is no basis for scoping an intent.

Pinning makes runs comparable in scope to each other, not to the tree: a surface that
ships without joining the pin is invisible to a run that obeys it, and the
receipt attests coverage it never had. `TestReleaseGateManifestIsCurrent`
(`internal/core/lint`) holds the manifest to the tree — every `04-surfaces/`
chapter pinned, the `commands` and `agents` rosters equal to `commands/` and
`agents/` on disk, `promptHash` equal to the prompt text, and no stored
checker count — so a new verb, agent or chapter fails the unit suite until the
manifest names it, and the `manifestHash` a receipt echoes changes with it.

The manifest is shaped so that branches adding surfaces at the same time merge
without a conflict (iss-2610150526192138). Before, each such branch rewrote
the same lines — the one-line context that carried both rosters, `promptHash`
over it, a stored `checkerCount`, the line after the highest-numbered chapter
in `briefDocs`, and the example receipt's literal copy of this file's hash — so
any two of them conflicted and the second went back for a fresh preflight. Now
each roster is a sorted array with one name per line, `briefDocs` is ordered by
directory and then by file name with its leading chapter number removed (so a
new chapter sits beside its neighbours by name, not after the newest number),
nothing derived from the lists is stored, and the example receipt carries a
placeholder. The same test holds both orders, and
`TestSurfaceAdditionsMergeCleanly` merges two branches that each add a surface
in a throwaway repository. A new name goes at its sorted place, never at the
end; two branches can still conflict when their names sort into the same gap,
and the resolution is to keep both lines.

Depth is **tiered by the release's impact class**:

- **`full`** — both directions over the whole brief-doc list — is required for a
  **feature (additive) or breaking** release.
- **`shallow`** — Direction B only — is sufficient for a **patch (fix/internal)**
  release.

The impact class is derived at gate time from the shipped records — the same
signal the version itself derives from (changelog-driven versioning, adr-37).
The version *number* alone cannot carry it while abcd is pre-1.0: an additive
feature and a fix both bump the patch component at 0.x, so only the records'
`impact` frontmatter tells a feature release apart from a patch one. The gate
reads the strongest impact in the cut between the newest release tag older than
the current CHANGELOG version and `HEAD`.

A manifest-era receipt therefore carries two further fields alongside the ones
above:

- **`manifestHash`** — the `sha256` of `manifest.json` the run pinned its inputs
  against, as `sha256:<hex>`. The receipt writer computes it at the reviewed
  commit: `printf 'sha256:'; shasum -a 256 .abcd/development/release-gate/manifest.json | cut -d' ' -f1`.
  The example receipt carries a placeholder there, never a literal: the hash
  changes with every edit to the manifest, so a literal in the example went
  stale with every surface a branch added and made any two such branches
  conflict. `receipt_gate` refuses the placeholder like any other mismatch, so
  a receipt copied from the example without computing the hash fails closed.
- **`tier`** — `full` or `shallow`, the depth the run used.

`receipt_gate` adds three **procedural** refusals once the manifest exists in the
release's content tree:

1. `manifestHash` does not equal `manifest.json`'s actual hash — the run's pinned
   inputs are not this release's.
2. `tier` is insufficient for the release's impact class — a shallow receipt on a
   feature or breaking release.
3. A `failing` entry carries no `disposition` — an un-triaged finding. From
   manifest `schemaVersion` 2 this refusal is the closed vocabulary below.

None of these judges a finding's **content or severity**. Confirmed findings
route to the technical facilitator cutting the release, whose PROMOTE with
recorded dispositions is the gate
(verifier-selects-gates-decide); the gate does not hard-block on a confirmed
major and keeps no never-worse ratchet across tiers.

### Dispositions

From manifest `schemaVersion` 2, every `failing` entry of a release receipt
carries exactly one of three dispositions, compared byte for byte:

- **`fixed`** — the change that answers the finding is in the reviewed tree;
- **`invalid`** — re-verification shows the finding is not a defect;
- **`deferred`** — the finding is captured as an open issue record of its own,
  which the entry names in a separate `record` field.

```json
{"where": "04-surfaces/16-lint.md:12", "disposition": "deferred", "record": "iss-<id>"}
```

This is the deferred-finding discipline
([itd-2610141956319695](../intents/disciplines/itd-2610141956319695-a-deferred-finding-is-its-own-captured.md)):
a deferral is always a capture, never a line in a catch-all. `receipt_gate`
refuses, naming the gate, the entry's index in `failing` and what is wrong:

- any other disposition: free text such as `accepted: …`, a capitalised
  `Deferred`, a trailing space or a blank;
- a `deferred` entry with no `record`, or a `record` that is not `iss-<digits>`
  with no leading zero;
- a `record` that no file in `.abcd/work/issues/` carries, that two files claim,
  that sits in `resolved/` or `wontfix/` rather than `open/`, that is reached
  through a symbolic link, or that the ledger's reader (the one `abcd capture`
  reads with) refuses;
- a `record` on a `fixed` or `invalid` entry;
- one `record` named by two or more deferred entries, counted across every
  required gate's receipts for the commit, refused once with the count and each
  entry.

A receipt's keys bind case-insensitively, as JSON does in Go: `"Record"` reads
as `record` and `"Disposition"` as `disposition`. Two spellings of one key in
the same object, such as `"record"` beside `"Record"`, are refused as a
duplicate key rather than read last-wins. The values are compared byte for
byte.

**What the gate does not check.** It checks that a deferred entry's record is
open, well-formed and named by that entry alone. It cannot check that the record
describes the finding, or that the record is new rather than an older open issue
about something else; the reviewer who dispositions the finding owns both.
Naming an older open record is correct when that record really is this finding:
a defect already captured is deferred to the record that holds it, not captured
twice.

**The captures land after the receipts.** A deferred entry's record is read from
the tree the release job checks out, so it is committed on the release branch in
a commit after the receipts commit, and the merge tree holds it. It cannot ride
in the roll: the reviewers read the roll before any finding exists, and the
receipts name the roll's sha. `abcd launch receipts` refuses while a capture,
like a receipt, is still uncommitted.

**A record resolved before the merge.** A deferral may name an older open record
that really is the finding. If a peer pull request, or an entry batched with the
release in the merge queue, resolves that record before the release merges, the
merge tree holds it in `resolved/`, and `verify` refuses the receipt entry ("in
resolved/, not open/") although the local check admitted it on the release
branch. On the auto-release path the refusal comes before the tag, so the
version stays free. Heal it by correcting that receipt entry in a follow-up pull
request — `fixed` if the resolving change fixed the finding, or `deferred` to a
new open record of its own — since the sha-keyed receipt directories are
mutable (RD002's append-only rule covers the dated review directories, not
them); the next push to `main` retries the release.

**What the local check reads.** `abcd launch receipts` holds the working tree to
the committed one for every input of the verdict: the receipts directory, the
records the deferred findings name, `.abcd/record-lint.json`, the manifest,
CHANGELOG.md and the release workflow. Another session's capture of an unrelated
finding is not an input and is left alone. It cannot see a file git ignores or
one marked skip-worktree, so a receipt or record hidden either way can pass
locally and still be refused by the release job, which reads only what is
committed. It also refuses a clone that carries no release tags while
CHANGELOG.md names an earlier release, because the gate reads the tags to judge
the manifest's era and the release's version; `git fetch --tags` clears it.

**Era gating.** The manifest's presence in the armed content tree is the era
marker. The three refusals above arm only when `manifest.json` is present at the
gate's armed commit, so receipts written before the manifest existed — the
receipts committed under `.abcd/work/reviews/` for earlier releases — stay valid
for their own commits, judged by the checks that predate the manifest. A release
after one whose tag carried the manifest cannot predate it, so the release gate
reads the release tags (the `verify` job checks out full history) and refuses a
release whose tree has none when an older release tag's tree carried it, or when
such a tag exists and CHANGELOG.md names no dated release, rather than judging it
by those older checks (iss-130). A repository whose releases never carried the
manifest — a managed repository whose scaffolded release workflow runs the gate —
keeps the pre-manifest checks, and release tags that cannot be read fail the
release closed. The manifest's own `schemaVersion` marks the next
era the same way: a commit whose manifest is `schemaVersion` 1 keeps the
free-text dispositions its receipts were written to, and the closed vocabulary
arms at `schemaVersion` 2, which a receipt's `manifestHash` pins like every other
byte of the manifest. A manifest below `schemaVersion` 2 is refused in a release
after v0.14.1, and in a tree whose CHANGELOG.md names no dated release, so
setting the manifest back cannot turn the vocabulary off.

**A release is newer than every release tag.** Both era refusals read the
release's version from CHANGELOG.md, so in the manifest era — the tree carries
the manifest, or an earlier release tag's tree did — the gate also refuses a
release whose version is not newer than every release tag, unless it re-gates
its own tagged commit and every newer release tag descends from that commit.
A version already tagged at another commit is refused too. This refuses a point
release on an older line, such as v0.14.2 after v0.15.0: cut the next version on
`main` instead. That is the release policy, not only the gate's: the product
thinker ruled on 2026-10-14 that before 1.0 only the newest release is offered
(the decisions log line of that date, iss-2610141938299842), and
`launch.ComputeRetention` already refuses an out-of-order ship. On the
auto-release path `verify` runs before the tag exists, and a tag push or a
re-run from an existing tag gates the tagged commit itself, so a release and its
re-run both pass. **A hand-pushed tag is used up if `verify` refuses it:** tags
cannot be deleted or moved, so the version cannot be cut again, and the fix
goes out under the next version.

The `receipt_gate` rule is **disabled by default** — it must never fire on
ordinary PRs/pushes, only at release time — and is armed by `release.yml`'s
**`verify` job, before the tag** (adr-52): the semantic gate joins the
deterministic gates that refuse before anything is built or published, so a
semantic refusal blocks the release without the version-consuming wedge of a gate
that sat in the publish path (iss-2608231226347380). `verify` supplies the
content commit and the required-gate list from the workflow (the trust root), not
the in-tree config: `record-lint --release-gate <sha> --require-gate <name>…`,
where `<sha>` is `record-lint --derive-content-sha`. That trust root has an edge:
`verify` builds `record-lint` from the tree it gates, so a release cannot disarm
the gate short of editing `release.yml` or the gate code (`internal/core/lint`,
`cmd/record-lint`), both reviewed in the pull request and nothing more
(iss-2610142152501415). Before it, `verify` requires the release tag to be `v`
plus the version `record-lint --released-version` reads from the released
tree — the strict reader the receipts are bound with — so a tag naming another
version cannot publish under the receipts of the CHANGELOG's version
(iss-2609251945586202).
On abcd's own profile `launch archive --tag` refuses such a tag earlier still.
The rule is skipped on the
rehearsal path (`workflow_dispatch`), where no real receipts exist. Once `verify`
has admitted the release, `release.yml`'s publish job signs the receipts with
`actions/attest` (predicate `.../semantic-release-gate/v1`) and verifies the
attestation with `gh attestation verify` — no new dependency (the same attest
family + `gh` the binary provenance already uses).

> **Live, and visibility-gated.** Artifact attestation is a public-repo
> feature, so the whole gate is gated `if: !github.event.repository.private` —
> exactly like the binary attestation — and does nothing on a private repo. The
> repo is public, so the gate is armed on every release, and it has fail-closed
> two of them: v0.3.0 on the self-reference defect (iss-108) and v0.6.0 on a
> missing receipts commit (iss-326). And the signature is **auditable release
> provenance, not committer-forgery-proof**: a receipt forged and committed
> before the tag would be signed too; that residual is bounded by the iss-62
> identity gate + branch protection. Stated per
> [`../principles/loud-staging.md`](../principles/loud-staging.md), not implied
> away. Full forgery-prevention would need host-side signing at receipt
> production — a later step if the threat model warrants it.

## Procedure

1. **Roll the changelog.** On a release branch, `abcd launch ship` composes the
   dated section from the records that shipped; commit it. That commit is the
   content commit, R: the commit the reviewers read and every receipt names.
2. **Review R.** Run the two semantic gates above against R in the harness.
3. **Capture each deferred finding** as its own open issue record with
   `abcd capture`, one record per finding, so its id exists before its receipt
   entry names it.
4. **Commit the receipts**, keyed to R's full sha at
   `.abcd/work/reviews/<R>/<gate>.json`, each finding dispositioned `fixed`,
   `invalid` or `deferred`, a deferred one with its `record`.
5. **Commit the captures** after the receipts, so the merge tree holds them.
6. **Run `abcd launch receipts`** on the release branch: the release job's
   receipt gate, run locally. Merge only when it exits 0.
7. **Open the pull request and enter the merge queue.** `ci.yml`'s required
   checks gate the merge.
8. **Auto-release tags after `verify` passes.** On the merge, `auto-release.yml`
   reads the new dated heading and calls `release.yml`, whose `verify` job arms
   `receipt_gate` fail-closed against R, derived from the receipts directory,
   alongside the deterministic gates, **before the tag** (adr-52). Its `tag`
   job needs `verify`, so a refused gate leaves no tag and the version stays
   free; the tag is never moved (anti-tag-move), which is what stops a semantic
   refusal from wedging a version the way a gate in the publish path did
   (iss-2608231226347380, iss-326).
