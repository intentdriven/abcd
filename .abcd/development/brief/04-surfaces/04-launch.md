# `/abcd:launch` — Curated Release

Cut a release without deciding anything by hand that the record already
decides. `launch` reads what shipped since the last tag, derives the version
from those records' declared impact, composes the changelog section and the
release page from them, and refuses the cut outright when the record and the tree disagree. The version
is never typed, every change a cut lists in the changelog comes from one of
those records, and a release that would publish a compatibility lie does not
happen.

Two things bound what it will do. It publishes nothing: the shipped verb writes
a dated changelog heading and the release page and stops; whoever is cutting, and CI, take it from there.
And it never ships the design record: the payload is default-deny with the whole
`.abcd/` namespace excluded structurally, so no include line can put it back.

The preview never blocks on what it finds: everything it finds that a cut
would refuse on, and a refused cut, is reported and the preview exits 0. It exits non-zero
only when it cannot run at all: an undeclared or unknown artefact kind and a
plugin with no launch payload are refused, and a named baseline that is not a
release tag exits 2. Its writes are its pre-flight
report and its line in the cut-timing log (§4), both in the gitignored local tier. Beside the bundle report it renders the
release cut the next ship would make, the deterministic emit with no prose
(spc-2610100613109045, decision 5): the preview shows the cut with nothing
composed and nothing started, the practice run below shows it against a composed
changelog, and there is no separate changelog verb. Bare
`abcd launch` refuses with a hint to ask for the preview. A repository that declares `kind: plugin` with no
launch payload (`.abcd/config/launch-payload.json`) has nothing to preview, and
the preview says so and names the release path a repository that ships no plugin
has: declaring its kind as `binary` or `application`, the scaffolded release
workflows, the dated CHANGELOG heading the cut writes, and the auto-release
workflow that tags it (a repository that keeps its own release workflow is
written none, and the person tags the merge).

**Every verb runs against a declared artefact kind** (itd-2609150819432059). A
managed repository says once what it ships, in `.abcd/config/artefact.json`:
`kind` is `plugin`, `binary` or `application`, `lockstep` names the JSON files a
non-plugin kind holds in lockstep with its version-location primary, and `site`
reserves the release-rendered site's opt-in, read and not yet acted on.
`binary` and `application` behave identically in every verb; the verify job's Go
leg keys on `go.mod`, never on the kind. One
reader in `internal/core/launch` validates the file for every launch verb and for
`ahoy`, whose `artefact.missing` gap writes it — kind `plugin` without a question
for a repository carrying a plugin manifest, otherwise the kind the operator
answers. An unknown kind or a malformed declaration — an unknown or repeated key, or a
lockstep entry key in another case, among them — refuses every verb before
anything is written, naming the kind and the accepted set. The preview and the
scaffold choose what to read and write by the kind, so they refuse a repository
that has declared none, naming the file and the kinds and never a missing-file
error; the cut, the archive render and the receipts check read an absent
declaration as the plugin shape they have always assumed. The gate's inputs — the ledger, the anchor tag,
the version location — are kind-independent, so the cut's derivation, its
findings gate and the deferral read run unchanged for every kind; only the reads
that bind a run to a plugin follow the kind. For a kind other than `plugin` the
preview scans the tree the release tag would archive (`git archive`'s view of
`HEAD`, `export-ignore` honoured, links excluded) minus the record namespace,
denied by the same rule a plugin payload is held to, unless it declares an
include set; the report names which tree it scanned. In a repository that armed
gitleaks, its findings join the scan's, and an armed gitleaks with no binary
installed is an unscanned entry and a hard fail, so the preview and the cut
refuse on it ([dependencies](../02-constraints/02-dependencies.md)). Its lockstep check reads
the primary and every declared file, reads no plugin manifest, and refuses a
declared file it cannot read. The rows that judge a plugin payload — the
installability smoke and its deep tier, hook compliance, the parity diff — report
`not_armed` and name the kind. For a kind that ships no plugin payload, the cut
refuses to stage one and the archive render refuses outright.

> **Phase ownership** ([adr-33](../../decisions/adrs/0033-launch-phase-ownership-tiered.md)): the curated-release cut — packaging with `.abcd/**` excluded plus the secret/PII scan — ships in [Phase 1](../../roadmap/phases/phase-1-ahoy.md). The pre-flight gate suite (itd-65) and the payload parity diff with the deep installability smoke (itd-66) run on the preview and on the cut's render path; the remaining release automation is separately scheduled (itd-70 retention, itd-72 publishing); itd-73 derived versioning ships with the release cut.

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
| `archive` | gate | shipped |
| `manifests` | gate | shipped |
| `pin` | — | shipped |
| `receipts` | gate | shipped |
| `receipts write` | — | shipped |
| `reland` | — | shipped |
| `scaffold` | — | shipped |
| `ship` | gate | shipped |


**The cut makes the release, and that is where it stops.** It derives the
version and the record set from what shipped since the newest tag, runs the
surface guardrail, and, handed the host-composed prose, validates it
against that record set — a completeness bijection, so the notes and the records
name the same things. It admits only additions and fixes: the composer sees the
records that shipped and never the previous release's surface, so the other
changelog sections are refused by name and each dated section states under its
heading what the notes list and do not claim (iss-2609011207114761). It then
writes the dated `CHANGELOG.md` heading that names the version: the
auto-release workflow turns it into a tag where the repository has one, and
otherwise the person tags the merge (below, under the emit step). In a
repository whose version-location contract declares
`"publishes_plugin_archive": true`, it then renders the release's plugin archive
and reports its address and digest, leaving the catalog on the previous
release's archive until the post-publish move shifts it (§ 3, *The
pinned plugin archive*); without the declaration it leaves the catalog
untouched and says so. Given a payload directory, it stages the
versioned release payload, with the
derived version stamped into the payload's manifests and lockstep-proved before
return.

**A feature release arrives with a release page.** The same payload carries
`RELEASE.md`, composed from the press releases of the user-facing intents shipped
since the last tag: headline intents told as prose, the rest listed by title,
persona quotes carried word for word. The binary holds it to the changelog's
rule (every intent in that set cited once, nothing else, nothing planned),
checks each quote against its source, and runs the outbound policy and the
persona registry over it. Both rendered documents are also held to the bar the
launch scan holds the same files to: a hard_fail finding of the canonical
scanner (a token, a key, the caller's own home or identity) refuses the cut,
named by kind and line, never quoted (iss-2609290405381338). The outgoing page moves to
`.abcd/development/releases/<version>.md`, then the page is written, then the
release digest, then the changelog heading; a failure rolls the earlier writes
back. Each write and each rollback resolves inside the repository, so a
directory that links out of it fails the step rather than receiving the file.
A fixes-only cut writes no page.

**The release notes acknowledge whoever reported the problem**
(itd-2612251109551385). Where a record a changelog line cites holds
`reported_in` with an address in `origin`'s repository
([`06-capture.md`](06-capture.md)), the binary appends `The reporter is
acknowledged: <address>.` to the line, one link for each address among the
records the line cites, ahead of the citation it appends. The release digest
keeps the same line. A line the sentence would take past the line cap is a
payload refusal; where the addresses alone leave no room for any text, the
refusal names the records whose lists are what to shorten. A record declaring `impact: internal` earns no line and so no
acknowledgement, an address of another repository is left out, and no person is
named: `ACKNOWLEDGEMENTS.md` is not written by the cut. A cited record whose
`reported_in` the address rule refuses gets none either, nor does one whose
address could not be compared because git did not say where `origin` is or its
ssh address uses an alias, a port or a host of its own, and the
cut says so on a line naming the record and the reason, never the value
(`reports_not_read` in the JSON), without refusing.

**A repository that declares a digest gets the cut appended to it.** The
repository's own `.abcd/config.json` (the repository layer alone) may declare
`release.digest`, a repository-relative path to a `.json` file; a path outside
the tree, under `.abcd/` or `.git/`, not ending in `.json`, or whose directory
is not in the tree is refused before any write, and so is a present digest that
does not parse. The cut appends its release: the derived tag, the tag it was
cut from, and each validated changelog line, in the section's order, with the
records it cites and their impact (`internal/core/releasedigest`, schema 1).
The write goes through the repository root so a symlinked directory cannot
carry it outside, and a rollback restores the file or removes the one the cut
created. abcd declares `internal/core/releasedigest/digest.json`, which its
binary embeds, so a binary carries every release from v0.7.0, the first cut
derived from records, up to its own, and can say what changed in an update
without reading the network or the repository it runs in; a release it does not
carry is named as one it cannot describe (spc-2610170635097509). In abcd's own
repository a cut whose digest gains a breaking line also adds that line's
action and check to the table in `internal/core/afterupdate/act.go`, keyed by
the record ids it cites as breaking, in the same change: the news shows each
such change with what the person does and whether it applies here, and a test
refuses a digest whose breaking line has no action (iss-2612021704499060). A repository that declares nothing gets no digest. A refused payload returns every reason as data, and the host
recomposes until it is valid, reporting each attempt (itd-2609231013154443).

**A composed changelog can be practised before it counts**
(itd-2610301428390406, spc-2610301431131636 step 2). The dry-run flag beside a
composed changelog makes the ship a practice run, which goes through the ingest
with every write held back: the cut is derived, the payload is judged against it
by the code the real ingest judges it with, every write is composed, and the
pre-flight gates run where the ship renders a payload. What it delivers is a
report of each file the cut would write, in the order the cut writes them and
with its size: any intent whose missed target moves to `next`, the outgoing
page's archive, `RELEASE.md`, the digest and `CHANGELOG.md`, and, where the ship
renders the plugin archive, that render, which reports the archive's digest. It
lists neither the catalog nor the surface snapshot, because the ship writes
neither: the post-publish move shifts them once the release is published. Beside them it names the report
the gates would leave and what follows that the cut does not do itself: the tag,
the push and the release once the heading reaches the default branch, each with
who makes it, which is the `auto-release.yml` workflow where the repository has
the one abcd writes, and otherwise the person for the tag and the push. A refused payload gives the real run's reasons and exit 2, so a host
recomposes before anything counts, and a refused cut exits 1 as the real run's
does. Nothing is written: no
release record, pre-flight report, rendered archive or staged payload, and neither the
changelog's lock nor the intent store's is taken, since each is a file the lock
lays. What only a written cut can settle stays open: the archive's render is
named, not made, because the render needs the version a written heading
carries, so a practice run that passes can still be refused there, where the real
cut rolls its writes back. The practice run reads the parity baseline already in
the checkout, so asking it to fetch one is refused, and it is refused with no
composed changelog, since the emit step reads none and writes nothing but its timing line;
that refusal names the preview.

**The archive render is the release gate's half of the pin.** It renders the
plugin archive of the release the newest dated CHANGELOG heading names, from the
checked-out tree, into an existing directory. Bound to the tag being released,
it refuses (exit 1) unless the committed catalog pins the previous release's
archive of this repository (the release the CHANGELOG dates immediately
before) at the address that release publishes it at, or
exactly that archive's address and digest, and unless that address lies under the releasing
repository's own release downloads for the tag — removing the archive on either
refusal, so nothing unpinned can be published. The release workflow runs it in
its `verify` job, which the tag job needs, so on the `auto-release` path a
refusal leaves no tag; its release job runs it again on the tagged commit before
it publishes, each run bound to the repository the workflow runs in. Bound
to the pin, the render runs no dirty-tree gate: a pin naming this release
refuses a payload file that differs from the commit, since the digest changes,
and a pin naming the previous release's archive is not held to this render's
digest and passes it. Unbound, it runs the gate, and an uncommitted change
refuses the render.

**The emit step ends with the receipts protocol.** After the cut's report, the
render closes with a numbered checklist, composed in the core and carried in
the machine-readable report too: run each semantic gate the release workflow
requires before the roll, the changelog review reading the composed payload
itself, whose prose the roll writes word for word, with the practice run
checking it against the cut, and commit the fixes first, a prose fix in the
payload, so the roll happens once and leaves no revert (iss-2611060603323399);
keep each reviewer's return; roll; write the receipts for the roll from the
returns, naming the commit the reviewers read and each commit after it whose
changes they read again; commit the receipts on top of the roll, and carry them
to any fix after; disposition every finding as fixed, invalid or deferred, with one
open issue record per deferred finding committed before the roll or after the
receipts; then prove the gate locally, and only then take the sign-off and
merge. The gate names come from the committed `release.yml`, the list the
release job enforces, so the checklist cannot ask for a gate the release does not
require. A workflow that arms no semantic gate gets a checklist that says no
receipt is required.

**Every commit of a cut is made in the release's own worktree.** An agent is
refused a commit in a repository's main checkout
([`17-guard.md`](17-guard.md)), so each step of the checklist that asks for one
says where, and the first names the command that makes the worktree, as do the
next steps of the receipts check, its carry and its write that ask for a commit.
A person's own terminal is not judged, and the text says that too.

**What happens after the merge follows the workflows the repository has.** The
scaffold gives the kinds of project different files, so the emit step's
checklist, the practice run and the `release-in-flight` refusal each read which
ones are there (iss-2612232243292255).

- **With the `auto-release.yml` abcd writes** (a plugin, or an application with
  no release workflow of its own), merging tags and publishes. A workflow with the
  hold-back described below has to be on the default branch before the version
  is merged, since a version merged together with it is not released; an older
  scaffold's file holds nothing back and is told nothing of this. Where the default branch as last fetched does not have it, or that
  cannot be read, each text says so and says to merge the workflow first. The
  refusal says to wait for the workflow; it names a tag to push only for a
  version the workflow arrived with, or may have, and says what follows: in a
  plugin the tag starts `release.yml`, and otherwise abcd's workflows publish no
  release for it.
- **With an `auto-release.yml` of the project's own**, each text says that what
  it does is the project's own, and to tag the merged commit where it does not.
- **With `origin` on a host that is not github.com**, abcd does not know whether
  GitHub's workflows run there. Where a text rests on `auto-release.yml`, it says
  to tag the merged commit where they do not, and what holds where they do.
  `ghe.com` and the hosts under it are GitHub's, and a host named without a dot
  is an ssh alias. With no release workflow at all, the checklist says the same of the tag.
- **With a release workflow of its own and no `auto-release.yml`** (an
  application with `release.yml` or `release.yaml`), nothing tags the merge: the
  person tags the merged commit and pushes the tag, the way the project does.
  abcd says nothing about what that workflow then does.
- **With neither**, nothing tags or publishes the cut; the checklist names
  the scaffold, and the refusal names the tag to push.

**The receipts check is the release job's receipt gate, run before the merge.**
It reads the required gates from the committed `release.yml`, derives the
content commit from the receipts directory the way the release job does, and
runs the release job's own check over it — one reader, which a test holds to the
release job's verdict and reasons on the same repository state by running the
workflow's step beside it. The derivation and the release tags' reads take
history as git stores it, with no replace ref, graft file or commit-graph in
force. It names each missing or non-PROMOTE receipt and the
commit the receipt must name, and each finding the gate's closed disposition
vocabulary refuses: from release-gate manifest schemaVersion 2 a finding is
exactly `fixed`, `invalid` or `deferred`, and a deferred one names, in a
`record` field, an open issue record of its own that no other deferred finding
of the release names (itd-2610141956319695). It refuses on an uncommitted
receipt or issue-ledger change, because the release job reads the committed
tree. It exits 0 when the gate would
admit (or nothing is armed), 1 when it would refuse, and 2 on a structural fault.

**A receipt is carried, not reviewed again, over reads that did not change.**
The receipts sub-verb's carry, given the commit the receipts name, moves each
required gate's receipt from the commit its reviewer read to HEAD when no path that gate reads differs between
the two commits as git stores them, rewriting its subject to HEAD and naming the
commit read in `carriedFrom`; a gate whose reads changed keeps its receipt where
it was, and the report names each changed path for its reviewer to read
(iss-2612022218233502, dcn-2612022235231317). No gate reads the working tier;
the docs-currency reviewer reads none of the design record but the archived
release pages and the release-gate manifest; the brief cross-check reads
neither `docs/` nor the cut's own outputs; any other gate reads every path but
the working tier. What each gate reads is decided by HEAD's tree (the release
workflow, the record-lint config and the declared release digest), never by an
uncommitted edit, and a submodule bumped between the two commits counts as a
change whatever its ignore setting says. A receipt already naming HEAD is never
replaced, by one exclusive create. It exits 0 when every receipt was carried, 1
when any was left, and 2 when the sha is not a commit this clone holds that is
an ancestor of HEAD. The release job is unchanged: a carried receipt names the
content commit like any other, so the v0.18.0 cut's four rolls, each running
both reviews again, become one roll and a review of what changed. The local
check holds the receipts to HEAD as the carry does: a gate whose reads changed
between the commit its receipt names and HEAD is refused, naming the paths and
the carry, since the release job judges a receipt by the commit it names and
its released commit can be a merge-queue batch tip (dcn-2612030049218475). That
local check is the only one: nothing after the merge refuses a fix never
carried, so it is kept from the merge only when the cutter runs the check and
merges on its pass. The check judges the repository at the checkout's root,
wherever in the checkout it runs.

**abcd writes the receipts; the cut supplies the reviewers' returns.** The
receipts sub-verb's write takes one return per required gate, a file holding
the pinned judge model, the tier and each finding with its disposition, read
strictly within a bound, and writes each gate's receipt for HEAD, which must be
the untagged roll (iss-2612130843500460, dcn-2612131315476864). It computes
what the cut once wrote by hand with the functions the gate judges with: the
manifest hash over the manifest HEAD carries, the policy (the gate as its
detector, the manifest's prompt hash for the cross-check, the released
version), the category tally and, when the reviewers read an earlier commit,
`carriedFrom`. Every commit after that one on HEAD's first-parent line that
changes a path a gate being written reads must be named as one that gate's
reviewer read again, for every gate written or for that gate alone, by the
read sets the carry uses, or the write refuses, naming its paths; a gate not
written is held to none of it (dcn-2612131315480240, amended by dcn-2612131359386557). Its practice run writes nothing; the write creates each
receipt exclusively and keeps what it wrote only once the release job's receipt
gate admits it. It exits 0 when written, 1 when the gate would refuse, and 2 on
malformed input, HEAD no untagged roll or a structural fault.

**The docs passes run ahead of the cut.** The docs-currency review and the
brief cross-check are LLM work the host runs, and CI holds no model keys, so no
CI job runs them (dcn-2612130920522867). Each is judged on its own: its
committed receipt that HEAD reaches nearest its tip is the commit it last read,
read from the tree HEAD commits; when `.abcd/development/brief/`, `commands/` or
`docs/` at HEAD differ from that commit, the cut's report, its dry run and the
preview add a `docs owed:` line naming the gates owed and the receipts carry
from that commit, which names what each reviewer reads again (`docs_review` in
the JSON), a report and never a refusal, and the board names the same against
the default branch. A carry that moves one gate's receipt leaves the other
owed against the commit it read. Passes run ahead of the cut commit their
receipts under the commit they read, and the cut carries them, so cut day
reviews only what changed since.

`commands/launch.md` carries the emit, compose and ingest orchestration over the
`release-changelog-composer` agent, including the release page's retry loop. The
deterministic emit alone is the cut the preview renders, read-only and
prose-free; it is exactly what the ship's emit step
derives, through the same derivation and the same render.

**Commit, tag and publish stay a design target** (itd-72's publishing). The
verb neither commits, tags, nor publishes, so every step past the changelog
heading and the release page is performed by a human and by CI. A cut that
renders a payload runs the pre-flight gate suite first (§ 1), and the
dirty-tree override is that suite's one override: it waives the dirty-tree gate
and nothing else. There is no documentation-warning override, because a warning
refuses nothing unless the repository configures the suite strict. There is no
version flag at all: the version is derived, never authored
([adr-31](../../decisions/adrs/0031-derived-versioning-from-intents.md)).

**A scaffolded `auto-release.yml` holds back the versions already dated when it
arrived.** It reads `CHANGELOG.md` as the commit that last added it on the default
branch's first-parent line holds it: a version it finds dated there is not
released, one squashed or merged in with the workflow included, and a history
that cannot answer releases nothing. Its limits: the date must stand on the
heading's own line; the workflow is to reach the default branch by a pull
request, since a local commit joined by `git pull` can hide a version dated before
it; and a changelog renamed into place afterwards counts as new. The report names
the newest dated version when it writes the workflow for the first time.

**The scaffold writes the release machinery into a managed repo that lacks
it**, shaped by the declared artefact kind and refused without one. A plugin
receives the two release workflows, the adr-37 release runbook and a
reviews-charter check. Any other kind receives the gate as a workflow of its own,
`abcd-release-gate.yml`, rendered from the same template, which is only ever
called — never triggered by a tag push, so it cannot race a tag-driven workflow
the repository already runs — plus the runbook and the charter check, a
`CHANGELOG.md` holding only the empty `[Unreleased]` anchor when it has none (an
existing changelog is never changed), and `auto-release.yml` calling the gate
unless a release workflow of its own is in charge. That workflow is left
byte-for-byte; the report names it as left alone and prints the job to add to it
so it calls the gate before its build step, with `publish: false` so the gate
verifies only (it tags too when the caller passes `create_tag: true`). Every scaffolded workflow, runbook and script is drift-checked the same way; the changelog anchor and the re-authoring declaration are seeds, laid when absent and never checked again. A
managed repository's workflow carries gate plumbing and a **named empty build
job**: abcd does not guess how a repository builds (iss-2608270559310755), so the
job holds one step to fill and names `dist/` as its output, and the publish job
attaches whatever is left there. The report names the file whose build job is
empty, and the runbook says it is. A release `auto-release.yml` makes uses the
built-in token, and such an event starts no other workflow, so where the
repository has that workflow the report names every workflow of its own that
runs on a published release or a pushed tag and says to have it also run on
`workflow_run` of `auto-release`, `types: [completed]`, go on only when that run
succeeded, was itself started by a push
(`github.event.workflow_run.event == 'push'`) on the default branch (`github.event.workflow_run.head_branch == '<default branch>'`) and a new release exists, check out
the new tag, and never check out that run's own commit. A job calls a workflow
only as a whole, so the build job cannot call one. A workflow that
`auto-release.yml` itself calls, once the run has written its files, is not
named. Where the one an earlier scaffold wrote stands beside the repository's own
release workflow, the report says that it is left over and what each choice
needs: delete `auto-release.yml` and tag each merged version by hand, or move the
build out of the own release workflow, delete that file, and run the scaffold
again, confirming the overwrite, which writes `auto-release.yml` anew. One that follows
`auto-release` by `workflow_run` is not named, and a push
with no branch or tag filter is named only where the file speaks of a tag ref.
The secrets the call to the release workflow hands on are described without
saying which the repository has. Every scaffolded file is read and written
inside the repository: where a directory on the way to a planned file is a
symlink leading out of it, the run stops with an error and writes nothing there,
whether or not the person confirmed overwriting a hand-edited file. The verify job's Go leg renders only for a
repository with a `go.mod`. Every file is wired to the repo's own default branch
and Go version and to the check names its own pull-request CI reports. The
default branch is the forge's answer, read the way the website setup reads it,
and is the one network request the command makes
([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)); `gh` is
ended after thirty seconds. Where the forge gives none, the report says why, and
what the branch then comes from: what `origin/HEAD`
records; and where that is absent too, the checked-out branch, which the report
calls a guess, naming `git remote set-head origin --auto`. Every file is
token-scoped and injection-safe. The check
names are read from the repo's pull-request and merge-queue workflows — a name
only a run knows (a matrix job, an expression-named job, a reusable-workflow
call) is omitted rather than guessed, and every name is held to an injection-safe
allowlist — and written into the runbook as the contexts to require on the default
branch and into the release workflow's verify header as its merge gate. The
reviews-charter check holds dated review directories to their shape and exempts
the sha-keyed receipt directories, and the scaffolded verify job runs it as a
deterministic gate, so a release's own receipts never fail the charter. The
workflows ship from embedded templates, one per file, that abcd's own release workflows
are regenerated from, proved byte-exact by a test, so a scaffolded repo and this
one cannot drift. The scaffolded workflow carries a **rehearsal** that arms the
full gate against a simulated changelog roll and publishes nothing, so a green
rehearsal is the runbook's precondition for a first real release. A bare repo
with no semantic detector degrades cleanly to the deterministic gates and the
empty build job.

**Dependency-bump re-authoring is opt-in per repository**
([itd-2609221842494980](../../intents/shipped/itd-2609221842494980-a-dependency-bump-lands-without-a-person.md)).
Opting in seeds the declaration, `.abcd/config/dependency-reauthor.conf`, and
the declaration's presence keeps the repository opted in on every later run;
without it nothing of this is written. Beside the release workflows the scaffold
lays `dependency-reauthor.yml` and the script it runs. abcd itself no longer opts
in: its dependency bot authors its own bumps, admitted by the attribution gate
inside the bound `.abcd/config/dependency-bot.conf` states
([adr-2612162248157957](../../decisions/adrs/2612162248157957-the-dependency-bot-authors-its-own-bumps.md)),
so it keeps no copy of the workflow or the script. The declaration
is the repository's once written: the owner, empty until the person sets it, and
one row per ecosystem naming the bot, its branch prefix, the directory the bot's
own configuration declares and the manifest and lock files. The script and the
declaration come from the pull request's base, with a read-only token, and
re-author only a pull request the declared bot opened, and last pushed, from its
own branch in this repository, carrying one commit by the bot whose diff only
modifies the row's files at the row's directory; an added file, wherever it
lands, is outside the bound, and anything else is left alone with the clause it
failed named. The bound judges which files change, never their content: a
manifest's content inside the bound (a `go.mod` `replace`, `toolchain` or `tool`
directive, a `go.sum` line) is re-authored unreviewed, the residual
[adr-2609292116133348](../../decisions/adrs/2609292116133348-a-dependency-bump-inside-the-bound-is-re.md)
accepts. The in-bound commit is replayed with the owner as author and committer,
a message naming the bot and the workflow, and `Assisted-by: None`, pushed under
a lease by a GitHub App whose id and key are Dependabot secrets
(`DEPENDENCY_REAUTHOR_APP_ID`, `DEPENDENCY_REAUTHOR_APP_KEY`), and recorded in
the run's summary. A missing owner or secret refuses the bump by name; the
workflow never pushes with its own token and never keeps the bot as author. The
attribution gate judges the result like any other commit.

**While the workflow cannot re-author a bump, a person relands it through
abcd's launch verb**
([iss-2611220952509874](../../../work/issues/resolved/iss-2611220952509874-with-the-dependency-re-authoring-opt-in.md)),
and the workflow's refusal for a missing owner or secret names the sub-verb that does it.
Bare, it asks the forge for the open pull requests a declared bot opened from a
declared prefix in this repository, and lists them; it writes nothing. With a
pull request it fetches origin's default branch and the pull request's branch,
and judges the pull request with the scaffolded script's own `check` mode
against the declaration the default branch stores, so the bound has one parser
and one check: the bot, the actor (the account whose push last moved the branch,
read from the forge's activity record), the prefix, one commit by the bot, and
only the row's files at the row's directory. The script's `rows` mode prints the
parsed declaration, which the listing and the board read. An in-bound commit is
applied onto the default branch's tip as stored by a three-way merge from its
own parent, with git's built-in merge in place of any configured driver and no
working tree written, and committed under the checkout's git identity on the
local branch `reland/pr-<number>`, with a message naming the bot's commit and
`Supersedes #<number>`. A conflict refuses and says to redo the bump with the
ecosystem's own tool; so do a bump outside the bound, a default branch that
already holds the change, a machine identity and an existing branch of that
name. The trailer is `Assisted-by: None`, or the model the caller names, which
an agent's session must name. It pushes nothing and opens nothing, and
names `abcd land` as the next step: it is a person's act, and the workflow never
runs it. While the declaration has no owner, the facilitator's board adds a
`bumps` row naming origin's branches under a declared prefix as last fetched,
from the disk alone ([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)).

It is idempotent and fail-safe: a re-run on current machinery is a no-op
(exit 0), a hand-edited file is refused (exit 1) rather than clobbered unless
the caller confirms, and a structural fault before the writes, a missing declaration or an unknown
kind exits 2 with nothing written.

**How the preview is asked for is the generated appendix's to state**, at the
foot of this chapter, beside every other flag and sub-verb launch takes. Its report is
preview-only, and what it finds changes no exit code (the opening of this
chapter names the cases where it cannot run). It is **not** "ship minus
publish": it runs the same gate suite the cut's render path runs and reports
what that path would refuse on, and it renders the cut the ship's emit step
would derive, but refusing is the cut's. The cut is read from the checkout
root wherever the preview is run, and so is the whole preview: run from a
subdirectory, it reads the same repository as from the root.

## 1. Pre-flight gates

Every gate runs on the preview and on the cut's render path alike, over the one
resolved bundle, so the two refuse on the same findings. The suite runs **all**
of its gates and collects **all** of their findings before anything decides: a
cut that refused on its first finding would hide the rest until the next
attempt. The preview reports each gate as a row in its JSON — a name, a status
(`ran`, `not_armed` where the repository has not adopted what the gate reads,
`not_measured` where the path that rendered it did not measure it,
`not_implemented`, or `host-run`), a one-line measurement, a tier, and the
located findings.

The **hard-fail** gates refuse the release:

- **The secret and PII scan** over the resolved bundle, fail-closed where a
  scanner is unavailable or a file could not be covered.
- **Marker-block sanity** over every shipped Markdown file: a
  `<!-- BEGIN ABCD -->` never closed, an `<!-- END ABCD -->` with no open block,
  or a nested pair, each named with its file and line. A marker quoted in code
  is not a marker.
- **Change narration** over the shipped doc bodies — Markdown under `docs/` and
  at the payload root, the changelog and the release page excepted: a sentence
  carrying "changed from … to" or "migrated from" is named with its file, line
  and text, and so is one carrying "no longer", "renamed … to", "previously …
  now" or "used to", each refused except in the present-state readings it has:
  "no longer" as a comparative ("no longer than one screen"), in a relative
  clause over "is"/"are" ("files that are no longer present"), or in a clause
  a subordinator opens ("retry until the error no longer appears", "if the
  path no longer exists", "branches whose upstream no longer exists");
  "renamed … to" in the purpose form ("the output is renamed to match the
  tag"); "previously … now" with no change verb beside either word and
  "previously" not opening its clause ("Now, as previously noted, …"), where
  the form split at a sentence end ("Previously, the ledger was a flat file.
  Now it is a folder.") is refused as one; and "used to" as a passive or a
  participle ("the token used to authenticate the request is read"), where the
  past habit ("the tool used to print", "until v0.6 the dry-run used to skip
  the tags") is refused. Bare "now" and bare "previously" are present-tense
  prose and pass, alone or together. A pair the words cannot tell apart is
  refused, not passed: the tier is a release gate, and a construct inside
  code, or on a line carrying the docs-lint escape, is exempt, and every
  finding names that escape.
  The changelog is derived from the records
  ([adr-37](../../decisions/adrs/0037-changelog-driven-releases.md)), so the
  remedy is to rephrase the doc, not to move the sentence into the changelog.
- **The dirty tree**: any uncommitted change against `HEAD`, tracked or
  untracked (the local tier excepted), refuses the cut unless the cut is
  given the dirty-tree override. The override is recorded in the pre-flight report with every path
  it carried. A tree whose state git cannot read refuses whatever the flag
  says. The preview has no override, so a dirty tree is on its would-refuse
  list. The cut runs this gate before it writes anything; the render after its
  writes skips it, because by then the cut's own output is on disk. Skipping is
  a render caller's stated choice: a render that states no policy runs the gate
  and refuses a dirty tree.
- **The merge hold** (iss-2610222014550692): every open pull request into
  origin's default branch with auto-merge on or in the merge queue, listed
  through `gh`, refuses the cut unless this copy's live release reservation
  admitted it at the head it now has, an admission the forge's record of
  pushes says the reader pushed (`37-reserve.md`, "Withdrawn merges"); the
  release pull request opened from the checked-out branch is the cut and is not
  judged. A release reservation of this copy's whose lease lapsed before the
  release ended, still holding pull requests withdrawn or admitted, refuses
  the cut too: it holds no merge, and five minutes after the lapse its
  holder's next act ends it and re-arms what it withdrew
  (dcn-2610271926369425, superseding Q1 of dcn-2610230328220298). One that lapsed holding nothing is abandoned, and is
  not named. Withdrawals a later commit on a recent
  release branch dropped are a warning row, `merge-hold-lost`
  (dcn-2610230328242929). A listing
  the forge does not give refuses too, since an armed merge it cannot see may
  be there. The row is `not_armed` where origin is not one repository on
  github.com. The reading is the reservation package's, which the launch
  package cannot import, so the front door registers it; a path with none
  registered reports the row `not_armed`. The archive render that proves a
  committed pin reports it `not_armed` too: it reproduces that pin and cuts
  nothing, and the commit it renders is the one pushed, which a merge armed
  since cannot change.
- **The macOS suite** (iss-2612021227080192), row `macos-suite`: the macOS jobs
  of the latest completed run (by when it was created) of the repository's
  `status.scheduled_workflow` on the default branch that a schedule started or a
  person dispatched, as `39-status.md` ("The latest scheduled verdict") keeps
  them. The suite runs
  nightly and in the release workflow, and before this row a cut learned of a
  red only after its release pull request had merged: on v0.17.0 the nightly was
  red for three days before the cut, and the failed release run then sat unseen
  for 14.8 hours. The row reads only what `abcd status` and the prompt hook's
  refresh kept, and asks the forge nothing itself
  ([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)). A
  macOS job that failed or timed out on its runner refuses the cut, whatever its
  siblings did, and so does one cancelled on its runner with no shard lost
  beside it, since a shard past its `timeout-minutes`, or one stopped by hand,
  arrives cancelled; that line names dispatching the workflow again or re-running
  the job. Such a red under two days old stands until a run that passed on
  `HEAD`'s line comes after it, through later runs with no macOS verdict, through
  later greens off `HEAD`'s line, and through a later ask that failed; once any
  green after it passed on `HEAD`'s line, a later green off it does not bring the
  red back. A green passes only on a commit that is `HEAD` or an ancestor of it,
  read from an ask of the forge under six hours old, with no newer run still going,
  and the row names the run, the commit and the run's age. Everything else is a
  warning that refuses nothing, even under `strict_warnings`, since it says the
  verdict is not known rather than that the code is wrong: red only from jobs no
  runner ever took (GitHub could not give one, or the run was cancelled first,
  and the siblings fail-fast cancelled), jobs that ended with no verdict (skipped
  or neutral), a run that did not succeed with no job on a macOS runner, a green on
  another line of history or naming no commit, a pass asked for over six hours
  before, a run newer than the latest completed one still queued or in progress
  when the forge was asked (as a run whose failed jobs are re-run is: the line
  names it and says the verdict waits for it), no such run in the last 48 hours,
  jobs the forge did not list, and a kept reading that
  is missing, more than two days old, does not read back, or stands after a
  refresh that failed. Every line says how long ago the forge was asked and names
  `abcd status`, which asks again, and the cut prints the warning as well as
  keeping it in its pre-flight report. The row is `not_armed` where the
  repository names no scheduled workflow or the latest run succeeded with no job
  on a macOS runner. The reading is the reservation package's, which
  this package cannot import, so the front door reads it and hands it in; the
  render after the cut's writes does not, and reports the row `not_measured`,
  so a verdict that changed mid-cut never refuses after the release record is
  written.
  The release workflow judges its own commit separately: its `macos-gate` job
  needs each shard of the suite to have passed there, and accepts a passed
  nightly or dispatched run of exactly that commit on the default branch only for
  a shard whose tests never began here, one stood down before it was tried
  included, never over a failure that shard has not passed since
  ([dcn-2612282203107814](../../../work/decisions/dcn-2612282203107814-a-release-accepts-a-macos-suite-that.md)).
- **The installability smoke** at its light tier, and at its deep tier on the
  cut and on a preview that asks for it (below).
- **The payload parity diff**, which refuses only when its baseline cannot be
  read (below).

The **warn** gates surface a concern and refuse nothing, unless the
repository's `.abcd/config/launch-payload.json` sets `"strict_warnings": true`,
which makes each warning a refusal:

- **The documentation audit** is the docs-lint engine over the repository's
  configured doc roots. It reports `not_armed` where there is no
  `.abcd/docs-lint.json`, and `not_measured` where its caller did not measure
  the audit on that path.
- **Hook compliance**: every payload file a hook command invokes is executable
  in the payload, every command handler names a command, and every timeout is a
  positive number. A hooks config that cannot be read or parsed is a concern of
  the row, never a row with nothing to judge.

Two rows report without a tier. The **citation baseline** tallies cited claims
against their receipts and refuses on a broken, unreceipted or overdue one. The
**semantic-receipts** row says whether the cut's approval may be asked (§ 3,
"The sign-off"). It has no judgement of its own: it runs the local run of the
release job's receipt gate, which reads the required reviews from the release
workflow, and repeats its answer, naming each review still owed where the
answer is no. It refuses nothing in the preview. A content commit whose version
is already tagged is no roll of a cut still to be made, so there the row says the
approval waits. The row exists because a preview silent about the receipt gate
once let a one-commit release branch reach a tag and fail-close there
(iss-2608231226342272).

The plain-text preview is a summary: a short warning for each gate row that did
not run (by name), a macOS verdict not confirmed, docs wording warnings and any
other warning; then the secret or PII hits and the other refusals a cut would
meet, the checks that passed, the stale markers and the records in the next cut
(its tag and impact beneath), each with the command that shows it (the scan,
the refusals, the markers, the warnings, the blockers or the cut), and the one
command to run next. The **blockers** part lists the
findings the findings gate would refuse the next cut on, read against the latest
release tag whether or not the cut itself can be read: one row per record id,
marked unfixed, deleted or uncommitted, so that refusal is never first met at
the ship (iss-2612060937498377). A count of blockers is a danger line in
the summary, and blockers that could not be read are a warning; neither changes
the exit code. The full listing is the whole detail: the version, the file count bundled, scan
hard-fails, citations, a line for every gate row that did not run (its name,
its status — `host-run`, `not_armed`, `not_implemented` — and why; the
semantic-receipts row is always one) and whether it would publish, then a
would-refuse-on line per refusal, a warning line per warn-tier concern, and
where its report landed. After the bundle report it renders the cut, under its
own header line, exactly as the ship renders its emit:
the base and derived tags or `REFUSED`, the deciding records, the guard and
findings lines, the records added and removed, the release page's intents,
the targeted intents and every refusal. The full listing also carries a
cut-blockers line. The JSON carries the gate detail, the cut under `cut` (or
`cut_error` when the cut could not be read), and the blockers under `blockers`,
with the anchor `tag` and the `unfixed`, `deleted` and `uncommitted` record ids
(or `blockers_error` when they could not be read).

The **manifest lockstep check** also runs for real on the preview, at its `dev`
polarity over the working tree — the polarity adr-19 requires the committed
manifests to satisfy, which is that they carry no version key — and folds any
drift, or an unreadable version-location contract, into what the preview would
refuse on. A binary or application may commit its version, and the files that
carry one are then held to agreement instead. The preview's refusals are
refusals of the cut only where the cut runs the pre-flight suite, which it does
where the repository publishes its plugin archive; elsewhere the preview says
that the cut does not check them. The rate table's are refusals of every cut
(itd-2612232132490271). The preview's retention plan refuses where the existing release tags
could not be listed or the checkout is shallow, rather than reading an unread or
partly fetched tag set as the whole release set.

The gate suite does not carry a deeper opt-in secret scan, deep credential
verification, or a vulnerability check. The scan layers that do ship enforce a
per-kind severity floor that a repo's config can raise and never lower.

The installability smoke is worth stating in full, because it is the gate that
answers "will this artefact actually install". It resolves **one** declared
surface and then makes two tiers of assertion over it, so a deeper tier upgrades
the assertions and never redefines the surface. The declared surface is the
**union** of two registers, because the plugin-manifest schema defines every
explicit key as declaring entries *in addition to* the convention directory:
the convention register (the command, agent, skill and hook paths a plugin is
expected to carry) and the manifest register (the optional keys in
`plugin.json`). A hook's plugin-root-rooted command adds the payload file it
invokes; the plugin executable itself is install-supplied, so its absence from
the payload proves nothing. Every entry records which register declared it. This
is not the compatibility surface, which records manifest keys and discards
values; installability is the mirror question, over the values.

The **light tier** ships: both manifests and every hooks config the payload
carries parse (a host registers no hook from a config it cannot parse), each
local marketplace source
resolves to a manifest whose name matches the listing (a pinned archive source
resolves to the payload root it is rendered from, and its pin must be an https
`.zip` URL with a 64-hex digest), and every declared path
the payload is responsible for is carried. Resolution reads the resolved bundle,
so a path declared explicitly, by a `plugin.json` key or a hook's command, that
is present in the tree but excluded from the payload fails here. The convention
register lists only what the payload already holds, so a page reached by
convention but left outside the includes yields no entry and no finding; the
guard for the convention directories is `payload_completeness_test.go`, whose
test fails on a command, agent, hook or skill directory present on disk that
the includes neither ship nor withhold with a reason.
`dry-run` reports it; the payload render refuses on it, because the render is
the only step that materialises an artefact.

The **deep tier** asserts, over the same resolved list, that every declared
command, skill and agent page loads. The payload is materialised in a private
temporary tree and the binary re-runs itself there as an isolated child (a
hidden, operator-internal sub-verb), with its working directory, `HOME` and
`TMPDIR` inside that tree and a minimal environment, so anything rendering a page
could write lands in the throwaway copy, which is removed. The child renders each
page's help and frontmatter; a page fails when it is not UTF-8, opens a
frontmatter block it never closes, holds a line no YAML mapping holds or a
duplicated key, renders no help at all, or is a skill without a name and a
description. The frontmatter is read no more strictly than YAML reads it: a
scalar continued on indented lines, plain or quoted, a quoted or non-ASCII key,
and a block closed by the document-end marker `...` all load, and a key spelled
once quoted and once plain is one key, duplicated. The parent refuses a child that ran anywhere but the tree it was
given, and a child that fails or leaves a page unanswered fails the tier. The
tier is opt-in on the preview, by flag, and always on in the cut, where a
finding refuses before anything is written. There is no import check: nothing the
payload ships is imported, so the entrypoint-import half of the original
criterion has nothing to assert.

The **payload parity diff** lists every payload path added, changed or removed
since the previous release, each with its SHA-256, in the preview (always) and
in the cut, which measures against its anchor tag. The preview measures against
the newest release tag, or a tag the operator names; a named baseline that is not
a release tag in the checkout exits 2. The previous payload is read by a fresh
render at the tag in a private temporary clone of the checkout's own objects,
with the tag's own include config, so the diff reads only the disk. The tag's
published plugin archive is read instead only on an explicit ask, a
flag on the preview and on the cut (per
[adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)): each fetch
is announced on stderr and named in the report, the archive is refused unless the
release's own `checksums.txt` vouches for its digest, and a release that
publishes no archive falls back to the render at the tag, saying so. The fetch's
own client honours no proxy or CA override, as the updater's does, without
unsetting any in the process, and the report names every override that was set,
as the updater's receipt does; a fetch that fails names them in its refusal. The two
manifests the release stamps are compared as canonical JSON with their version
keys removed, because the render re-marshals them and the version bump is the
cut's own report; the catalog, which the archive leaves out by construction, is
named as not compared against an archive. A tree whose `CHANGELOG.md` dates no
release and that holds no release tag is a first launch: every path is added and
the report says why, as it does for a tag that declared no payload. A checkout
that cannot read the previous release from its own tags is not a first launch,
and is not measured against an older release — a clone holding no release tag
while `CHANGELOG.md` dates one, a shallow clone, whose tag listing holds only
the tags it fetched, or a fork or mirror whose newest tag is older than the
release `CHANGELOG.md` dates newest. Its baseline is the newest release
`CHANGELOG.md` dates (or a newer tag the listing holds), and the diff refuses by
naming it and both remedies: fetch the tags and the history, or read the
release's published archive by flag, which is then the only baseline, since
there is no tag to render at. The window between a cut and its tag reads the
same way, with the opposite meaning: the dated release is the one just cut and
the newest tag is the right baseline. The preview refuses there too, calling the
release not tagged yet rather than the previous one and naming the explicit
baseline that measures against the release before it; the cut is not blocked,
because it diffs before it writes its heading. A second cut in that window is a
release in flight, and it refuses as one before any pre-flight runs, so it never
names that explicit baseline, which the cut does not take. A baseline that cannot be read is
a named refusal, never an empty diff.

Every preview, and every cut that renders a payload, writes its pre-flight
report (§ 4). The scan gate is side-effect-free with respect to the repo: its
only writes are to a private temporary tree it removes.

## 2. Curated release artefact (default-deny)

The payload is an **include list**, pinned in
`.abcd/config/launch-payload.json`, over one tree. Everything not named is
excluded, along with anything `.gitignore` matches. The list is the only
mechanism that can put a path *into* the release artefact. It is read only as a
regular file of at most 64 KiB inside the repository: a symlink, a FIFO or
device, or a file reached through a directory that links out of the repository
is refused as unreadable. The pinned scripts closure beside it is read on the
same terms, except that its cap is 1 MiB.

The `.abcd/` exclusion is not an entry on a deny list: it is **structural**
(`internal/core/launch/bundle.go`, per
[adr-28](../../decisions/adrs/0028-single-repo-curated-release.md)). No include
entry can promote a denied namespace, so nothing can re-include any part of the
design record or the knowledge store. The release artefact carries plugin code,
never the project's design record.

The lifeboat is not among the excluded tiers, because it is not an in-tree tier
at all: `/abcd:disembark` is read-only over the source repo and lands the
lifeboat at an operator-chosen destination outside it, with its voyage log at
the operator level (adr-35), so there is nothing for the payload filter to
exclude.

The restrictive-licence gate over kept originals is likewise **not this
artefact's gate**. Its real consumer is the lifeboat, the surface designed to
publish curated project memory and provenance. That gate is not built yet,
because disembark packs no memory (iss-2609211905347458), and the shipped
`dry-run` renders no licence verdicts. The release artefact's exclusion does not
keep a kept original private. A commit still publishes one wherever `.abcd/` is
committed, because git does not ignore that folder there. That gate's own
evaluation-input allowlist belongs to its design and is distinct from packaging:
it re-includes files into the gate's own evaluation input, never into the
release artefact. Two mechanisms, never one name.

## 3. Versioning + marketplace

The curated release artefact is the only abcd artefact that carries a semantic
version. Versions are an *output* of cutting a release, never a sequencing input
on the design record: the repo organises work by **phase** (see
[adr-9](../../decisions/adrs/0009-phase-as-product-layer.md)), and a release
number is what falls out when a stretch of that work is published. The brief
and intents carry no version label.

Versioning is **strict SemVer**: the version string is `MAJOR.MINOR.PATCH` with
no leading `v` at the selected version location, and the release's git tag is
`v<version>`. While the version is `0.y.z` the operator surface may still change
between minor versions; `1.0.0` marks the first stable `/abcd:*` surface. The
tag drives identification: what is installed against what is available is
compared through the tagged, released artefact, because the working tree carries
no version at all (adr-19, adr-28).

### Bump-tier rule

The version is derived from the impact the shipped records declare, and the
tier and its reason are recorded so every published version is traceable to
*why* it bumped.

| Strongest impact in the cut | From `1.0.0` | Before `1.0.0` (`0.y.z`) |
|---|---|---|
| `breaking` | **Major** | **Minor** |
| `additive` | **Minor** | **Patch** |
| `fix` | **Patch** | **Patch** |
| `internal`, or no record at all | no release (`empty-cut`) | no release (`empty-cut`) |

An intent's impact (adr-31) is required at the close that moves it to
`shipped/`: the spec verb's close refuses to ship an intent that records none
when none is given on the close, and moves nothing
(`internal/core/intent/lifecycle.go`),
and the record lint's `intent_impact_valid` rule flags an intent in `shipped/`
without one. Before that close the field may be absent, since a draft or a
planned intent can still be unjudged; wherever it is set, its value is checked
in every bucket, by the same rule, which flags a value outside the enum and
`internal` on an intent (`internal/core/lint/lint.go`). An issue declares its
impact when it is resolved, which the capture verb's resolve refuses without. At release, the cut gathers the records that entered
or left `intents/shipped/` and `issues/resolved/` since the previous release tag,
leaving out an entering record whose `shipped_in:` names a release tag the
previous tag already reaches, since that release carried its work; a value that
names no such tag keeps the record in (`internal/core/changelog/shipped.go`),
takes the highest-severity impact among
them (`internal/core/changelog/impact.go`), and applies the table above
(`DeriveNext`, `internal/core/changelog/version.go`). The records' declared
impact is the only input: nothing derives a version from commit messages. A cut
whose strongest impact is `internal`, or that holds no record, derives no
version and is refused as `empty-cut` (`internal/core/release/emit.go`). No set
of records derives `1.0.0` from a `0.y.z` base.

### Refusal kinds

A cut that cannot proceed is **refused under a named kind**, and the kind is the
wire format both front doors emit (`internal/core/release/emit.go`). Every one
is fail-closed: the cut stops rather than deriving a number or a changelog that
would be wrong. There are thirteen, and an operator sees them as
`refused (<kind>)`.

| Kind | Raised when |
|---|---|
| `no-release-tag` | there is no immutable base to measure the cut from: no release tag, in a repository that may have released. One that never released (no tag of any name, a full clone, and a `CHANGELOG.md` whose one `## ` heading is `## [Unreleased]`, with no version number in any heading) is cut from `0.0.0` over every record in the terminal folders |
| `release-in-flight` | the newest changelog heading is ahead of the newest tag, so a release sits between its merge and its tag; the reason says what tags it in this repository |
| `unlabelled-record` | a record the cut adds carries no valid impact |
| `uncommitted-records` | a record file in a terminal folder (`intents/shipped/`, `issues/resolved/`) differs from HEAD, where the cut reads it, so a spec close or resolve left uncommitted would be missing from the cut; every path is named, and no override waives it |
| `stale-intent` | an intent in `planned/` whose every realising spec has closed: it has at least one, and none is still open, so the record never moved to `shipped/`. A planned intent with one spec closed and another open is a partial delivery and is not refused |
| `surface-guard` | the surface guardrail failed, or could not compare |
| `unfixed-finding` | a consequential finding this cycle captured is still open, or one it raised to that grade or reopened, with no recorded decision to defer it; or an open issue record that differs from HEAD, where the gate reads the ledger, at any severity, every path named and no override waiving it |
| `deleted-finding` | a consequential record the anchor held in `open/` is in no status directory at HEAD: the cut removed the finding instead of answering it |
| `unlanded-reference` | a record's prose cites a record the tree being cut does not hold: a pending reference record-lint accepted while its record was in review, or a forward-looking marker's, whose record never landed; every citing line is named, and the remedy is to land that record or correct the reference (iss-2611031731385043) |
| `doc-fidelity` | a surface the binary ships that no brief chapter names, whatever the cut ships; or, where the cut ships an intent, the brief lags the surface it delivered or no saved docs review names the commit being cut ([`10-docs.md`](10-docs.md), itd-60) |
| `refusal-codes` | a refusal code the last release's ledger lists is missing from the ledger at HEAD, or a code it lists as retired is live again; every code is named, and the remedy is to restore the code in the registry, marked retired where its refusal is gone, or to give a changed refusal a new code ([`41-explain.md`](41-explain.md), adr-2610301638558260) |
| `no-changelog` | there is no `CHANGELOG.md` for the ingest to write the dated section into; one holding the line `## [Unreleased]` is enough, and in a full clone with no tag of any name it makes the cut a first release |
| `empty-cut` | nothing user-facing shipped, so there is no release |

`release-in-flight` is the one an operator meets most often outside a release
window, because it fires on any tree whose changelog has been rolled and not yet
tagged.

**Surface-diff guardrail.** The cut snapshots the command, flag and manifest
surface and compares it to the previous release. A removed or altered surface
with no breaking intent in the release fails the launch under `surface-guard`: a
mislabelled impact cannot ship a compatibility lie. The snapshot also records each
verb's help group and block (itd-146) and its sentence (itd-2609212113220149).
A regroup or a rewording is not a break, so the diff never reads them, but a
binary whose placement or sentence disagrees with the snapshot committed at
`HEAD` is refused as stale, and the refusal names each moved verb and each
reworded sentence.

The guardrail is armed only where a command snapshot is kept: HEAD's tree or some
release tag's carries one. Only abcd's own tree writes it, so in any other
repository the verdict is `not_armed`, the cut goes on, and its report says that
a change to a command surface was not checked and that each record's declared
impact decides the version (iss-2611060809192132). A snapshot missing on one side
only is still refused.

**Refusal-code guardrail.** A refusal code is a promise once a release has
carried it ([adr-2610301638558260](../../decisions/adrs/2610301638558260-a-published-refusal-code-is-never.md)).
The cut reads the ledger of codes (`.abcd/development/release/refusal-codes.json`)
at the previous release's tag, the way it reads the surface snapshot, and
compares it with the ledger committed at `HEAD`. A code the tag's ledger lists
that `HEAD`'s does not, or one it lists as retired that `HEAD`'s lists as live,
fails the launch under `refusal-codes`, naming every such code. A tag whose
tree carries no ledger passes: that release carried no code to keep.

**Unfixed-findings guardrail.** The cut and its read-only preview in
the launch preview both ask one further question of the cut: of the findings outside
the **standing backlog**, is any of them consequential, still open, and unanswered? A cut that
carries one is refused, and a refused cut carries no derived version at all.
The gate fired on this release's own first cut, so it is live behaviour rather
than a design target.

- **What counts as standing backlog** is read from the anchor tag's tree: the
  records it held in `open/` under a grade that already held a cut, keyed on the
  record id. The id survives a re-slug and an edit, which a path does not, so such
  a record stays backlog however its file has changed, unless it was `major` there
  and is `critical` now. Every other open record is the cut's to answer: one first recorded since the tag, one raised to a blocking
  grade since, and one the tag held in a terminal folder that has been reopened.
  The refusal marks the raised and the reopened ones. The standing backlog is out
  of scope by construction: a gate that blocked on it would refuse every release until the
  whole ledger was drained, which is how a gate gets switched off rather than
  satisfied.
- **What blocks** is a severity of `major` or `critical`, and also a severity
  that is absent, misspelled, or outside the ledger's enum. An unreadable grade
  has not been judged, and "not judged" must not read as "not serious".
- **An uncommitted open record** refuses under `unfixed-finding` too, at any
  severity. The gate reads the ledger at `HEAD`, so an issue record under
  `open/` that differs from `HEAD` (an uncommitted edit, waiver or regrade, a
  capture, a removal) is a finding it cannot judge; the refusal names every
  such path, and no override waives it. It is a refusal entry of its own,
  raised beside an unfixed or deleted finding's when either is present too, so
  one run names every reason, each once; the findings line counts the paths.
- **The waiver** is the frontmatter pair `deferred_after` plus
  `deferral_reason`, both schema-accepted keys, written by the ledger's deferral
  verb ([`06-capture.md`](06-capture.md)). `deferred_after` names the cut's
  **anchor** tag, not the version being derived, which is what makes a waiver
  single-use: the anchor moves at the next release and every waiver written
  against the old one lapses, so a deferred finding is re-asked rather than
  forgotten. Half a waiver does not stand.
- **What the render shows.** Every render of the cut, in the launch preview and
  in the ship, carries a findings line (the verdict, the count of unfixed findings and
  the anchor they were measured from, and the count deferred), then one line per
  waiver naming the record, its severity and its stated reason. A deferral an
  operator cannot see in the report they actually read is indistinguishable from
  having ignored the finding, which is the thing the waiver exists to be the
  opposite of. The whole verdict is on the cut's JSON.
- **The four routes out**, in the order the refusal states them: fix the defect
  and resolve its record inside the cut; record the decision not to fix it with
  the capture verb's wontfix, which clears the gate with no special case because a
  wontfix carries a reason and is the cited non-action the rule asks for; defer
  it out loud with the waiver pair; or re-grade the record honestly when the
  severity was wrong in the first place. The gate asks only whether the record is
  still open at `HEAD`, so deleting it outright clears the gate as well. That is
  a hole, not a fifth route.

**Pending-reference guardrail.** A record is cited by id, never in words, even
while the record it cites is still in review on another pull request, and
record-lint accepts such a citation as a pending reference rather than refusing
it ([`../05-internals/06-lint.md`](../05-internals/06-lint.md), section 1.2). The
cut is where it must have landed (iss-2611031731385043), so the cut reads every
record's prose citations exactly as `prose_citation_resolves` reads them, with
no forge and nothing pending (`lint.AuditReferences`):

- **What refuses.** A citation of an id the tree being cut does not resolve,
  that the baseline does not carry and whose line carries no illustrative
  marker, refuses the cut under `unlanded-reference`, whether record-lint
  accepted it as pending or its line carries the forward-looking marker. No
  release ships a citation to a record that never landed. The refusal names
  every citing line (`file:line cites <id>`) and its records, and the way out is
  to land the record it names, by merging the pull request that carries it, or
  to correct the reference.
- **What is left standing.** An illustrative number is not a citation. A
  baseline entry is the record's own ruling on one id, with its class and
  reason, and the baseline drains by its own ratchet: a cut that refused on it
  would refuse every release until a separate ruling was made, the standing
  backlog's reasoning above.
- **What is reported.** A forward-looking marker whose every cited record is now
  in the tree is reported for removal (`references.stale_markers` on the cut's
  JSON, one `stale marker:` line each in the full listing, their count in the
summary) and refuses nothing, so a
  pending citation can still be told from a dead one. The audit travels on a
  ready cut and a refused one alike (`references.unlanded`).

### Where the version is written

The cut writes the version into **the selected version location**, never a
hard-coded manifest. The location is read from the decision artefact
`.abcd/config/version-location.json` as a manifest path plus a JSON pointer (see
[adr-19](../../decisions/adrs/0019-plugin-json-version-carve-out.md)). The
shipped lockstep checker fails closed when that artefact is missing or
malformed, and a blocked decision has no schema-valid location, so
version-writing refuses and the escalation stands. Concretely, the cut:

1. Stamps the bumped version into the **release artefact** at the selected
   location. The manifest renderer reads the decision artefact and never parses
   a location string.
2. Leaves the **working-tree** manifests unversioned. The version is
   single-sourced in the cut artefact, so the repo's committed manifests carry
   no version and there is nothing to keep in sync on the working-tree side.
3. Records the version and changelog entry in the artefact's copy of the
   marketplace metadata, at the one canonical `.claude-plugin/marketplace.json`,
   never a root-level copy; the committed catalog is not written. **Later
   phase** ([adr-20](../../decisions/adrs/0020-manifest-version-lockstep.md)):
   that entry conforms to a schema, validated programmatically by this step.
4. Stamps nothing else. Those two locations are the whole of it, and the render
   names both, so there is no third place for a version to drift out of step.

### The pinned plugin archive

A release publishes its plugin as one zip, `<plugin>-plugin-v<version>.zip`,
and the committed catalog names it:
`{"source": "archive", "url": "<repository>/releases/download/v<version>/<name>", "sha256": "<digest>"}`
([adr-2609231048308186](../../decisions/adrs/2609231048308186-the-catalog-pins-the-latest-release-s.md),
amending adr-19 and adr-20 on the 2026-09-23 ruling). The harness downloads the
zip and refuses it when the digest differs, so an install or update at the tip of
`main` receives the latest cut release, stamped with its version and
fingerprinted — not the unversioned working tree.

- **Pinned only on the declaration.** The cut renders the archive, and the
  move pins it, only when the
  version-location contract declares `"publishes_plugin_archive": true`, the
  statement that the repository's release workflow uploads the archive; abcd
  declares it. The contract alone does not count: the workflows the scaffolder
  renders for a managed repository upload no archive, so a catalog pinned there
  would name an asset nothing publishes. Without the declaration the catalog is
  left untouched and the cut's report says so; a declaration that is not a
  boolean is refused before anything is written.
- **Moved only once published** (iss-2612040956085416). The cut renders the
  archive from its tree to report its address and digest, and refuses a payload
  with uncommitted changes first, but leaves the catalog naming the previous
  release's archive. The release workflow renders the archive from the tagged
  commit, in `verify` before anything is built and in the publish job on the
  bytes that ship; each passes a catalog naming the previous release's archive
  of this repository (or exactly this archive), refuses an older release's,
  and binds the address to the repository it runs in, since `plugin.json`'s
  `repository` names another one after a rename, a transfer or a fork. Once
  the Release is published, the move refuses a tag whose commit is not on the
  first-parent line of the checkout's HEAD, or cannot be shown to be (a
  shallow checkout), before anything is rendered, fetched or written: whoever
  may push tags can put one on any commit. Where pull requests land as merge
  commits, a commit that arrived inside one is not on that line; where they
  land by rebase or fast-forward, every commit of a pull request is on it and
  passes. HEAD, not the default branch, so a maintenance branch pins its own
  releases; which branch is checked out is not judged, so a tag on the
  first-parent line of neither the default branch nor a maintenance branch is
  one nobody pins. The move then
  renders the archive from the tag's tree in a private clone, fetches the
  release's `checksums.txt` and archive, refuses unless the served archive, its
  checksum and the render all agree, and pins the address and the render's
  digest, so the catalog's digest answers to the tagged tree and never to the
  release page alone. A
  repository's first archive release has no previous pin: the gate's refusal
  prints the address and digest to pin by hand. That change lands
  through the merge queue like any other, because the release run pushes to no
  branch and its commit would carry a bot author the attribution gate refuses.
  The archive is reproducible by construction: sorted entries, stored
  uncompressed, one fixed timestamp, modes normalised to 0644 or 0755.
- **The catalog is left out of the zip.** It is the file that names the zip's
  digest. The stamped marketplace version and changelog entry (points 3 and 4
  above) therefore live in the staged payload, where the lockstep proves them,
  and not in the published artefact; the published version is the archived
  `plugin.json`'s.
- **Published with the binaries.** The archive is checksummed into
  `checksums.txt`, covered by the build-provenance attestation, uploaded, and
  after publication downloaded fresh, attestation-verified and byte-compared.
- **No window.** The catalog on `main` names only an archive a release already
  serves: between a ship's merge and the move, and after a release run that
  failed, an install or update gets the previous release, never a 404. The cost
  is a second, small change after each publish, and until it lands an update
  reaches the previous release rather than the new one.
- **The harness floor.** An archive source needs Claude Code v2.1.224 or later;
  older harnesses fail to install it, and very old ones fail to load the
  marketplace. The install instructions and the release notes state the floor.
- **Contributors** load the plugin from their own checkout rather than through a
  second catalog entry (`.github/CONTRIBUTING.md`).

**Anti-drift.** The two manifests in the artefact describe one release, so the
version at the selected location and the marketplace entry must agree. A
read-only lockstep checker proves this over the path list adr-20 records, and a
half-state is drift. The cut's bump step runs it against the staged artefact at
the **public** polarity and refuses to publish on drift; the **dev** polarity
runs in `dry-run` over the working tree, asserting the committed manifests carry
no version key. The checker also has a front door of its own, read-only, over
any tree a person holds at the polarity they choose (a marketplace install or a
release source archive at public, a checkout at dev), exiting 0 consistent, 1
drift with a line per field, and 2 when an input cannot be read. The checker
has no bypass flag, and adr-20 records that a dirty-tree override must not
bypass manifest consistency.

The release commit message format — carrying the bump tier and its reason — is
a **full-cut design target** (itd-72). The shipped cut never
commits, and no shipped path produces that format; the release cuts made so far
use hand-written prose.

### Release cut and retention

Every cut is designed to make one released snapshot: the release
commit, the `v<version>` tag on it and, on the tag, a published GitHub Release
with SLSA provenance attached to the artefact (adr-28). The version lives only
on the tag and in the cut artefact, and the marketplace changelog entry only in
the staged payload's copy of the catalog.

Retention is **newest-per-line**: each `MAJOR.MINOR` line keeps only its newest
release, so by design shipping a patch removes the superseded patch and its
Release assets, while shipping a new minor keeps the previous line's last release as
that line's terminal snapshot. Three safety rules bound the prune: the release
just published is never pruned; pruning refuses outright if a release newer than
the one just published already exists, because that is an out-of-order ship a
human must resolve; and only release tags and Releases are pruned, never git
history. The launch report is the durable record of every launch including
pruned ones, so deleting a release tag never deletes the evidence a launch
happened.

A prune is a destructive, outward-visible act, so the design has the cut report
exactly which release it removed, or why it refused. **Removal itself is a
full-cut design target** (itd-70). What ships today computes the decision and
renders it — which releases a line keeps, which the plan would prune, and the
reason a refusal stands — and stops there: no shipped path deletes a tag, a
release or an asset, so the plan is a statement of intent a person still carries
out.

### The release hold

A cut is held against other sessions' merges by a reservation of the release,
`rel-vX.Y.Z`, which every other session's land step reads (itd-2609151838312703
C7 and C8, spc-2610150728396006 step 4, resolving iss-2609091037191879; the
subject is in [`37-reserve.md`](37-reserve.md), the fence in
[`27-implement.md`](27-implement.md)). It guards the one hazard of release day:
a change merging between the release pull request's merge and its tag, which
can then be published without a reviewer having read it. The release job judges
the receipts by the commit they name, and a release run that fails or is
replaced before it tags leaves a later push's run to tag the newer commit.

The cutting session takes the hold itself, with `abcd reserve rel-vX.Y.Z`,
before the cut's first step, and the ship sub-verb neither takes nor releases it.
Three facts decided that, with the least change:

- The tag is not pushed by abcd: it is pushed after the release pull request
  merges, by the `auto-release.yml` workflow where the repository has the one
  abcd writes and otherwise by the person, when no abcd verb is running, so
  there is no moment in the ship sub-verb to release the hold "at the tag". The hold ends by
  itself instead, once the tag is on origin as last fetched, so no step has to
  remember to release it.
- The ship sub-verb's emit step writes only its timing line and its ingest step writes the
  checkout alone; neither touches the network except through an explicit flag,
  and invariant 7 names the verbs whose meaning is a fetch or a push of the
  reservations. A push from it would change what the verb means,
  where the reservation verb already means exactly that push.
- The ship sub-verb runs in repositories with no remote named origin and many
  times in one cut (an emit step is a preview, and a refused ingest is
  recomposed and run again), so a hold taken there would be taken, retaken and
  renewed by steps that are not the start of a cut.

The hold lasts a day unless a shorter lease is named, and the cutting session
renews it by running the same command again from the same copy at each stage
of a slow cut; without a renewal nothing holds past a day from its claim, or
from a copy's first fetch of one claimed ahead of that copy's clock. A cut
abandoned before its tag is released by its holder, or lapses within the day.

The hold stops a merge from being armed, and the reservation withdraws every
merge armed or queued before it, recording each, so the cut starts from a
frozen branch; the cutting copy admits one through the reserve verb, and the rest are re-armed in their own form, pinned to their
withdrawn heads, once the release ends: on its holder's release, or its tag on
origin, or five minutes after its lease lapsed, by its own person's next act
(`37-reserve.md`, "Withdrawn merges"). The
hold comments on each pull request it withdraws, admits and re-arms, or leaves
for its owner, one fixed sentence naming the release (dcn-2610230833367984).
The merge-hold gate (§ 1) refuses the cut while any merge the reservation does not
account for is armed, so the cut's runbook (`commands/launch.md`) has the
cutting session run the preview again just before it merges the release pull
request, and tell people working in the repository by hand to hold.

The reservation is also the cut's freeze (iss-2612022218224985,
dcn-2612022235359298, dcn-2612022305274369). It notes in the cutting copy's
local tier the commit origin's default branch names as its own fetch left it,
which stands until the cutting copy releases the reservation or finds it
released. Only a reservation made afresh takes one: a renewal, a take-over or a
cut resumed after its lease lapsed keeps the note its copy holds, and a
take-over into a copy that holds none takes none, so a cut resumed there is
never refused for the branch it was already cut from (dcn-2612030049145636).
The ship sub-verb names the freeze and the time since it, or says that this
copy holds none and judges the cut against none, and its roll, the practice run
included, refuses a cut whose base on the default branch (the merge base of HEAD
and the branch the freeze read) is any other commit, and a noted freeze it
cannot read or judge, unless the operator refreezes the cut and says why; the
report carries the reason (dcn-2612030049215303). The freeze judged is the one
noted for the release the cut derives, the tag the ingest holds the composed
payload to, never a tag read out of the payload; a cut the derivation cannot
make is refused before anything is written. Releasing and reserving again,
offered for a note that cannot be read, takes a new freeze at the default branch
as it stands then and drops the old one with no reason recorded. The judgement never fetches:
it reads the branch as this copy last fetched it and names that commit. Read
stale, the branch can pass a cut that took later default-branch commits by a
route that left the tracking branch where it was, and can refuse a cut on the
freeze only in a copy that last fetched before the freeze; a fetch before the
roll ends both, and the named commit shows either (dcn-2612030049145636). A note's branch must be a
plain remote-tracking branch name, never a revision expression. The v0.18.0 cut
set for 01:00 waited until 04:07 for two pull requests because nothing named
the commit it was cut from: with the freeze, a pull
request open at the freeze waits for the next release, and a cut that takes it
says so. The emit step refuses nothing on it, so the cut it previews stays
readable, and a copy with no note cuts as before, since the note is this copy's
alone and a pushed field an older peer's binary does not know risks the
reservation reading as unreadable, which holds every merge.

The hosted release run reuses no test result: its test steps pass `-count=1` on the
tree being tagged.

### The sign-off

A cut is approved before its release pull request merges, and the approval is
asked for last: once the local run of the release job's receipt gate passes on
the head to be merged (iss-2612281624101979). Every review the release workflow
requires, in abcd's own repository both docs reviews, then has a passing receipt
naming the content commit, and nothing it reads has changed between that commit
and the head. Where a review ran after the approval, its corrections each needed
the reviewers again. A later commit that changes what a review reads makes that
review owed again. An owed review holds back the approval alone: the reservation
is taken, renewed, taken over, admits and is released as it would be with none
owed.

abcd asks for the approval through no command. It stands in the release-day
steps of `commands/launch.md`, in the checklist the emit step ends with and in
the preview's semantic-receipts row, so nothing stops the question being asked
early.

The approval is the person's. Where the person has given a repository a standing
permission to release while the technical facilitator is on auto, recorded in
that repository's own rules and naming it, the session takes the step itself on
the same condition and tells the person when the release is out, or that it
slipped. `commands/launch.md` says how the permission is read: from origin's
default branch at the time, never from the checkout. abcd reads no such
permission and grants none, so auto alone is not one, and with auto off the cut
waits for the person. abcd's own repository holds that permission.

## 4. Reports

Every preview, and every cut that renders a payload, writes a pre-flight report:
`preflight.json` and `preflight.md` in a directory of its own under
`.abcd/.work.local/logs/launch/`, named for the run's instant, in the gitignored
local tier (per the iss-36 and iss-56 adjudication resolved as iss-73). The
report carries the mode (preview or cut), the verdict, every refusal, every
warning, every gate row, the dirty-tree override with the paths it carried, and
the parity diff and the deep smoke tier where the run made them, and every
planned intent that names a release it must land by, under *Targeted, not
shipped* (itd-2609212103572513): the preview, the cut's emit and its ingest list
the same intents in their human and machine-readable output too, and none of
them refuses on one. The ingest moves every target the cut passes (`next`, or a
tag at or below the derived version) to `next`, whatever the following release
is numbered (the product thinker's ruling BS1 of 2026-09-29), rewriting the
record in the write that rolls the changelog and naming the move in one line
under the dated section's notice (`changelog.TargetMoveNote`), which the site's
release stamp passes over because the line names intents the release did not
ship. The cut's emit names those moves before anything is written
(iss-2610020718369838): its machine-readable cut carries them as
`target_moves` (`id`, `path`, `from`), and its human render marks each moved
intent's targeted line as moving to `next`, while a target past the cut keeps
its line unchanged. The ingest moves exactly the list the cut carries, so the
dry run and the write cannot disagree, and a refused cut derives no version
and names no move.
A refused cut writes its report too, and the refusal names where it landed. The
preview's JSON carries `report_path`, the cut's `preflight_report`. A detector
fails the build if any non-test Go source under `internal/` so much as names the
retired runtime location.

Every phase of a cut that abcd runs is also timed (iss-2612170911480630). Each
phase appends one line to `.abcd/.work.local/logs/launch/cut-timing.jsonl` in
the main checkout, so a cut made in a linked worktree outlives the worktree.
The phases are the preview, the emit step, and the ingest step's pre-flight,
release record and payload render. Each line holds the phase, its start, its
end, whether it was refused, and the cut's base tag, the newest release tag,
which names the cut before any version is derived. A practice run times
nothing. The steps abcd does not run, from the docs review to the publish, are
not timed; the gaps between the timed phases hold them. A failed timing write
is one line on stderr, never a refusal. `abcd reflect` shows the release's cut
beside the previous release's (`09-reflect.md`).

## 5. Bootstrap exception

The first release cut of abcd itself is a manual tag and GitHub Release: the
machinery a scaffolded repo inherits cannot cut the release that first publishes
it.

`commands/launch.md` documents the publishing chain rather than deferring it.
Its release-day runbook walks the two semantic passes, the local gate proof, the
sign-off (§ 3, "The sign-off"), the release pull request and its merge, the tag
(automatic where `auto-release.yml` is there), the
build-checksum-attest-publish step, which pauses for an approval only when the
repository's `release` environment carries a reviewer (abcd's own is set to
carry none, adr-2610281718537125), the site deploy that follows it in the same run, and the
post-release check. What stays a design
target is abcd's own publishing **automation** (itd-72): the shipped cut
neither commits, tags, nor publishes, so every step past the changelog heading is
performed by CI and by whoever is cutting, a person or the session cutting for
them.

## 6. Acceptance

- **Given** any abcd-aware terminal, **when** the user runs bare `/abcd:launch`,
  **then** the dispatcher shows current launch readiness, the available
  sub-verbs, and suggested next actions, and mutates nothing. **Not built:** the
  shipped bare `abcd launch` refuses with exit 1 and a hint to ask for the preview,
  and the shipped plugin command runs the dry-run preview directly.
- **Given** a clean tree with a deliberate PII fixture inside the resolved
  artefact, **when** the preview runs, **then** the report-only gate prints that
  it *would* refuse on that finding, naming the offending file and line, still
  exits 0, and writes no artefact beyond its pre-flight report and its timing
  line. **When** a cut
  that renders a payload runs on the same tree, **then** it refuses before it
  writes anything.
- **Given** a clean tree, **when** the preview runs, **then** the report lists
  exactly the include and exclude manifest of [§ 2](#2-curated-release-artefact-default-deny)
  with no surprises, and no artefact is written.
- **Given** only fix-impact intents shipped since the last release, **when**
  the cut runs, **then** the bump tier is patch and the next patch version is
  written into the **release artefact** only, at the selected version location
  and in the artefact's copy of the canonical marketplace manifest, the
  working-tree manifests staying unversioned.
- **Given** a repository whose version-location contract declares
  `"publishes_plugin_archive": true` and a clean payload, **when** the cut writes
  the dated heading, **then** the catalog still names the previous release's
  archive, the cut reports the new archive's address and digest, the
  working-tree manifests stay version-free, and the archive gate on the
  resulting commit passes the previous pin and exits 0; **given** the release
  then serves the archive its tagged tree renders and a matching
  `checksums.txt`, the post-publish move pins the catalog to that address and
  the render's digest, before it does, exits 1 and writes nothing, and given
  served bytes the tagged tree does not render, refuses and writes nothing
  even when `checksums.txt` agrees with them. **Given** a catalog left on a
  release older than the previous one, the archive gate exits 1. **Given** a catalog moved to this release with a digest
  the commit does not reproduce, the archive gate exits 1, names both
  digests, and leaves no archive behind; **given** an uncommitted payload
  change, the cut refuses before writing anything. **Given** the contract
  without the declaration, the cut leaves the catalog byte-identical and reports
  it as not pinned. **Given** a pinned address under another repository than the
  one the gate is bound to, the archive gate exits 1 and leaves no archive
  behind.
- **Given** at least one additive intent and no breaking intent, **when** the cut
  runs, **then** the tier is minor (patch before `1.0.0`) and the launch report
  names the intents that drove it. **Given** any breaking intent, the tier is major
  (minor before `1.0.0`) and the report names it.
- **Given** a command, flag or manifest surface removed or altered since the
  previous release with no breaking intent in the release, **when** the cut runs,
  **then** the surface guardrail fails the launch, the mislabel is reported, and
  nothing is published.
- **Given** an issue record captured, raised to a blocking grade or reopened since
  the anchor tag, graded major or
  critical (or carrying no readable grade), still open and carrying no standing
  waiver, **when** the cut or the preview runs, **then** the cut is refused under
  `unfixed-finding`, the refusal names every such record with its grade and path,
  no version is derived, and the findings line says how many were counted and
  from which anchor.
- **Given** an issue record the anchor tag held in `open/`, graded major or
  critical (or carrying no readable grade), and present in no status directory at
  HEAD, **when** the cut or the preview runs, **then** the cut is refused under
  `deleted-finding`, the refusal names the record with the grade and path the
  anchor held and says it is in no status directory, and the three dispositions —
  a move to `resolved/`, a move to `wontfix/`, a re-slug inside `open/` — each go
  on clearing the gate, because each leaves the record in the ledger.
- **Given** the same record carrying a waiver anchored to that cut's anchor tag
  and a non-empty reason, **when** the cut is emitted, **then** the gate passes
  and the render carries a deferred line naming the record, its severity and its
  reason — and the same record blocks again at the next release, because the
  anchor has moved and the waiver has lapsed.
- **Given** a prior release of the same line exists, **when** the cut publishes
  the next one, **then** the superseded release's tag and Release assets are
  removed, the removal is named in the launch report, and the last release of
  every other line is untouched. **Given** a release newer than the
  just-published version already exists, the retention step refuses to prune
  anything and records the refusal reason. *(Not built: only the preview renders
  the retention decision and stops before any removal; removal is itd-70's.)*
- **Given** a documentation-auditor or hook-compliance warning, **when** the
  preview or the cut runs, **then** the warning is shown and refuses nothing;
  **given** `"strict_warnings": true` in the launch-payload config, the same
  warning refuses.
- **Given** findings in several gates at once, **when** the preview or the cut
  runs, **then** every one of them is reported in the one pass and in the
  pre-flight report.
- **Given** shipped records since the anchor tag, **when** the preview runs,
  **then** it renders, beside the bundle report, the cut the ship would
  emit: the derived version and deciding impact, the records, and the guard and
  findings verdicts, in text and in its JSON; **given** a cut that
  refuses, the preview renders the refusal and its exit is unchanged. **Given**
  the retired changelog verb, the binary refuses it as an unknown command, and
  the note names the preview.
- **Given** a previous release tag, **when** the preview or a cut that renders a
  payload runs, **then** the report lists every payload path added, changed or
  removed since that tag's payload, each with its SHA-256; **given** no previous
  tag, every path is added and the report says why; **given** a named baseline
  that is not a release tag in the checkout, the preview exits 2 naming it.
- **Given** a declared command page that resolves on disk but whose frontmatter
  never closes, **when** a cut that renders a payload runs, **then** the deep
  smoke tier, rendering every page in an isolated subprocess rooted at a
  materialised copy of the payload, names the page and the cut refuses before
  writing anything; the preview reports the same finding when asked for
  the deep tier.
- **Given** a dirty working tree, **when** a cut that renders a payload runs,
  **then** it refuses before writing anything and names the uncommitted paths;
  **with** the dirty-tree override it proceeds and its pre-flight report
  records the override and every path it carried.

**Model-tier routing.** Both steps of the cut dispatch the changelog composer,
and each resolves the model-tier route (itd-2609170822093401,
spc-2609180535002478) of the agent it dispatches before anything else runs,
through the shared resolver (`internal/core/oracle` over
`internal/core/layered`): the invocation's routing override, which the appendix
lists and which names one agent as `<agent>=<tier>[@<connection>][?k=v,...]`,
over the repository's `.abcd/config/oracle-routing.json`, over the machine's
`~/.abcd.noindex/oracle-routing.json`, over the bundled proposal, which applies only
once a table is accepted. The emit step's result carries the request block when
the cut is ready: a `routing` member in the JSON and a `routing:` line in the
text, naming the tier, the fan-out bound, the deciding layer and its origin, the
override, and the leg. The ingest step's result carries the receipt. A step no
configured provider can serve at its tier goes to the harness with the tier
named in its request, and one stderr line says so. The receipt is a `route`
member in the JSON and a `route:` line in the text, carrying `tier_asked`,
`connection_tried`, `connection_used`, `fallback_reason`, `override`,
`settings_sent`, `model_reported`, `provider_call` and `unpinned`;
`model_reported` is empty on this step: the changelog payload contract has no
`model` key, and a payload carrying one is refused as `unknown-field`. A routing table that cannot be read, an override naming an agent this
invocation does not dispatch, a tier outside `local`, `economy`, `frontier` and
`host-decides`, or a connection this machine has not configured exits 2 before
anything is written. With no table accepted and no override, the step asks for
`host-decides` on the harness and no stderr fallback line is printed; the
`routing:` line of a ready emit still reports `host-decides`, decided by
`none`, via `harness`, and the ingest's `route:` line still reports
`host-decides` asked and `harness` used.

**A composer routed to a provider runs there.** When the person's
`oracle.roles.release-changelog-composer` points at a provider, the emit step of
a ready cut sends the emitted cut there with the composer's prompt, ingests the
answer as the ingest step would, and returns the ingest's result with the
dispatch's receipt. A provider that holds a key takes only self-contained agents
under ruling DR5 of 2026-09-29, and the composer reads records at their paths,
so on such a provider the emit exits 2 before anything is sent. A provider that
could not be reached leaves the step to the host with one stderr line. A
changelog payload the host composed while the composer is routed to a provider
is refused at exit 2; an override to `host-decides` keeps one run on the
harness. A dispatched cut stages no release payload directory.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd launch`

Sub-verbs: `abcd launch archive`, `abcd launch manifests`, `abcd launch pin`, `abcd launch receipts`, `abcd launch reland`, `abcd launch scaffold`, `abcd launch ship`, `abcd launch smoke-pages`.

| Flag | Type |
|---|---|
| `--baseline` | string |
| `--deep-smoke` | bool |
| `--dry-run` | bool |
| `--fetch-baseline` | bool |
| `--list` | bool |
| `--show` | string |

### `abcd launch archive`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--out` | string |
| `--repository` | string |
| `--tag` | string |
| `--verify` | bool |

### `abcd launch manifests`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--root` | string |
| `--tree` | string |

### `abcd launch pin`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--tag` | string |

### `abcd launch receipts`

Sub-verbs: `abcd launch receipts write`.

| Flag | Type |
|---|---|
| `--carry` | string |

### `abcd launch receipts write`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--fix` | stringArray |
| `--read` | string |
| `--return-json` | stringArray |

### `abcd launch reland`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--assisted-by` | string |

### `abcd launch scaffold`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--confirm` | bool |
| `--dependency-reauthor` | bool |

### `abcd launch ship`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--allow-dirty` | bool |
| `--changelog-json` | string |
| `--dry-run` | bool |
| `--fetch-baseline` | bool |
| `--payload-dir` | string |
| `--refreeze` | string |
| `--route` | stringArray |

### `abcd launch smoke-pages`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
