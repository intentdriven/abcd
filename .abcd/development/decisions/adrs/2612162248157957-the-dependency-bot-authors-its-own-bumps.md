---
id: adr-2612162248157957
slug: the-dependency-bot-authors-its-own-bumps
status: accepted
accepted_by: "REPPL"
accepted_at: 2026-12-16T22:48:49Z
date: 2026-12-16
supersedes: [adr-2609292116133348]
superseded_by: null
related_intents: [itd-2609221842494980]
related_rfcs: []
related_adrs: []
---

# ADR-2612162248157957: The dependency bot authors its own bumps inside the declared bound

## Context

[adr-2609292116133348](2609292116133348-a-dependency-bump-inside-the-bound-is-re.md)
kept the attribution gate refusing every machine author and had a workflow
re-author each in-bound dependency bump as the repository owner, with a GitHub
App doing nothing but pushing the result. That route needed an App, its private
key stored as two Dependabot secrets, a force-push onto the bot's branches, and
an owner who accepts that a workflow asserts their authorship with no person in
the loop. The history it produced also said something untrue: the owner is
named as the author of a change a bot wrote.

The product thinker ruled on 16 Dec 2026
([dcn-2612162243070521](../../../work/decisions/dcn-2612162243070521-the-product-thinker-ruled-on-16-dec-2026.md))
that dependabot authors its own updates, reversing their ruling of 22 Sep 2026
and the record above. The bound that record drew (one commit, the bot's own
identity, a branch under the bot's prefix, and only modifying the files a row
names) is kept; what changes is who the landed commit names as its author.

## Decision

We will admit the declared dependency bot as the author and committer of a
commit inside its bound, and no other machine.

1. **One declaration, read by the gate.** `.abcd/config/dependency-bot.conf`
   names the admitted bot by its exact git identity (`bot=<login> <email>`) and
   carries the ecosystem rows the re-author declaration carried
   (`ecosystem=<login> <branch prefix> <directory> <file>...`). The file was
   renamed from `.abcd/config/dependency-reauthor.conf` because its presence is
   the opt-in `abcd launch scaffold` reads for the re-author workflow, and this
   repository no longer opts in.
2. **The declaration is read from the range's base.** The gate runs from the
   head's checkout, so a declaration read from the tree under test is one the
   range being judged can write: a bot-identity commit could add a row naming
   any file, or the declaration itself, and pass. So the gate reads the file as
   the base of the range holds it (a pull request's base, a queue entry's base,
   a push's previous tip), as the re-author route read its bound from the pull
   request's base. A row admits nothing until the change adding it has landed
   through a person's review; a bot commit that touches the declaration is
   outside the bound whatever a row names; a base without the file admits no
   bot, and a range whose base is not a commit is not judged at all.
3. **The bound is judged from the commit.** `scripts/check-attribution.sh`
   runs on a pull request's range, on a merge-queue entry and on a push to
   main, and the last two carry no branch. So a commit is inside the bound
   when its author is a declared bot, both fields whole; it has exactly one
   parent; and its diff against that parent only modifies the content of
   regular files (mode 100644 before and after) one row of that bot names,
   each path matched whole, at that row's directory. A file added, deleted or
   renamed, a mode change or a symlink, a declared name in another directory,
   files of two rows in one commit, or a commit that changes nothing is
   outside. The branch prefix and
   the one-commit branch rule are not judged, and the gate says why; each bot
   commit is judged on its own parent instead, which bounds what it can change
   to the same files whatever branch carried it.
4. **What is admitted inside the bound.** The bot as author, and as committer
   when it is that too; any other committer is judged as usual (the forge's
   `GitHub <noreply@github.com>`, which commits the bot's changes, already
   passes). The missing-trailer refusal is waived for that commit only; the
   footer, co-authorship and abcd-label rules still apply to its message, and
   the session-URL check runs as on every commit.
5. **Outside the bound nothing changes.** A bot commit outside it is refused
   like any machine, with the clause it broke named first; every other bot,
   and the bot's name at any other mailbox, is refused as before.
6. **The re-author route retires.** `.github/workflows/dependency-reauthor.yml`
   and `scripts/dependency-reauthor.sh` are removed from this repository. The
   App and its two Dependabot secrets are the person's to delete. The scaffold
   that lays the route in a managed repository stays as it is.

## Alternatives Considered

- **Keep re-authoring as the owner (adr-2609292116133348).** Rejected by the
  ruling: it records a person as the author of a change a bot wrote, and it
  costs an App, a stored private key and a force-push onto the bot's branches.
- **Admit any bot on a manifest-only commit.** Rejected: a bound tied to one
  declared identity keeps every other machine out, and a second bot is a change
  to the declaration a person reviews.
- **Judge the branch in a separate pull-request workflow.** Rejected: a squash
  merge of the bot's pull request makes a new commit on main that no
  pull-request run saw, so the gate must judge the commit by itself anyway.
- **Admit the declared bot inside the commit-judged bound (chosen).** The
  history says truthfully who wrote each bump, and the exception is one
  identity, one set of files, and one change kind.

## Consequences

- A bump inside the bound passes the attribution gate as dependabot wrote it,
  and lands with no person re-authoring it.
- The bot appears in the contributor list, and the rule that every commit is a
  person's has its first stated exception; a change to that exception is a
  change to this record and to the brief invariant that cites it.
- Identity fields are text a committer writes, so a commit can claim the bot's
  identity; what it can change is still the files the base's declaration names
  and nothing else, never the declaration itself, and the pull request carrying
  it is a person's to review. The bound judges which files a
  bump changes, never what it writes in them, as before.
- An Actions bump stays outside the bound (a workflow file is never a
  manifest) and is still landed by a person.
- `abcd launch reland` and the status board's bumps row read the re-author
  declaration, so in this repository they now report that none is declared.
