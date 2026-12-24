---
id: itd-2612241036548918
slug: in-every-repository-abcd-manages
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
refines: [itd-2609221842494980]
related_intents: [itd-2609301020001595]
related_adrs: [adr-2612241036388772, adr-2612162248157957]
related_issues: [iss-2612230851104775, iss-2612162322554242, iss-2611220956420939, iss-2612021307194985]
severity: minor
impact: breaking
origin: researcher-authored
production_mode: hand-written
---

# Dependabot's updates stay its own in every repository abcd manages

## Press Release

> **In every repository abcd manages, dependabot is the author of its own dependency updates.** abcd no longer offers a workflow that writes each update again under the owner's name, or a command that does it by hand. A repository that still has the old workflow is told so by `abcd ahoy`, which lists the files to delete and the app and secrets to remove.
>
> "I set up an app, stored its key and gave it write access, all so that updates I never wrote would carry my name," said Kira, who leads three open-source projects with abcd. "Now ahoy told me what to delete, and the updates merge as what they are."

## Why This Matters

abcd's own repository let dependabot author its bumps on 16 December and dropped the workflow that re-authored them (adr-2612162248157957). It went on offering that workflow to managed repositories. There it costs the owner a GitHub App with write access, a private key stored as a secret, and a forced push over the bot's branch. In return the history says a person wrote a change they did not write. A repository that refuses forced pushes on the bot's branches cannot use it at all.

The product thinker ruled on 24 December that the same rule holds everywhere (dcn-2612241036379340, adr-2612241036388772).

**What was checked.** The gate that refuses a machine author is abcd's own script and workflow. `abcd launch scaffold` lays neither, and the hooks `abcd ahoy install` lays judge commits made in a clone, not the bot's commits on the forge. So removing the route leaves nothing in a managed repository that refuses the bot, and nothing has to be laid in its place.

### Who it is for

- The person who looks after a repository abcd manages and gets dependabot's pull requests.
- The person who opted in to the old workflow and now has an app, two secrets and three files to clear away.

### What a person sees

- `abcd launch scaffold` lays the release files and nothing about dependency updates.
- `abcd ahoy`, in a repository that still has any of the old files, names the ones it found and the steps that remove them, the app and its secrets last.
- `abcd launch reland` and `--dependency-reauthor` are gone. Someone who types either gets the usual answer for a command or flag abcd does not have.

### Decomposition

| Part | Type | Home |
| --- | --- | --- |
| dependabot is the only author of its bumps, and abcd offers no other | trust rule | adr-2612241036388772, brief invariant 20 |
| the workflow, the hand command and the board row go; ahoy names what is left behind | capability | this intent |
| the scaffold and board chapters say so | plumbing | the brief, in the change that builds it |

## Mechanism

We expect bumps in managed repositories to merge under their own checks with no re-authoring, because nothing abcd lays there refuses a bot's commit. This would be shown wrong by a managed repository where a file abcd laid refuses a dependabot bump because of who wrote it.

## Scope Conditions

- Repositories hosted on GitHub whose dependency updates come from dependabot.
- A repository whose own checks refuse a bot's commit has to admit the bot itself; abcd neither adds nor changes such a check.

## What's In Scope

- `abcd launch scaffold`: the `--dependency-reauthor` flag, the opt-in read from `.abcd/config/dependency-reauthor.conf`, the three templates and their audit profile and pin upkeep.
- `abcd launch reland`, the package behind it, and the board's `bumps:` row and `dependency_bumps` field, which only count what that command would land.
- A gap in `abcd ahoy` for the leftover files.
- The command pages, the generated reference and the brief, kept in step.

## What's Out of Scope

- Deleting anything in a managed repository, or removing an app or a secret for its owner.
- Laying an attribution gate in managed repositories.
- abcd's own gate and its declaration, which already admit the bot.
- How a pinned-action bump carries its scaffold template with it (itd-2609301020001595, iss-209).

## Acceptance Criteria

- **Given** any repository, **when** `abcd launch scaffold` runs, with or without `--confirm`, **then** it plans and writes no file about dependency updates, even where `.abcd/config/dependency-reauthor.conf` exists.
- **Given** the built command, **when** its commands and flags are listed, **then** neither `launch reland` nor `launch scaffold --dependency-reauthor` is there, and calling either exits as an unknown command or flag does.
- **Given** a repository holding one or more of `.github/workflows/dependency-reauthor.yml`, `.abcd/development/release-gate/dependency-reauthor.sh` and `.abcd/config/dependency-reauthor.conf`, **when** `abcd ahoy` runs, **then** it reports one gap that names exactly the files found, says dependabot now authors its own updates, and gives the removal steps: delete those files in one change, then uninstall the app if no other repository uses it, then delete the secrets `DEPENDENCY_REAUTHOR_APP_ID` and `DEPENDENCY_REAUTHOR_APP_KEY`.
- **Given** that repository, **when** `abcd ahoy install` runs, `--yes` included, **then** none of those files is changed or deleted, and the gap is still reported.
- **Given** a repository with none of those files, **when** `abcd ahoy` runs, **then** it says nothing about dependency updates.
- **Given** the board in a repository that holds the old declaration, **when** it renders as text or as JSON, **then** it has no `bumps:` line and no `dependency_bumps` field.
- **Given** the files abcd lays in a repository and the code abcd runs, **when** they are searched by a test, **then** none force-pushes.
- **Given** the command pages, the generated reference and the brief, **when** the change lands, **then** none describes the re-author workflow or `launch reland` as something abcd offers.

## Open Questions

_None open._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker ruled one rule for every repository, and the old route costs each owner an app, a stored key and a forced push to record an author who did not write the change; shown wrong by a managed repository where a file abcd laid refuses a dependabot bump because of its author
