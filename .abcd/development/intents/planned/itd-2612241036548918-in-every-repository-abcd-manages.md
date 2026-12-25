---
id: itd-2612241036548918
slug: in-every-repository-abcd-manages
spec_id: spc-2612241128173222
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
reverses: [itd-2609221842494980]
related_intents: [itd-2609301020001595]
related_adrs: [adr-2612241036388772, adr-2612162248157957]
related_issues: [iss-2612230851104775, iss-2612162322554242, iss-2611220956420939]
severity: minor
impact: breaking
origin: researcher-authored
production_mode: hand-written
---

# Dependabot's updates stay its own in every repository abcd manages

## Press Release

> **In every repository abcd manages, dependabot is the author of its own dependency updates.** abcd no longer offers a workflow that writes each update again under the owner's name, or a command that does it by hand. A repository that still has the old workflow is told so by `abcd ahoy`, which says how to take back the app's access, delete its secrets and then delete the files.
>
> "I set up an app, stored its key and gave it write access, all so that updates I never wrote would carry my name," said Kira, who leads three open-source projects with abcd. "Now ahoy told me what to take back and what to delete, and the updates merge as what they are."

## Why This Matters

abcd's own repository let dependabot author its bumps on 16 December and dropped the workflow that re-authored them (adr-2612162248157957). It went on offering that workflow to managed repositories. There it costs the owner a GitHub App with write access, a private key stored as a secret, and a forced push over the bot's branch. In return the history says a person wrote a change they did not write. A repository that refuses forced pushes on the bot's branches cannot use it without excepting the app from that rule.

The product thinker ruled on 24 December that the same rule holds everywhere (dcn-2612241036379340, adr-2612241036388772).

**What was checked.** The gate that refuses a machine author is abcd's own script and workflow. `abcd launch scaffold` lays neither, the hooks `abcd ahoy install` lays judge commits made in a clone, and no ruleset abcd applies looks at an author. So nothing has to be laid in the workflow's place. The one thing abcd lays that can still stop a bump is the old workflow itself: until its files are deleted it runs on every bump, and fails where the owner or the app is not set.

### Who it is for

- The person who looks after a repository abcd manages and gets dependabot's pull requests.
- The person who opted in to the old workflow and now has an app, two secrets and three files to clear away.

### What a person sees

- `abcd launch scaffold` lays the release files and nothing about dependency updates.
- `abcd ahoy`, in a repository that still has any of the old files, names the ones it found and gives the removal steps. The rule that requires the old check goes first, then the app's access and its secrets, and the files last, because the files are the only part abcd can see: with them gone, it could never mention the app again.
- `abcd launch reland` and `--dependency-reauthor` are gone. Someone who types either gets the usual answer for a command or flag abcd does not have.

### Decomposition

| Part | Type | Home |
| --- | --- | --- |
| dependabot is the only author of its bumps, and abcd offers no other | trust rule | adr-2612241036388772, brief invariant 20 |
| the workflow, the hand command and the board row go; ahoy names what is left behind | capability | this intent |
| the scaffold and board chapters say so | plumbing | the brief, in the change that builds it |

## Mechanism

We expect bumps in managed repositories to merge under their own checks with no re-authoring, because, once the old files are gone, nothing abcd lays there refuses a bot's commit. This would be shown wrong by a managed repository where a file abcd laid refuses a dependabot bump because of who wrote it.

## Scope Conditions

- Repositories hosted on GitHub whose dependency updates come from dependabot. <!-- cond: cond-2612241128176004 -->
- A repository whose own checks refuse a bot's commit has to admit the bot itself; abcd neither adds nor changes such a check. <!-- cond: cond-2612241128178054 -->

## What's In Scope

- `abcd launch scaffold`: the `--dependency-reauthor` flag, the opt-in read from `.abcd/config/dependency-reauthor.conf`, the `dependency_reauthor` field, the three templates and their audit profile and pin upkeep.
- The old workflow's file name stays known to abcd, for the gap below and so that its job is never counted among a repository's checks. That exclusion goes by the file's name, whatever the file holds, and the note abcd prints for it stops calling it a file `abcd launch scaffold` writes.
- `abcd launch reland`, the package behind it, and the board's `bumps:` row and `dependency_bumps` field, which only count what that command would land.
- A gap in `abcd ahoy` for the leftover files.
- The command pages, the generated reference and the brief, kept in step, with `.abcd/README.md`, the entry in `ACKNOWLEDGEMENTS.md` and the comment in `.github/workflows/reservation-sweep.yml` that name the old declaration or script.

### What happens to the related issues

- Resolved by this change, because the code they ask to fix goes: iss-2612230851104775, iss-2612162322554242 and iss-2611220956420939.
- Narrowed: iss-2612021307194985 keeps the reservation sweep's app and loses the re-author half.
- Kept, and still open: iss-209 and the draft itd-2609301020001595, whose route put a person's name on a pinned-action bump and has to be rethought, and iss-2610262037198530, which is about the trailer that draft would write.

## What's Out of Scope

- Deleting anything in a managed repository, or removing an app or a secret for its owner.
- Laying an attribution gate in managed repositories.
- abcd's own gate and its declaration, which admit the bot inside their bound: its Go and documentation dependency files. Whether to widen that bound to pinned actions is a separate decision.
- How a pinned-action bump carries its scaffold template with it (itd-2609301020001595, iss-209).

## Acceptance Criteria

- **Given** any repository, **when** `abcd launch scaffold` runs, with or without `--confirm`, **then** it plans and writes no file about dependency updates and its JSON has no `dependency_reauthor` field; where `.abcd/config/dependency-reauthor.conf` exists, its report says the old workflow is no longer kept current and points to `abcd ahoy`.
- **Given** the built command, **when** its commands and flags are listed, **then** neither `launch reland` nor `launch scaffold --dependency-reauthor` is there, and calling either exits as an unknown command or flag does.
- **Given** a repository that holds the declaration `.abcd/config/dependency-reauthor.conf`, or a `.github/workflows/dependency-reauthor.yml` or `.abcd/development/release-gate/dependency-reauthor.sh` with a comment line among its first 20 lines naming `abcd launch scaffold --dependency-reauthor`, **when** `abcd ahoy` runs, **then** it reports one gap that names exactly those files. The gap says abcd leaves dependabot's updates under dependabot's name, where the workflow is among the files, that it can go on rewriting them, while its app and owner are set up, until the steps are done, or, where nothing stands at its declaration's path or its script's, that its run fails on every pull request until the workflow is deleted, and that an update can then be merged as it is once the repository's own checks allow it, whatever the old check `reauthor` says. The test uses copies of the workflow, script and declaration that a released abcd laid, kept as fixtures; the workflow opens with its `name:` line, so its comment is not its first line.
- **Given** that gap, **when** its steps are read, **then** they come in this order: take the check `reauthor` out of any rule that requires it, and the app, its name noted first, out of any exception a rule gave it for this route; take this repository out of the access of the app whose id and key the two secrets hold, unless something else here uses that app, and delete the app or its key only when nothing else uses it, in this repository or another; delete the Dependabot secrets `DEPENDENCY_REAUTHOR_APP_ID` and `DEPENDENCY_REAUTHOR_APP_KEY`, or, where they belong to the organisation and another repository uses them, take this repository out of their access; last, delete the files in one change. They say an update may show a failing `reauthor` run until the files go.
- **Given** a workflow or script at one of those paths without that comment, or one that is reached through a link, is not a regular file or is too large to read safely, **when** `abcd ahoy` runs, **then** it is not counted, and with no other leftover nothing is said about dependency updates.
- **Given** any of those files with hostile content, **when** the gap is printed as text or JSON, **then** every word of it is abcd's own: the names come from abcd's constants, and nothing read from the file is shown.
- **Given** a repository with the gap, **when** `abcd ahoy install` runs, `--yes` included, **then** no such file is changed or deleted, no approval is asked for it, it is not counted as remaining, and `abcd ahoy` still reports it: the gap is advice, neither required nor something install can resolve.
- **Given** a repository with a file at `.github/workflows/dependency-reauthor.yml`, whatever it holds, **when** the remote baseline is audited or applied, or the runbook's checks are derived, **then** the check `reauthor` is never proposed as a required check and never listed among the runbook's. Where a ruleset already requires it, the audit still shows that, because the first removal step needs the owner to see it.
- **Given** the board in a repository that holds the old declaration, **when** it renders as text or as JSON, **then** it has no `bumps:` line and no `dependency_bumps` field.
- **Given** every push abcd composes and every file it lays, **when** a test reads each push's arguments and each laid file, **then** none can move an existing ref to a commit that does not descend from its tip: no `--force`, `-f`, `--force-if-includes` or `--mirror`, and no refspec opening with `+`. A lease (`--force-with-lease`) appears only on a push that deletes a ref, and every deletion abcd runs, or writes into a file that runs, carries one, as the reservation sweep and the branch sweep do; a deletion it only prints for a person is not held to this. No forge call abcd makes updates a ref with force. The one forced push abcd asks for is there so that its guard can be seen to refuse it, in a repository with no remote; two help texts quote one as text.
- **Given** the command pages, the generated reference, the brief, `.abcd/README.md`, `ACKNOWLEDGEMENTS.md` and the workflows' comments, **when** the change lands, **then** none describes the re-author workflow or `launch reland` as something abcd offers, and the page for `abcd ahoy` says that an update's code must never run with a secret or with a token that can write, and names, as examples, `pull_request_target`, copying Actions secrets into the Dependabot secrets, a `workflow_run` job that checks out the update's code, and a raised `permissions:` block in a job that runs that code.

## Open Questions

_None open._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker ruled one rule for every repository, and the old route costs each owner an app, a stored key and a forced push to record an author who did not write the change; shown wrong by a managed repository where a file abcd laid refuses a dependabot bump because of its author
