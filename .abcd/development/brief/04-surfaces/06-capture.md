# `/abcd:capture` — Issue Ledger

Write down the thing you just noticed without losing your place. One command
files it with a stable id, a schema and a folder that says its state, so a
finding survives the session it was found in and can be counted, queried,
promoted into an intent, or resolved with the change that fixes it. That is the
whole trade: a few seconds and a sentence of grounds at capture time,
against a note that would otherwise be a scratch line nobody reads again.

The ledger lives in the repo at `.abcd/work/issues/`, folder-as-status
(`open/`, `resolved/`, `wontfix/`), so it is reviewable in a diff and reachable
by the release gates. See itd-4 for the full intent; the schema lives in the Go
binary.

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
| `admit` | — | shipped |
| `defer` | — | shipped |
| `disposition` | — | shipped |
| `link` | — | shipped |
| `list` | — | shipped |
| `mentions` | — | shipped |
| `migrate` | — | shipped |
| `owed` | — | shipped |
| `promote` | — | shipped |
| `reframe` | — | shipped |
| `remedy` | — | shipped |
| `reported` | — | shipped |
| `resolve` | — | shipped |
| `surprise` | — | shipped |
| `wontfix` | — | shipped |


## 1. What each form does

**Bare `/abcd:capture`** renders read-only status: the open, resolved and
wontfix counts and the most recent open issues in the machine-readable form; in
the plain form a summary (Design labs, CLI output), the open issues counted over
a tree by severity with the command that lists each, the resolved and wontfix
counted, the reading items nobody has answered counted, and the drain's dry run
as the next move. The three-way routing hint (capture it, shape it as an intent,
or, for a big unproven idea, run the optional `abcd ideate` admission gauntlet)
is in its long help, which `/abcd:explain` prints. It creates, moves and mutates nothing. A file that claims to
be a record and that the reader refuses is counted in none of the three totals,
so the plain form warns of it and the machine-readable form names, for each
one, the reader layer that refused it: the filename, the guarded read, the
frontmatter parse, the schema or the folder and filename invariants. The layer is what tells a reader whether the record or the reader is
the side to fix (iss-2609120452071388). A status directory that exists and
cannot be listed is not counted as empty and is not an entry: the board faults
naming the directory, as the list, the transitions and the mint do
(iss-2609261241121312, iss-2609261631120364). The board also counts the records git
reports as untracked or changed and marks each such row: folder membership is a
status only once the file is committed, so an uncommitted record is in no state to
any other branch, worktree or gate (iss-2609100508570527); the plain form warns
of them.

**`/abcd:capture "<text>"`** is the fast path: it appends a structured entry
with an auto-assigned `iss-N` and writes it to `open/`, and says that the record
is not committed yet whenever git reports it so, which for a new record is always,
except where git ignores the ledger, as in a repository whose visibility is
public: there it says nothing, and an ordinary commit leaves the record out
(iss-2612232149566399). Provenance and taxonomy are caller-supplied flags. Severity, category, source and the found-during
context each carry a default, so the fast path stays fast; the location, slug
and dependency flags have none. The remedy has no default and is required:
every new issue names the fix it proposes, one line, because a drain reads that
field to decide whether the issue needs no decision, and a filing without one is
refused with nothing written (ruling BX3 of 2026-09-29, recorded in the decision
log; itd-82 decision 6). This tightens the one-line capture on purpose: a capture
is one line of text and one line of remedy. A remedy chosen in an autonomous run
cites its grounds in the record's text, a prior-art or state-of-the-art check
where the fix depends on outside practice (principle `prefer-sota`). The one
exception is abcd's own automatic filers: the consistency pass, every
promoted inbox report, and the embargo's intake, which files a private record
for each new advisory that carries a severity
([`37-embargo.md`](37-embargo.md)). With no fix of a person's to propose they write
`none (filed automatically)` (ruling H12 of the same day), the record is filed,
and a drain skips it until a person writes a real remedy through the remedy
sub-verb, which writes or replaces the field on an open issue. The fast path
refuses that value from a person, in any case, so it always means a machine
filed the record. A record filed before the remedy was required carries none; it
stays readable and valid, and a drain lists it as ineligible. The `origin` field is derived from the verb that
ran and is carried by no flag at all (itd-178), and a production-mode flag records
how the text was produced. That last flag is not the fast path's alone:
promotion stamps the draft it mints with it, and resolving and marking wontfix each
take it to restamp the record they are closing, which is refused on a record
written before the disclosure existed.

The location flag is held to the tree it is written into. A location that
names a repo-relative path (one token of path characters that contains a
separator or ends in a file extension, with any `:line`, `:range` or `:symbol`
locator set aside) must resolve in the checkout, and one that does not, or that
leaves the checkout, is refused before anything is written: the ledger records
findings about the repository it lives in, and a path that repository does not
hold is the mechanical sign of a finding filed in the wrong place
(iss-2609120511058115). A lone name with no separator and no extension, such
as `Makefile` or `LICENSE`, names a path too when a regular file of exactly
that name is at the checkout's root, so the build and the drain reserve an
issue found there with it; with no such file it is a place in words
(iss-2611190625535337). A conceptual location, meaning anything that is not a
lone path token, or a lone name that names no root file, and an absent value
are written as given. The check is made
at capture only, so a record keeps the path it named when the tree later moves.
An absent location is written as given and is not refused, but the verb says the
record names no location in this checkout, so nothing ties it to the repository
it is filed into: that is a nudge, not a gate, and it is the shape every
misfiled record behind iss-2609120511058115 had (iss-2609231156260287).

Before the record is written, the fast path matches its text against the
record (itd-2609212137116617): every open and resolved issue's body and every
intent's title and press release, under the ledger lock, through the
term-overlap primitive in `internal/core/record/match`. The score is the share
of the new text's terms a candidate already holds, each term weighted by how
rare it is across the candidates, and it is declared a lexical heuristic on
every output. A candidate at or above `match.threshold` is written onto the
new record as `duplicates:` (the two hold each other's terms) or `refines:`
(the candidate holds this text's terms and more, so this record is the
narrower), at most three links; the output lists the rest, and the best five
below the threshold as near misses with their scores. The match never refuses
and never drops a capture: a text with fewer than eight distinct terms, a record
set that cannot be read and a configuration the reader refuses each file the
record unlinked, and the output says which. A person confirms a link by leaving
it and removes it by deleting its line, which leaves an ordinary record. The
match proposes no `reverses` and no `supersedes`: the itd-84 discipline keeps a
reversal advisory and human.

The same match runs on the ledger's two unattended writers, through the same
core and configuration: a promoted inbox report is compared by its own title
and prose, and each finding the consistency pass files by its summary and
explanation. Neither compares the lines every record it files carries (the
inbox's provenance, the pass's evidence line), on which two unrelated records
would match, and the consistency pass never compares a record the same pass
filed. The reading ingest runs it on every stored finding
([`23-reading.md`](23-reading.md)), and promoting an accepted reading item
matches the draft it mints on the item's pattern and body, since the pattern
alone is too short to compare, and links the draft as a quoted-text create is
linked (ruling DQ2b,
[adr-2609300821558671](../../decisions/adrs/2609300821558671-a-reading-finding-is-matched-against-the.md)).

One flag belongs to one category: the lapse-instant flag carries the RFC 3339
instant a recorded discipline gave way, for the `lapse` category, and it has no
default.
The only available default would be the write-up time, which is precisely the
value a lapse entry exists to distinguish itself from, so a lapse capture that
omits the flag records no instant rather than an invented one. The refusal of an
omitted instant is parked (iss-2609091009111294) until the rethink of the
reading work settles what a lapse record must carry; a value that is given must
be an RFC 3339 instant.

**Listing** queries the ledger, and a status filter — open, resolved, wontfix,
or all of them — is required. The unfiltered form is rejected with exit 2 and a
message naming the four. These filters are the only earned exception to the
naming discipline under this surface, and each must appear immediately adjacent
to the list sub-verb's name. There is no implicit default: bare `/abcd:capture` is
what renders status. The plain form of a filter lists every matching issue in
derived-priority order within 52 columns, one row each: the id, the severity,
the slug cut to fit, the open records still blocking it and whether it is
uncommitted, with the first line of the record under it cut at a word. A
severity filter (critical, major, minor, nitpick, any of them together)
narrows the rows; a severity alone means the open issues, and with one the
machine-readable form carries only the issues it lists. A skipped-records
filter, given alone, lists each record the reader refused with its path, the
layer that refused it and the error, and the bare board's reading line names
the listing of each outstanding reading item.

**Linking** adds or removes `blocked_by` edges on a record that
already exists (iss-2609200951237670). The capture-time blocked-by flag can
name only a record that is already in the ledger, which serves one ordering
and not the ordinary one: the blocker captured after the blocked record, or in
another lane. Linking a record to one or more blockers appends to the record's
list and unblocking removes from it; at least one is required,
both together apply unblock-then-block, and the subject may sit in any status
folder and never moves, because a resolved record's edges are history and stay
editable. The targets go through the ONE validator the capture flag runs — id
shape, no self-edge, existence in any status folder, duplicates collapsed — so
the two verbs cannot come to differ about what an edge may name, and the
refusal for an absent target names where the field is documented, on both
verbs. An unblock of an edge the record does not hold is refused naming
the current list. The write is the in-place frontmatter rewrite promotion
stamps with, so the derived-priority reader picks the change up unchanged.

**The mentions listing** is advisory (iss-2609100507421759):
open records whose ids are named by the default branch's commit messages, with
the evidence that named them and no resolution behind them. It reads the ledger
and the history and writes nothing — it never resolves and never moves a record,
which is the whole point of listing rather than linting. Evidence is ranked
`resolves` (a commit declared `Resolves:` and the record is still in `open/`)
over `tree` (a commit that changed something outside `.abcd/`) over `record`
(only the record tiers changed). Two mentions are deliberately silent: the
commit that FILED the record, which is provenance rather than evidence, and a
commit that declared `Refs:`, whose author said in so many words that it was
touched and not fixed. It is the backward-looking half of a rule whose
forward-looking half is a merge gate (RS004 in
`scripts/check-issue-resolution.sh`), which cannot reach the history a
repository already has. Its plain form is a summary: the count of open records
named, the walk beneath it, a tree by how each was named (declared fixed, named
in code, named in a record), then each record a commit declared fixed, its
id and that commit's subject, with the read of that commit beneath, and the
first of those reads as the next move, under the caution that a mention is not
a fix; a code or a record filter lists the rows of
that kind, the id and the subject of the commit that named it, with the read of
the first row's commit as the next move.

**Promotion** graduates an issue, or an accepted reading item,
into an intent draft. One invocation mints the draft under `intents/drafts/`
with the slug reused and the body a by-id pointer rather than a copy, naming
the issue in the draft's `related_issues`, and appends the minted id to the
issue's `related_intents`. The two halves are one join read from both ends
(itd-4 AC3), and the pair is what "promoted" means: an issue may name an intent
it is only related to, and it is promoted into the one that names it back. It
works from any status folder,
because promotion is orthogonal to fix-status. Grounds are recorded when
given on the issue route and refused on the reading route, whose conjecture
already stands in the item's disposition; its absence is reported rather than
refused, parked by iss-2609091009111294 until the reading work is rethought.
A value that IS given is held to the vocabulary and the floor as before. Naming an existing intent is the link mode: it writes both halves
onto an existing draft, and is the repair path after a post-mint stamp failure,
which the error names. A draft already naming another record keeps it first,
and the linked record joins it in the list.

**Migration** rewrites the promote join's retired back-links — `promoted_to` on
a ledger record, `promoted_from` on an intent, the names an older abcd wrote —
into `related_intents` and `related_issues`, and completes from the other end a
join that was written from one end only. No reader tolerates the retired names:
a record still carrying one is refused and skipped by the ledger reader, the
committed-ledger gate names the migration as its remedy, and the drift check
reports it. It reports by default and writes only when applied, because the
records are the only copy. The intent audit's issue-drift form checks the join
afterwards ([`05-intent.md`](05-intent.md)).

**A disposition** records the researcher's answer to one reading
item as a record of its own, keyed to the item (itd-180, spc-58). Grounds are
required on every state except a hold, which requires an exit condition
instead. Which states are available varies by the item's position, read off the
keyed reading record. Once an item already carries a standing answer, a new one
must cite it as superseded: that is the only exit from a hold, and what
makes the standing disposition the one no sibling supersedes. An item the
researcher recognises as one that has come round before says so as a recurrence,
naming the earlier items it recurs from; that is the researcher's confirmed
recognition. The machine's proposal of the same thing is the `duplicates:` or
`refines:` link the reading ingest writes onto the item
([adr-2609300821558671](../../decisions/adrs/2609300821558671-a-reading-finding-is-matched-against-the.md)). Two hold-shaping flags are reserved and dormant, and a
populated value is refused until activation is ruled.

**An answer names only an item that will stay** (iss-2609012043443066). A
reading run's items reach the ledger before its run record, which is the commit
marker, and an ingest that validates rolls back a run that has none. So the
disposition writer, and the admission written beside a standing acceptance,
refuse an item whose run has no commit marker, and a recurrence naming such an
item or an id the ledger does not hold. Nothing is written. Only an interrupted
ingest is run again, in the checkout that ran it, and the item answered under
its new id. A finished run is not ingested again, which would write its items
twice; its folder is brought from that checkout or a commit. Another
session's work may sit there, and any ingest in that checkout also undoes its
other half-done ingests. With neither way open the item cannot be answered, and what it
found is captured as an issue.

**At the widening position the order is fixed: characterise first, admit
second** (itd-2609020625400194, spc-2609020626040342). No disposition in any
state, and no admission, is written for a widening item until a committed
comparative run names the item's run; a comparative run committed with an empty
item set, the position not exercised, satisfies this as a characterising run
does. A committed run is the pair the channel's ingest leaves in the run's
directory, its manifest and its run record, agreeing on the run id, the position
and the candidate join; a run record naming the item's run without that
agreement, such as a marker written by hand, is refused by name as a record that
contradicts itself (iss-2609251842111593). Whether git tracks the pair is not
asked, because the gate answers between an ingest and the commit that carries
it. The refusal names the run it is waiting on. It is one gate in the one
disposition writer every verb routes through, so the disposition verb, the
admission verb and a scribe's ingest all refuse the same way. The other
positions are answered with no comparative run anywhere.

**Admitting** a widening proposal is one act that writes two records under the
ledger lock: the item's `accepted` disposition and the admission record
(`adm-N`, under `admissions/<run-id>/`) that joins it to its run's candidate
set, both carrying the one ground the verb was given. Where an `accepted`
disposition already stands, the admission is written alone, and only on the
ground that disposition states. The ground is free text held to the same
substance floor as every grounds primitive. Everything else is refused with
nothing written: an item at any other position, an item already admitted, a
standing disposition in any other state (named with its state), a contested or
cyclic disposition set, a blank or degenerate ground, and any admission before
characterisation. If the admission fails to write, the disposition this act
wrote is removed.

**Recording a surprise** writes one surprise entry (`srp-N`, under
`surprises/`) as its own record, the surprise itself as its body and
`occasioned_by` as its whole join. The occasion is a reading item, an admission
or a disposition this ledger holds, and nothing else: prose, a record of any
other family, and a handle naming nothing are refused before anything is
minted. No disposition is written on this path. The record gate holds a
hand-written surprise to the same closed form.

**Recording a reframe** writes one reframe record (`rfm-N`, under
`reframes/`) when a reading occasions a rewrite of the frame
(spc-2609020626048705). The frame is three committed surfaces at fixed paths:
the framing chapter's `Construal` section, the glossary terms (indexes and the
scaffold excepted) and the scope chapter. The record carries the occasion (a
reading item, a disposition or a surprise), the SHA-256 fingerprint of each
surface before and after, which surfaces changed, and the ground, and no text of
any surface. The verb reads the surfaces at `HEAD`, in the working tree and
along their history, so the operator supplies no hash. Written after the
rewrite's commit it is one write, against the previous distinct state along
first parents, so a rewrite a merge brought in is recorded as a squash of the
same branch would record it, whatever the commits' timestamps. A rewrite that
lands as several commits on the first-parent line, a rebased branch among them,
is recorded by that one write as its last step alone, because the previous
distinct state is the one before that step (iss-2609261325441711); the open and
complete pair below records such a rewrite whole. Written before
the rewrite's commit, a first half records the
before fingerprints and a second write finishes it once the rewrite is
committed, walking back across as many commits as the rewrite took, merges
included. Every render names the half it wrote. The occasion
is checked in one respect: the commit that added it precedes the rewrite.
Refused with nothing written: an occasion outside the three families or naming
no record, one not committed or committed after the rewrite, a degenerate
ground, uncommitted surface changes outside a first half, a frame with no distinct
prior state within its fingerprintable history (named with how far back that
history reaches), a second open record, a completion in which nothing moved, and a
before state the history no longer holds within 64 commits touching the frame. The
readings keep the record out by its store's path, so record-lint's
`cross_store_id_claim` refuses a reframe-shaped file (an `rfm-N` name, an
`rfm-N` id, or `occasioned_by` beside a before fingerprint) anywhere else. A
reframe's text copied out with all three signals stripped is plain prose to
that check and reaches a reading like any other prose, a limit of detecting
the record by its signals.

Every refusal of a ledger verb's own input exits 2 with nothing written, the
one code a script reads for "the request was not usable": an id the ledger
does not hold or a peer holds, a record already out of `open/`, a malformed id,
malformed grounds, and a flag value outside its shape or naming nothing, on
resolving, marking wontfix, deferring, linking and the capture write alike
(iss-2609260552251398), a found-at path that leaves the checkout or does not
exist in it included (iss-2609261241119343). An intent id given to promotion that is
malformed or names no intent, an issue already promoted, and a restamp of a
record with no `origin` or one outside the vocabulary exit 1. The reading ledger's verbs
share the code: a disposition, an admission, a surprise and a reframe exit 2 on
an item, occasion or record id malformed or naming nothing, a ground or flag
value outside its shape, a request the standing records do not admit (a second
answer citing none, an item already admitted, an admission over an answer in
another state, a second open reframe, a reframe with nothing to record or an
occasion not committed before the rewrite) and an answer or admission before
characterisation, and the mentions listing exits 2 on a named ref that names no
commit. Exit 1 is left to a fault: a ledger that could not be read or moved, a
record that contradicts itself (a tangled or contested set of answers only a
hand edit repairs), or a found-at path the checkout would not let the write
check for a reason other than its absence. Migration takes no input to refuse,
so past the refusal outside a git checkout every verb shares (§ 2), each of its
failures is a fault. Exit 3 is the back-off code: in a main checkout two or
more live sessions started in, every write is refused with nothing written, and
the refusal names the worktree store (iss-2610240859590333); in a main checkout
an agent's session runs the verb in (an agent host's session marker or a stage
of a run set), whatever the count of live sessions there, every write is
refused the same way and the refusal names the command that makes a worktree,
since agents and drains do all record writing in a linked worktree
(iss-2612111035265445, dcn-2612111200395493). A person typing at a terminal,
with no such marker set, is held only to the count. That covers the
capture itself, resolving, marking wontfix, promoting, deferring, linking, a
remedy, adding a report address, a migration's applied run and each
reading-ledger write. A session count that cannot be made refuses nothing and
says so on stderr.

**A record git would ignore is not written** (iss-2612232149566399). A
repository can keep its records out of git, as setup with public visibility does
by ignoring `/.abcd/` where git tracks no record under it. A record has no way into a commit from a linked worktree
there, and removing the worktree removes it. Each write listed above is
therefore turned away in that place, and so is any other verb that puts a record
down through the record writers' guard: exit 3, no file touched. (Not every
writer of records passes that guard yet. The reflect verb stands outside it, as
do the launch receipts verb, both writing and carrying, the launch verb's ship
step, the embark verb's write into a target, the docs fidelity verb applying
drafted edits, the identity verb when it records the identity block and the
drain rule that setup offers: iss-2612250406442929.) A build's auto-plan is
turned away too, though with exit 2. The message gives the ignore file, the
line and (if short and plain) the pattern, then the main checkout of the
repository, with its path where one can be named, and what a person is to type
there from their own terminal. An ingest is told to begin its work over in that
checkout. A build's planning step is given nothing to type, because the state
of its run lives in the worktree. A linked worktree also gets nothing written
when git fails to say whether the path is ignored; the message then quotes why
git could not. An agent's session in the main checkout, like anyone in a main
checkout shared by two or more live sessions, would normally be pointed at a
worktree; here that would only fail again, so the message offers the person's
own command instead. Nor do the host's file tools earn a different answer
there, since the guard, in denying an agent such a write to a record, names
that same route for the person. With a bare repository there is nowhere to send
anyone: it lacks a main checkout, so the caller learns that whichever of its
worktrees is used, the record will not stay. The same refusal meets a practice
run where the verb resolves an issue, marks one wontfix, closes a spec, or
takes in consistency findings or an audit verdict. Practice runs that record a
public idea, or take in what a reading or a scribe returned, put nothing on
disk and are let through. Only what a verb writes counts, so a rule that keeps
the ledger alone out of git leaves intents writable. Such a rule stops the
build even of an intent git carries: findings a lane has left at its round cap
are filed as open issues, and landing a lane resolves whichever issues that
lane names, so with either the open or the resolved issues ignored the build
never starts. A drain is stopped at its start too. A build or a drain stopped
there exits 2, not 3, and the only command its message offers drops a
reservation ([`35-drain.md`](35-drain.md)). One exception: an auto-plan of an
intent not yet planned is judged only by the planned intent and open spec it
writes. A folder it creates a record in or moves one to refuses it on its own;
where it changes records where they stand, it is refused only when git ignores
every folder they may lie in. A rule for the files alone counts as one for
their folder, and the refusal then names the file. The question is asked of the
person's own git, their own ignore file included. For a record verb it is put only in
a linked worktree, or once a write is being refused; a build or a drain that
opens lanes puts it each time it starts, a main checkout included.

**Resolving** marks an issue resolved and moves it to
`resolved/`. Impact is required, and resolving without it is refused with
nothing written; grounds are recorded when given, their absence parked by
iss-2609091009111294. Three optional provenance flags name what fixed
it: an intent, a spec, or a commit sha. A fourth, the shipped-in release, is migration
use only: it names the release that already carried the work, so the record
stays out of the current cut. The commit a resolution names already exists, so a
fix and its resolution are two commits in one change: the fix, then the move to
`resolved/` carrying the `Resolves:` trailer.

**A finding the change at hand fixes** is filed and resolved in one command
(itd-2611251831138387, criterion 9): the fast path, given what fixed the
finding and the product impact a resolved record requires, which has no
default. Every check a capture and a resolve make is made first, and the record
is written straight into `resolved/` under the one ledger lock, so a refusal
writes nothing and the change's `Resolves:` trailer is accepted by RS001, the
record entering `resolved/` in that change. A fix outside what the lane has
reserved is not made there: the finding is captured and left open, as the
ISSUES rules domain says.

**The findings owed a capture** are a list abcd keeps under its own home, not in
the ledger (itd-2611251831138387, spc-2611252115253843): one file for each
finding under `~/.abcd.noindex/findings/<root-sha>/`, in `open/`, `private/` or
`settled/`, so the list outlives the worktree it was met in and is never
dropped by age or by a new session. Bare, the owed listing shows the open
entries of the whole repository for the account, this checkout's first, a
hundred at most and then the count, and writes nothing; its settled form lists the
last fifty settled instead, each with its act and the reason, test or run
given. It puts one
entry from standard input (untested, in doubt, handed up, or private) for the
checkout and the session of the environment, its text redacted as a capture's
is. Handles (`f-` and eight characters) and one clearing act settle entries as
the kind table allows: a capture and a settlement are answered by the records,
the default branch deciding (an open issue holds a capture, and so does one
this checkout holds open or resolved that the default branch lacks; an open
issue, a wontfix, an ADR or a decision holds a settlement); a refutation, a run
on the base and a "not a finding" keep the test, the run or the reason they are
given, when settled from the checkout the entry was put from (from any other,
the act is kept and the reason withheld); and an entry can be moved to the private list. A private entry's text is
shown only to the person: where standard input and output are a terminal, no
agent host's session marker is set and no stage runs; everywhere else, and
always in the JSON form, the count alone, settled private entries included,
whose handle and reason are not shown either; and only such a caller settles
one. That test keeps a cooperating agent from printing or clearing a private
finding by mistake. It is not a wall: an agent of the same account can read the
list's files, or open a terminal of its own, as the guard's own limit is stated
(adr-42). A text is read before the call's clock starts, so the clock bounds
git, the scan and the lock and never a person typing. The verb writes
only under abcd's home, so it never refuses a main checkout two sessions share.
The readings that put an entry on the list without the verb, the hold at a
session's stop, and the landing's refusal are the spec's later steps.

**Deferring** writes the release cut's waiver onto an open record
(iss-2609181223260994): `deferred_after` naming the anchor tag, `deferral_reason`
stating why, and a dated `## Deferral` section appended to the body, which is the
part of the record a reader sees. The record stays in `open/`, because a deferral
carries a finding past one cut and neither fixes nor declines it. Everything the
cut's reader would not honour is refused at the write, with nothing written: a
tag that is not the checkout's newest release tag, an empty reason, a record that
is not open, and a record whose grade is neither `major` nor `critical`, which
the guard never blocks on. The grade is judged before the tag. A record deferred
past an earlier anchor is deferred again: the pair is replaced and a new section
appended, so each cycle's deferral stays readable in the record. A record
deferred again past the SAME anchor has the pair and that cycle's section
rewritten in place, so the body keeps one section per cycle
(iss-2609251823555125).

**Marking an issue wontfix** records an explicit non-action decision and moves
the issue to `wontfix/`. Grounds are optional here and override the recorded
text only: the token stays `declined`, because a wontfix **is** that non-action.
A record closed because it duplicates another can name the issues or intents
it duplicates, and the wontfix writes them to the typed `duplicates:` link the
filing-time match also writes, so a machine reader of the ledger sees a
duplicate rather than a wontfix whose relation lives only in the reason's prose.
Each target must exist, an issue in any status folder or an intent in any
bucket, and none may name the record itself; every refusal is raised before
anything is written, and a link the record already carries is kept.

**Both moves repoint the links that named the issue.** Resolving and marking
wontfix each rename the record out of `open/`, and in the same operation every
relative markdown link in the tree that named its old path is rewritten to the
new one — from a decision, a draft intent or a sibling issue, and the moved
issue's own links, written from `open/` — through the one link-repoint
primitive every record-moving verb shares (`core/relink`). A link that never
resolved is left as written. Each rewrite is reported (file, line, the
destination before and after), and a repoint that fails part-way is a warning,
not a failure: the transition stands.

**Both moves follow a dry run of the same call** (iss-2611281623098395). A
move that renames a record and rewrites the files linking it is a destructive
act, and the rule for such an act is that its preview runs first, every time.
Each verb takes a dry run that makes every check the move makes, so it refuses
exactly as the move would, with the same code and exit, and that changes
nothing: it reports the move, each file the repoint would rewrite with the
size it would have, and the result the move would return, under the
vocabulary every dry run shares (`core/dryrun`). It leaves one receipt in the
checkout's local tier, keyed on the call (the verb, its arguments and every
flag but the dry run and the output form) and on what it read: the checkout's
HEAD and a digest of every file the plan touches. The move plans again, and
refuses under `dry-run/required`, with nothing written, when no receipt of that
call is on record from within the last 30 minutes, or when HEAD or any of
those files changed since it ran; a move consumes its receipt. The gate is the
front door's: the core's transition stays one primitive. An embargo verdict
moves its private record the same way, and the embargo's triage takes its own
dry run under the same gate, its receipt kept in abcd's home since the store is
no checkout ([`37-embargo.md`](37-embargo.md)).

**Acts inside abcd's own flow draw their dry run themselves**
(iss-2611281623098395): the drive's landing, which closes the spec and resolves
the lane's issues, and a verdict's ingest, which resolves the issues carrying an
owed check or declines the duplicates among them. Nobody need read a preview
before either, so abcd makes the act's own dry run, keeps every path it touches
with a digest of what stands there, and draws it again immediately before the
move, which is made only when the two agree. Two rules hold the comparison. A
dry run that could not be read whole, a linking file, a review request or a
path it cannot read, admits nothing, and the move it was drawn for is not made.
And only what an earlier move of the same step wrote is set aside: that path
must hold exactly the bytes the move was to leave. When the landing draws each
of its dry runs, and what a refusal there can leave made, is stated in
[`34-build.md`](34-build.md).

A refused ingest puts the issue ledger back and carries `dry-run/required`,
naming the paths that differ or what could not be read. A person can preview an
ingest with its dry run, and none is required of the real one: an ingest closes
an audit that may run with nobody at it, so abcd's own draw is the check in a
typed ingest and in the landing alike. A refused landing is its step's own
refusal, which names the same things and carries no such code, and the next step
draws afresh. No receipt is written, since both draws happen inside one step.
The worktree removals abcd makes on its own are held the same way
([`34-build.md`](34-build.md), [`40-sweep.md`](40-sweep.md)).

### The outside report a record came from

A record that began as somebody else's report holds that report's address in
`reported_in`, an inline list, so the release that fixes it acknowledges the
reporter (itd-2612251109551385). A capture takes the address on the fast path,
once for each report, and a verb of its own adds one to an open issue; an
address the record already holds writes nothing. One record holds ten at most.
An intent gets the field only through promotion, which carries those of the
issue's addresses that lie in the repository `origin` names into the draft it
mints, or adds them, none twice, to the intent the promotion names. Beside the
field each write puts one sentence, where the body lacks it:
`Please credit whoever reported this in the same change that fixes it.`
It is the last body paragraph, except in
a record with a closing section, where it stands before that section: before an
issue's `## Grounds`; in an intent, at the end of `## Why This Matters`, or
else before `## Audit Notes`. No person is named.

The rule for an address has two halves. Its shape is judged from the text
alone: `https`, a numbered issue, change request or discussion
(`https://<host>/<owner>/<repo>/issues/<n>`, `/pull/<n>` or
`/discussions/<n>`), with no user, port, query or fragment. Its repository must
be the one `origin` names. A write is held to both, and the stored address is
written from the checked parts, never copied from the input. A promotion that
would copy an address is held to the second half as well. Where the comparison
cannot be made, because git gives no answer or because an ssh `origin` names
the address's path on a port, on a host under the address's, or on a host no
public one can be named (one label, or a last part with a hyphen, an underscore
or digits alone), as a config alias often is, the write is refused and says
which, never that the address is elsewhere. The readers, and record-lint's rule
for the field, hold it to the shape alone and never ask `origin`, so a
repository that is renamed or forked still reads its records; an address of
another repository counts as none, with no line and no link in a release. A
release derivation asks where `origin` is once, where a record it reads holds
an address; record-lint runs that derivation to size a release's review, and
none of its findings rests on the answer. No refusal repeats the value it
refuses, which may be a name or a mail address. A security advisory's address
is not one of the shapes. The field is one list on one line, each entry bare or
in double quotes, and every reader of a record takes it through one function,
so a text is accepted or refused by all of them alike.

A written field that fails the shape leaves an issue unread, named among the
records the ledger skipped. It leaves an intent loaded, marked malformed and
with no address, so the rest of the store reads as usual. Asking for that
intent's status reports the fault; to plan it, to build it, to move it into
`shipped/` or to promote an issue onto it is refused (dcn-2612251330480581).

## 2. Which ledger a verb addresses

Every verb addresses the checkout's ledger, whichever directory of the working
tree it runs in: the repository root is **resolved** from the working
directory, never taken to be it. The front doors once handed the working
directory to the core as the repo root verbatim, so a verb run from a
subdirectory read an empty ledger and a write minted a second one beneath that
subdirectory, silently in both directions and out of reach of every gate that
reads the real ledger (iss-2609090951291524; the detectors are
`internal/surface/cli/capture_root_test.go`).

Two consequences follow, and both are stated to the caller rather than guessed.

- **Outside a git checkout there is no ledger to address**, so every verb exits
  2 and writes nothing. The ledger is per-repository: a record filed outside one
  is committed by nothing, read by nothing, and reaches no gate and no release
  cut. Refusing is the only answer that does not create that record.
- **A ledger sitting between the working directory and the checkout root is
  named on stderr and left exactly where it is.** A stray store is either a
  deliberate fixture or the residue of the defect above, and only the caller can
  tell those apart. Moving it would destroy the evidence of which it was.

Every verb also says which checkout's ledger it addressed, and the record
dispatcher says it for an issue id (iss-2609202053570475): one stderr line naming
the checkout and its branch in the plain render, and a `ledger` member with
`checkout` and `branch` in the machine-readable one; the owed-work view keeps its
list outside the ledger, so its machine-readable output carries no `ledger`
member. The checkout is written home-relative where
it can be, and by its directory name where it cannot, so neither render carries an
absolute local path (iss-2609251823560369). A record filed in another worktree is invisible here, and a refusal
that says "not found" without naming where it looked sends the reader to the
wrong conclusion.

## 3. Ledger structure

Frontmatter, per the issue-ledger schema in `internal/core/issueschema`, which
is the single source of truth for both the writer and the committed-ledger gate:

```yaml
---
schema_version: 1
id: iss-N                  # unpadded, mirrors itd-N
slug: <kebab-case>
severity: nitpick|minor|major|critical
impact: additive|breaking|fix|internal   # required in resolved/; drives the derived version and changelog inclusion
category: bug|documentation|drift|inconsistency|tech-debt|security|ux|process|architectural-insight|future-work-seed|observation|lapse
source: plan-review|impl-review|manual-test|review-followup|agent-finding|agent-observation|user-observation|drift-detection|memory-curation|managed-repo|security-advisory
found_during: <session-or-command-context>
found_at: <path-or-conceptual>
lapsed_at: <rfc3339>       # on a lapse: the instant the discipline gave way, not the write-up (absence parked, iss-2609091009111294)
origin: researcher-authored|extracted-from-record|contributed-by-reading <rdg-N>/<rdi-N>
production_mode: hand-written|dictated-and-formatted|scribe-transcribed
details: "<text>"          # optional structured detail
remedy: "<text>"           # the proposed fix, one line; required of every new issue, "none (filed automatically)" from an automatic filer (itd-82)
suggested_fix: "<text>"    # the older spelling of remedy, read as it where a record carries no remedy
decision_needed: "<text>"  # the decision-record marker: the question a drain's trust-rule hand-back states; a drain hands the issue back until a person writes the record and removes the field (itd-82 decision 10)
handed_back: "<text>"      # what a drive's hand-back that is not a judgement's needs: what to look at, or a stopped lane's stage, refusal and run's log command; written by a person's drain taking the drive's note in, read by no drain rule (iss-2612100701545475)
reported_in: ["<address>", ...]  # the outside reports the record came from; written at capture, by adding one to an open issue and by promotion, on issues and intents
related_intents: [itd-N, ...]  # an intent naming this issue back in related_issues is the one it was promoted into
related_specs: [spc-N, ...]
related_issues: [iss-N, ...]
synthesis_clusters: [<label>, ...]  # optional synthesis grouping
blocked_by: [iss-N, ...]   # dependency edges, written at capture or afterwards by linking; blocked/priority is derived, never stored
duplicates: [iss-N|itd-N, ...]  # written by the filing-time match (a near-identical double; removed by hand when wrong) or by a wontfix that names what the record duplicates
refines: [iss-N|itd-N, ...]     # written by the filing-time match: this record is the narrower case
finding_ref: cfk-<16 hex>  # written by the consistency pass's filer, naming the finding this record was filed for, so a finding found again links to it
wontfix_reason: "<text>"   # required when in wontfix/
resolution: "<one-line>"   # required when in resolved/
shipped_in: vX.Y.Z         # migration use: the release that already carried the work
deferred_after: vX.Y.Z     # release-cut waiver: the anchor tag this record is deferred past
deferral_reason: "<text>"  # required with deferred_after
resolved_by:               # optional structured pointer to what resolved it
  intent: itd-M
  spec: spc-N
  commit: <sha>
---
```

`deferred_after` and `deferral_reason` are the release cut's waiver pair. The
deferral verb writes them when a `major` or `critical` finding is to be carried
past a cut open, and the changelog guard reads them. The waiver is granted for
one cycle and lapses when the next release re-anchors.
[`04-launch.md`](04-launch.md) owns the rule they answer to.

`lapsed_at` is transcribed from what the source states, never derived from the
clock at write-up. Where that source names only a day, the stamp is midnight UTC
of that day: the day is the whole of the claim, and midnight makes it an instant
without inventing an hour nobody recorded.

**A commit stamp is reachable when it is written.** Resolve refuses a stamp
that names no commit in the repository, and one the checkout's HEAD does not
reach, naming the branches that hold it, so a fix not yet merged in is stamped
once it is, rather than refused an hour later by RS003 on every branch carrying
the record (iss-2612061106219727). A ledger in no repository keeps the shape
check alone. HEAD is the branch being worked on, not the default branch, so the
stamp's survival of the merge still wants checking before it lands:

```sh
git merge-base --is-ancestor <sha> origin/main
```

Whether a branch's own shas survive a merge depends on the merge method, and
that is a repository setting which can change without announcement. A habit
resting on either answer is correct only until the setting moves; the command
above is correct under both. Where a merge produces two reachable candidates,
prefer the commit that carries the change over the merge commit, whose diff is
the whole pull request rather than the fix.

Free text is written losslessly but never invisibly. A bidi override, a
zero-width rune, a C1 control, DEL or any other character a terminal would hide
is percent-encoded as its UTF-8 bytes wherever a verb writes caller text into a
record: the capture body and its location and context fields, a resolution or
wontfix note, and every grounds entry, on this surface and in the intent drafts
promotion and `abcd intent` mint. A line break and a tab in the body are left as
they are, because they are its structure (iss-2608301206073609).

The record body is free-form. One part of it is not, and it is where grounds
land.

### `## Grounds` is tool-owned and append-only

Promotion, resolving and marking wontfix write the conjecture they were given into an
append-only `## Grounds` section in the record body, one top-level bullet per
entry in the form `- <token>: <text>`. A wontfix that was given no grounds at
all still gets a bullet, because a wontfix is the non-action the `declined`
token names. Appending rather than setting is the point: a later triage route
adds a bullet beside the one an earlier route recorded, and neither overwrites
the other. The section is held by `internal/core/grounds` per adr-57, and
`record_schema` blocks a frontmatter `grounds:` key by naming this section as
where the value belongs. It also blocks a top-level bullet in the section that
does not parse as `- <token>: <text>`, on an issue or an intent record: the
reader drops such a bullet, so a hand edit spelled `- rejected: …` would
otherwise be no recorded ground to any surface while the record reads as
carrying one. Which bullets the reader drops is `internal/core/grounds`'s own
answer, so the gate and the reader cannot disagree about it, and a paragraph of
prose under the heading is not a bullet and is not judged.

A body that leaves an HTML comment or a fence open is refused on every route
that would append a bullet, a wontfix included, exit 2 and nothing written: the
opener masks every line below it, so the bullet could not be read back. The
refusal names the construct and its body line, and the repair is the hand edit:
close or remove the opener in a text editor, then re-run the verb
(iss-2608301908270888). A resolve or a promote given no grounds appends nothing,
so it acts.

**The grounds text is gated on substance, not only on grammar.** A value that
parses as `<token>: <text>` is still refused, exit 2 and nothing written, unless
its text carries at least 20 letters and at least 3 lexical units, and unless it
says something other than the route taken: a text consisting solely of the
vocabulary tokens or of the names of the verbs that ask for one is refused as an
echo of the question. The floors are deliberately low and claim nothing about
whether what clears them names a real conjecture. They refuse the degenerate
cases; a floor set high enough to judge reasoning would only buy padding. In a
script written without inter-word spaces each letter counts as one unit, so the
word floor does not fall on the writer of a Chinese or Japanese text.

**The grounds text must render.** The section is append-only and no verb removes
an entry, so a text the site's renderer refuses — an unclosed code span, an
image, raw HTML, a reference link, a link title — is refused before anything is
written, exit 2, on every route that records grounds, the reason-derived
`declined:` entry of a wontfix included. The question is put to the renderer
itself (`internal/core/mdrender`), so what is refused is exactly what a site
build refuses, judged strictly where a page would supply context: every
reference link and every image is refused.

## 4. Legacy scratch migration

**Moot.** Capture writes the issue ledger directly, so there is
nothing left to migrate ([`03-configuration.md`](../05-internals/03-configuration.md)): the
scratch buffer this migration was drawn for is gone and the ledger already holds
its entries, and dcn-2607170000000002 recorded the migration as satisfied by
history, with no migration code built. No migrator is owed.

## 5. Acceptance

- **Given** an abcd-installed repo, **when** the user runs `/abcd:capture
  "<text>"`, **then** a new file exists under `.abcd/work/issues/open/` with
  frontmatter populated and the captured text in the body.
- **Given** an existing open issue, **when** the user resolves it with an
  impact, and grounds if they are given (impact is required
  and never defaulted),
  **then** the file moves to `resolved/` with the resolution recorded.
- **Given** an existing issue in any status folder, **when** the user runs
  a promotion with grounds, **then** one invocation files a new
  draft intent with the slug reused and the body a by-id pointer and the issue
  in its `related_issues`, appends the intent to the issue's `related_intents`,
  and leaves the issue in its folder; an issue already
  promoted is refused with the existing intent id, and a post-mint stamp failure
  names the orphan draft and the repair flag — or, when a concurrent promotion
  of the same issue won the race, names the winner and says to delete the
  duplicate draft (iss-258).
- **Given** a reading item with no disposition, **when** the user records one,
  **then** a disposition record is written under
  `.abcd/work/issues/dispositions/`; a second answer to the same item is refused
  unless it cites the standing one, empty grounds (or a hold with no exit
  condition) is refused, and a state the item's position does not make available
  is refused with the availability rule named.
- **Given** a widening item with no admission and no disposition, and a
  committed comparative run over its run, **when** the user admits it with a
  ground above the floor, **then** an `accepted` disposition and one admission
  record exist naming the item and the run; a second admission refuses, a
  standing `declined` or `held` refuses naming the disposition, and before any
  comparative run names the run both the admission and a disposition refuse
  naming what they wait for.
- **Given** a surprise whose occasion resolves to a reading item, an admission
  or a disposition, **when** the user records it, **then** one surprise record
  exists as its own file and no disposition was touched.
- **Given** a reading item and any of the three frame surfaces rewritten and
  committed, **when** the user records a reframe with the item as occasion and a
  ground, **then** one reframe record exists carrying the occasion, the before
  fingerprint of each surface's previously committed state, the after
  fingerprint of each surface's current state, which surfaces changed and the
  ground; a frame with no distinct prior state, or a before state the history
  no longer holds, is refused naming the mismatch.
- **Given** a run of widening items, **when** the bare board or `abcd lint`
  runs, **then** it counts the run's admitted, declined and held proposals and
  names each one carrying neither an admission nor a `declined` or `held`
  disposition.
- **Given** a reading item carrying no disposition, **when** the user tries to
  promote it, **then** the promote is refused and no draft is minted: acceptance
  is one record, and the action it licenses is a separate admission. The same
  refusal covers a standing `rejected`, `declined` or `held`, since only
  `accepted` licenses an action.
- **Given** two existing issues in any status folders, **when** the user runs
  a link naming `iss-M` as the blocker of `iss-N`, **then** `iss-M` is
  appended to `iss-N`'s `blocked_by` in place, the record stays in its folder,
  and the next listing derives the block from it; unblocking `iss-M` removes
  the edge again, and an absent target, a self-edge or an unblock of an edge
  the record does not hold is refused with nothing written.
- **Given** a ledger of open issues, **when** the user lists them, **then** the
  output carries id, state, severity, slug and a one-line summary (the first
  line of the body, less a leading markdown heading or blockquote marker,
  clipped) in derived-priority order:
  unblocked first, then severity, with rows blocked by an open dependency
  demoted and carrying their blockers.
- **Given** an abcd-installed repo, **when** the user runs bare
  `/abcd:capture`, **then** the output is a read-only status render and no
  record is created, moved or field-mutated by the invocation itself.

## 6. What ships, and what does not

The library primitives and the command flow are the Go package
`internal/core/capture` (allocator, find, read, build, mutate; capture,
link, resolve, wontfix, list, status), a port of predecessor-store primitives.
Promotion is native (spc-24, itd-119): it mints the draft and stamps both edges
in one invocation, superseding an earlier command-orchestrated flow that left
the back-link to be written by hand.

Reading records and dispositions (itd-180, spc-58) have their schemas in
`internal/core/issueschema`, with one writer and refusing gate in
`internal/core/capture/reading.go`. `record_schema` holds a disposition written
by hand to the same required set and allow-list its writer refuses without, and
to the item it is filed under: an `item` field naming another item is a blocker,
as an admission's `run` naming another run is. The **producer** of a reading item is not
this surface and it ships: the reading verb's ingest owns the output contract and is
the only caller that writes them (see [`23-reading.md`](23-reading.md)). That
sequencing is spc-58's own, and it is why the ingest primitive is exported
rather than made a verb of this surface.

Admission and surprise records (itd-189, spc-67) have their schemas beside the
reading families, wired to `record_schema`, and their writers in
`internal/core/capture/admit.go` and `surprise.go` (spc-2609020626040342). A
declined proposal is no third record type: it is the disposition in its
`declined` state. The committed-tree gate stays armed for a record written by
hand: a blank grounds, an absent proposal, an occasion outside the closed form
or naming no record, and either family filed in the other's store are each a
blocker. `abcd <adm-N>` and `abcd <srp-N>` describe the record and its joins;
the reading families `rdi`, `dsp` and `rdg` have no record dispatch.

The reframe record (itd-2609020625402518, spc-2609020626048705) has its schema
beside them in `internal/core/issueschema`, wired to `record_schema`, and its
writer, the three surface readers and the fingerprints in
`internal/core/capture/reframe.go`. The gate refuses a hand-written reframe with
a blank ground, a missing or mis-shaped fingerprint, a partial after half, a
`changed` outside the three surface names, or an occasion outside the closed
form. `abcd <rfm-N>` describes it. The family is warm: the cold-reading
assembler's exclusion floor names it at every position.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd capture`

Sub-verbs: `abcd capture admit`, `abcd capture defer`, `abcd capture disposition`, `abcd capture link`, `abcd capture list`, `abcd capture mentions`, `abcd capture migrate`, `abcd capture owed`, `abcd capture promote`, `abcd capture reframe`, `abcd capture remedy`, `abcd capture reported`, `abcd capture resolve`, `abcd capture surprise`, `abcd capture wontfix`.

| Flag | Type |
|---|---|
| `--blocked-by` | string |
| `--category` | string |
| `--fixed` | string |
| `--found-at` | string |
| `--found-during` | string |
| `--impact` | string |
| `--lapsed-at` | string |
| `--production-mode` | string |
| `--remedy` | string |
| `--reported-in` | stringArray |
| `--severity` | string |
| `--show` | string |
| `--slug` | string |
| `--source` | string |

### `abcd capture admit`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--grounds` | string |

### `abcd capture defer`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--after` | string |
| `--reason` | string |

### `abcd capture disposition`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--exit-condition` | string |
| `--grounds` | string |
| `--hold-frame-location` | string |
| `--hold-moscow` | string |
| `--recurs` | string |
| `--state` | string |
| `--supersedes` | string |

### `abcd capture link`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--blocked-by` | string |
| `--unblock` | string |

### `abcd capture list`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--all` | bool |
| `--critical` | bool |
| `--major` | bool |
| `--minor` | bool |
| `--nitpick` | bool |
| `--open` | bool |
| `--resolved` | bool |
| `--skipped` | bool |
| `--wontfix` | bool |

### `abcd capture mentions`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--code` | bool |
| `--record` | bool |
| `--ref` | string |

### `abcd capture migrate`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--apply` | bool |

### `abcd capture owed`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--captured` | string |
| `--doubt` | bool |
| `--handed-up` | bool |
| `--not-a-finding` | string |
| `--own` | string |
| `--private` | bool |
| `--refuted` | string |
| `--settled` | string |
| `--untested` | bool |

### `abcd capture promote`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--grounds` | string |
| `--intent` | string |
| `--production-mode` | string |

### `abcd capture reframe`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--complete` | string |
| `--grounds` | string |
| `--occasioned-by` | string |
| `--open` | bool |

### `abcd capture remedy`

Sub-verbs: none.

Flags: none.

### `abcd capture reported`

Sub-verbs: none.

Flags: none.

### `abcd capture resolve`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--commit` | string |
| `--dry-run` | bool |
| `--grounds` | string |
| `--impact` | string |
| `--intent` | string |
| `--production-mode` | string |
| `--shipped-in` | string |
| `--spec` | string |

### `abcd capture surprise`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--occasioned-by` | string |

### `abcd capture wontfix`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--duplicates` | string |
| `--grounds` | string |
| `--production-mode` | string |

<!-- surface-appendix:end -->
