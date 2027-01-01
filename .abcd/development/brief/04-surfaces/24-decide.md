# `/abcd:decide` — Record a Decision, List Them, or File an ADR

`/abcd:decide` is the verb for both decision stores
([spc-2610110931381316](../../specs/closed/spc-2610110931381316-append-only-logs-conflict-on-every-merge.md),
decision 17):

- `abcd decide "<text>"` **records a decision**: one new file,
  `.abcd/work/decisions/dcn-<id>-<slug>.md`, in the flat folder that holds the
  repository's decision log
  ([adr-2610110925465593](../../decisions/adrs/2610110925465593-decisions-are-one-flat-file-each-and-the.md)).
- `abcd decide`, with no operand, **counts the decisions** recorded by period
  and shows the newest; with its list flag it lists the newest twenty, newest
  first, and with its all flag every one. It is the verb's bare render, and it
  writes nothing.
- `abcd decide` given its ADR flag and a quoted title **mints an architecture
  decision record**: it allocates the id, derives the slug and the date, and
  writes the store's skeleton into `.abcd/development/decisions/adrs/`. It is the ADR store's
  **minting** verb, the counterpart of the read-only `abcd adr-N` dispatch the
  [`08-abcd.md`](08-abcd.md) chapter describes. It is not the store's only
  writer: [`/abcd:embark`](03-embark.md) unpacks a lifeboat's ADRs into the same
  store, which is a restore rather than a mint. It restores the lifeboat's
  decision records to their own folder, `.abcd/work/decisions/`, and its frozen
  decision log to `.abcd/work/DECISIONS.md`.

Decisions far outnumber ADRs, so the common act takes the short
form. A binary from 0.14.x or earlier still mints an ADR from bare
`abcd decide "<title>"`, which is why the command page has an agent check the
version before it records.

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
| `accept` | — | shipped |

It takes at most one operand: the decision's text, or with the ADR flag the
ADR's title. Its one sub-command is the accept move, the lifecycle step the ADR
mint leaves to whoever states the decision in force (below).

## Recording a decision

A single bare word is refused with exit 2 and nothing written, since it reads
as a mistyped sub-verb (`abcd decide list`); one a letter or two from the accept
sub-verb is named with a did-you-mean. Given any other quoted text as its
one operand, the verb calls `decisions.RecordWith`, the
folder's one writer (`internal/core/decisions`), and the JSON form emits
`{ "id": "dcn-<stamp>", "slug": "<kebab-case>", "date": "YYYY-MM-DD",
"path": ".abcd/work/decisions/dcn-<stamp>-<slug>.md", "text": "<date> — <text>" }`.
The record is:

```markdown
---
id: dcn-<yymmddHHMMSS><rrrr>
slug: <at most the repository's records.slug_cap, 40 by default>
date: <YYYY-MM-DD>
---
<YYYY-MM-DD> — <the decision, in the words it was recorded in>
```

The id comes from the same mint as every other family, the date from its stamp,
and the slug is `recordid.Slug` over the text, cut at the repository's
`records.slug_cap`, 40 by default. The text is collapsed
to one line and passes the canonical scanner first, failing closed on a
degraded one, because it becomes committed prose and, through the slug, a
filename. The file is created exclusively under a lock on the folder itself, so
it is the only path a recording touches: nothing is appended anywhere, and two
branches that each record a decision merge with nothing to reconcile and no
merge attribute or driver. A record's line is never edited; a correction is a
new record. A record takes two edits after it is written, both in its
frontmatter: the review mark (below), added before the block closes in place of
any lines of a mark that record-lint reports as not one; and what record-lint
asks of a declaration of rule texts, or of the id and date of one dated after
today.

**What a record keeps beside its line** (spc-2610040741034208, step 6). Every
field is optional and sits in the frontmatter after the three required keys, in
a fixed order; a record written without them reads as it always did, and a value
outside its shape reads as absent rather than refusing the record.

- The door flag, `one-way` or `two-way`, writes `door`, and the risk flag,
  `high` or `low`, writes `risk`; any other value is refused with exit 2 and
  nothing recorded.
- The reverse flag writes `reverse`, the steps that undo the decision,
  collapsed to one line of at most 2,048 bytes and passed through the canonical
  scanner as the line is.
- The file flag, repeatable, writes `files`: up to 64 paths relative to the
  repository's root, each cleaned and kept once. An absolute path, one that
  climbs out of the repository or opens with a scheme, a home or a hyphen, and
  one holding a control character, a comma, a quote or a bracket are refused.
- A recording made inside a live run is stamped with that run's `run`, `intent`
  and `agent`; one made while the technical facilitator is on auto carries
  `on_auto: true`, and a one-way door taken then also carries
  `held_for: facilitator`, so it waits for the facilitator rather than being
  acted on, and the verb tells the agent so.

**The texts a decision changes on who may do an act.**
Where the repository arms record-lint's `ruling_texts` rule
([`06-lint.md`](../05-internals/06-lint.md), §1.4) and the day is on or after
the rule's start date, a recording says which of the repository's texts on who
approves or does an act the decision changes, or that it changes none. One with
neither is refused at exit 2, naming both flags, with nothing recorded.

- The rule-text flag, repeatable, takes each path under the same checks as the
  file flag, and writes `rule_texts`; the no-rule-text flag writes
  `rule_texts: none`. The two together are refused. Each path names one file,
  in the working tree or at the branch point, so a removed text may be named;
  a folder, a pattern and a path that is neither are each refused as what they
  are. The path, and each link on its way, is written as git names the file,
  letter case and Unicode form included; another spelling is refused on every
  file system as a path that is not there.
- When every named text is edited on the branch since it left the default
  branch, or in the working tree, the record carries `rule_texts_edited: true`.
  A name that is a link, or stands under a linked folder, is edited when the
  file it leads to is: the words are there, so a change to the link alone does
  not count.
  Otherwise the rule-issue flag is required, and the refusal names the texts
  left as they were: it names an issue in `.abcd/work/issues/open/`, one filed
  for this or already there, and writes `rule_issue`. An issue that is not open,
  or does not name each unedited path in full, is refused.
- The answer on each text is one of three: this branch edits it, leaves it as
  it was, or it cannot be told, because git names no default branch, the branch
  shows no commit in common with it, a read of git fails, or git ignores the
  file or is told not to look at it. What the working tree shows as changed is
  edited all the same. A text that cannot be told is not marked edited and asks
  for the rule-issue flag, and the refusal says which answer each text got, why,
  and what to do. A removed file is looked for at the branch point, so where
  that is not known the refusal of its path says so.
- A named text is one of the repository's own files. A path inside git's own
  folder, in any letter case, is refused, and so is one that a link, at a
  folder or at the name itself, takes out of the checkout or through that
  folder, even where a later link leads back. A link that only spells the
  checkout's own place is no part of the way.
- A name that is itself a link is judged by where it leads: a file of the
  repository is taken, a folder is refused as a folder, and a link that ends
  nowhere or goes in a circle is refused as a path that is not there. A link the
  change under way removes, read at the branch point, is refused whatever it led
  to, and the refusal asks for the file instead.
- A held decision (a one-way door on auto) is not acted on, so the hold is
  worked out before the declaration is judged: no refusal tells it to edit a
  text, it names the issue, and it is refused while a named text is changed or
  cannot be told to be left as it was, so a new rule text is never recorded
  beside a decision nobody has confirmed. Here a change to any link the reading
  passes, at a folder or at the name, counts as one to the text.
  record-lint reports one that carries the edited mark all the same, and says of
  an overdue issue that the decision waits and the texts stay.
- A keep answer names the decision's rule texts, and its issue, to be put back.
- Where the rule is not armed, or starts later, nothing is asked and the three
  flags may still be given. A lint configuration that cannot be loaded asks for
  nothing: the decision is recorded and the fault is said on standard error.
- A verdict's pointer, the one decision abcd composes itself
  ([`18-ideate.md`](18-ideate.md)), carries `rule_texts: none`.
- A record is taken on trust: its declaration, edited mark, named issue, review
  mark and date are judged by their form, and nothing checks later that what
  they say is so, or what became of a held or withdrawn decision's texts.

**The review mark** (D39). The reviewed flag, given a decision's id, writes
`reviewed_by`, the fixed words `the person` (never a name or login), and `reviewed_at`, the instant in
UTC. It is a person's act: it refuses, exit 2 with nothing written, while the
away record holds, inside a run or under an agent host's session marker, and
unless standard input and standard output are both a terminal. It prints the
decision's line and writes the mark only when the person types the id back. A
mark is never overwritten; lines record-lint reports as not one are no mark, and
the mark is written in their place. A record whose line changed after it was
shown is refused.

**The keep answer** (iss-2612162232239900). The mark carries a third line,
`verdict`, the person's answer: `accepted` puts the decision in force, and a
mark written before the verdict existed reads as accepted. The keep flag beside
the reviewed flag answers `kept` instead, behind the same checks and the same
typed id: the decision is withdrawn and the earlier rule it would have changed
stands. The verdict shows in the record's own view (its status), in the list's
rows as a `[kept]` or `[accepted]` tail, and in the bare summary as a count of
decisions kept. A kept decision that a draft or planned intent, or an open
spec, still cites in its body is owed work on that plan: the build's
`kept_decisions` check and the readiness gate refuse the intent, naming each
kept decision and the criteria, by number, or the sections that cite it, until
the plan is reconciled. A mention is reconciled when the record writes it
`<dcn-id> (kept)`, or names it no more (dcn-2612162343092142). The keep flag
goes on the reviewed flag until the review's rename to a sub-verb is built
(dcn-2612162343149532). The keep answer ends naming the earlier rule kept, each plan that needs rework and where it
relied on the decision, and the command that runs the readiness gate.

The writer resolves the checkout root as the ADR form does, and refuses, exit
**2** with nothing written, outside a checkout, in a repository without the
shared tier `.abcd/work/` (naming ahoy's install, which lays it; the writer
creates `decisions/` inside an existing tier and never the tier itself), and for
a text with nothing slug-able in it. Both writes, a decision and an ADR, back off
with exit **3** and nothing written in a main checkout two or more live sessions
started in, and the refusal names the worktree store (iss-2610240859590333), and
so they do in any main checkout an agent's session runs them in (an agent host's
session marker or a stage of a run set), whatever the count, the refusal naming
the command that makes a worktree (iss-2612111035265445). Nor will a linked
worktree do where git ignores what would be written: the write is refused there
as well, and the message says what a person can still do, if anything
([`06-capture.md`](06-capture.md)).

## Listing the decisions

Bare `abcd decide` reads the folder and draws a summary (Design labs, CLI
output): the decisions counted over a tree by period (this week from Monday,
the rest of this month and last month by name, earlier), the ADRs counted, the
newest decision cut at a word with its date in grey, and the list as the next
move. With its list flag it prints the newest twenty records, newest first,
one row per record: the id, then the decision without its date, cut at a word;
its all flag, with the list flag or alone, prints every record. The JSON
form is `[{id, date, slug, path, text}]`, with each optional field and the
review mark's `verdict` where the record carries one, whichever form is asked,
every decision, an empty array for an empty folder. A file in the folder the reader cannot take as a record is named
on stderr with its reason. Where a frozen `.abcd/work/DECISIONS.md` also exists
(a managed repository adopted before the folder), the list ends by naming it as
earlier history it does not list. The listing reads only the folder, keeps no
index file, and writes nothing; exit **1** when the folder cannot be read.

## Minting an ADR

Given the ADR flag and the quoted title as its one operand, the JSON form emits
`{ "id": "adr-<stamp>", "slug": "<kebab-case>", "title": "<title>",
"date": "YYYY-MM-DD", "path": ".abcd/development/decisions/adrs/<stamp>-<slug>.md" }`
and writes that one file, laying the store's directories down first where the
checkout does not already hold them. Nothing else lands on disk. The plain render
names the id, title, date and path, and the status the record lands with, leaving the slug to the path. Exit 0 when the record lands, exit 2 for
an operand fault — the ADR flag with no title, or a title with nothing slug-able in
it — with nothing written.

**The path is relative to the repository root, from anywhere in the tree.** The
front door resolves the checkout root before it builds the request, so a mint
from a package directory lands in the checkout's own store and no second store
appears beneath the caller. The resolution is
[`gitutil.CheckoutRoot`](../../../../internal/gitutil/repo.go), the same one
`capture` addresses its ledger through — git's toplevel where git will name one,
and a refusal in the two remaining states rather than a guess: a repo-shaped tree
git will not answer for, and no repository above at all. Outside a checkout the
verb therefore exits **2** and writes nothing, because there is no decision store
to address and laying one where the caller stood is what a lost record looks like
one directory further out. It deliberately does not fall through to a marker
walk, which would accept any directory carrying the name (iss-2609090947359464).

A decision store found **below** the checkout root, on the chain between the
caller and it, is named on stderr and left untouched — the deposit an
unresolved front door leaves behind, reported to the person standing over it
rather than stepped over in silence. The note states what is there; moving a
record is a judgement no verb makes.

The title is one quoted operand. It reaches the committed filename by way of the
derived slug, so it passes the canonical scanner before anything is derived from
it, exactly as the intent store's quoted-text create does.

## The id is minted, never counted

The id is `adr-<yymmddHHMMSS><rrrr>` — the twelve-digit UTC second stamp and the
four-digit uniform suffix every other minting family draws through
`recordid.Minter` ([adr-45](../../decisions/adrs/0045-record-ids-are-timestamp-numeric-and.md),
mechanics per spc-33). The mint reads **no maximum**: not the store's, not the
citations'. That is the property the family was moved for. A hand-numbered
ordinal is allocated by reading the directory, so two branches deciding on the
same day allocate the same number — which is what happened when `0055` and
`0056` were each minted twice, and it is the collision the ruling of 2026-09-01
([dcn-2609010000000007](../../../work/decisions/dcn-2609010000000007-adrs-take-timestamp-ids-through-the-same.md)) closed by construction.

The filename is the stamp followed by the slug, so a directory listing is in
decision order and the two vintages do not interleave: every ordinal is shorter
and smaller than every stamp, so the hand-numbered records sort first in both
the lexical listing and the numeric index order.

**`0001`–`0058` keep their ids and their filenames.** Nothing is renumbered, and
every reader of an ADR id admits both vintages: dispatch on `adr-45` and on a
stamped id both resolve, and the record gates pass over freshly minted stamped
skeletons. What they do not share is one derivation. `recordid.CanonADRID` (for
a cited id) and `recordid.ADRFileID` (for a filename) are the canonical pair,
and the citation resolver, the `abcd <record-id>` dispatch, `decide` itself and the `adr_id_unique` gate call them, as do the record resolver (`internal/core/record`), the intent start-check and reclassify readers, the drain rule and the implement loop's brief. Three readers still carry their own: the `record_schema` gate and
the context-citation-currency gate share a locally defined handle regex and
ADR-filename regex inside `internal/core/lint` (taking `recordid.FilenameNumRe`
for itd, spc and iss but not for adr); the site's decisions index derives
handles in `internal/core/site` with its own pattern, importing
`core/recordid` only for the store paths; and the lifeboat re-implements the pair as
`gvCanonADRID` / `gvADRIDFromFilename`, whose own comment records that it
agrees with the other two by inspection. The lifeboat's native ADR source adds
a fourth local filter for numbered filenames. Four parallel derivations agreeing
by inspection is the shape a divergence hides in, and consolidating them is
open work rather than a claim this chapter can make.

## Accepting a decision

The accept sub-verb, given an adr id, moves a record from `proposed` to `accepted` and
stamps who accepted it and when (iss-2610040758569116). It rewrites exactly
three frontmatter lines — `status: accepted`, then `accepted_by: "the person"` and
`accepted_at: <RFC 3339 instant, UTC>` directly beneath it — and leaves every
other byte of the record as it read it. The status and the id are read as the
scalars they spell, so a quoted `"proposed"` or `'proposed'` is proposed; on
the status line only the value changes, keeping the author's quote style, a
trailing comment and the record's line ends. The acceptor is always the fixed words
`the person`, never a git author name or login: a committed record is public,
and the commit that lands the stamp already names its author, so no author
name need be configured. Either id vintage is accepted, as
everywhere else a decision is cited.

Only a proposed record is accepted. One that is already `accepted`, or
`superseded` or `deprecated`, is refused at exit **2**, naming the status it
found, so the stamp that records who accepted a decision is never overwritten.
An id naming no record, a frontmatter id that disagrees with the filename, and a
duplicated frontmatter key are refused the same way. Nothing is written on any
refusal, and each carries its code: `decide/unknown-adr`, `decide/not-proposed`
and `decide/malformed-adr`. A record that cannot be read or
written is a fault at exit **1**. The JSON form emits `{ "id", "path", "status",
"accepted_by", "accepted_at" }`. Like the two writes above, it backs off with
exit **3** in a main checkout two or more live sessions started in, or one an
agent's session runs it in.

An agent may run it as well as a person (the product thinker's ruling of
2026-10-09, dcn-2610090000000001). The stamp is the fixed words
`the person`, whoever ran the verb; the commit that lands the acceptance names
its own author and carries the agent's `Assisted-by:` trailer, which is the
disclosure; so the
guard does not hold the verb back as one of the person's own acts, the way it
holds the flip of a sources-ledger line.

A mistyped accept, one or two letters from it, is refused at exit 2 with a
did-you-mean, whether it stands alone or before an adr id, rather than refused
as a lone word or a second operand without naming the sub-verb.

## What the verb does not do

It writes an **empty** record. The four sections the store README specifies —
Context, Decision, Alternatives Considered, Consequences — arrive as the
questions they answer, and the record lands with `status: proposed`, because a
freshly minted file is a draft whose decision is not yet locked and only its
author can say otherwise. The author accepts it, through the accept sub-verb,
in the change that states the decision in force.

It does not maintain the store README's index table, and it does not link the
record to anything. In this repository that table is a generated region,
rewritten from the records by the generator the store README names, so a new
record or a changed status is picked up by rerunning it rather than by a hand
edit. A row's title is the record's H1 and its status and date its frontmatter,
so a wrong row is fixed in the record, and an accepted record's row changes
when the generator is rerun. Linking stays by hand: a supersession is a
declared pair the `record_schema` gate checks in both directions, and declaring
one is an act of judgement.

## Where this sits

- The store, its admission tests, its lifecycle and its index:
  [`decisions/adrs/README.md`](../../decisions/adrs/README.md).
- The record-id scheme the mint belongs to: invariant 11 in
  [`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md).
- The plugin surface: `commands/decide.md`.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd decide`

Sub-verbs: `abcd decide accept`.

| Flag | Type |
|---|---|
| `--adr` | bool |
| `--all` | bool |
| `--door` | string |
| `--file` | stringArray |
| `--keep` | bool |
| `--list` | bool |
| `--no-rule-text` | bool |
| `--reverse` | string |
| `--reviewed` | string |
| `--risk` | string |
| `--rule-issue` | string |
| `--rule-text` | stringArray |

### `abcd decide accept`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
