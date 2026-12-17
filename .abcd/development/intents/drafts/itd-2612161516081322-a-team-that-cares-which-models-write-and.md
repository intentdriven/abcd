---
id: itd-2612161516081322
slug: a-team-that-cares-which-models-write-and
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612161516007424]
related_intents: [itd-2612161234177016, itd-2612161516090811]
related_adrs: [adr-2612161234535631, adr-2612100728170293]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A team may set a policy on pull requests by the models that made them

## Press Release

> A team that cares which models write and review its code can set a policy on its pull requests by the models that made them. Because every commit and pull request abcd writes names the model behind each role, a team can list in its repository the models it will not accept for a role, and abcd marks a pull request that used one, naming the role, the model and the team's rule, or leaves it unlanded until a person looks, as the team chose. Nothing is set by default: a team that writes no policy sees every pull request as before. The policy only judges what a pull request records; it never chooses a model, and which model meets each class stays each person's own setting.

## Why This Matters

> The product thinker ruled on 16 December that the map from abcd's classes to real models is each person's own setting, and that a team may choose to ignore a pull request because of the models used, a choice that is optional and the team's own (dcn-2612161515497836). Once each person maps the classes, two members of one team can send pull requests built and reviewed by different models. A team with a reason to care, such as a vendor its contract excludes or a model it found too weak to review its code, has no way today to see that at a glance or to hold such a pull request back. The facts already travel with the change once itd-2612161516007424 names each role's model on the commit and the pull request; this intent lets a team act on them, and leaves a team that does not care untouched.

## Mechanism

> We expect a team's model policy to catch the pull requests it targets because it reads only the per-role model lines abcd writes from the run's receipts (itd-2612161516007424), the same facts the reader sees, and judges them with a rule the team wrote at the base, so the change under judgement cannot rewrite it. This would be shown wrong if a pull request whose commits name a model the policy lists for a role landed unmarked, or if a change that edits the policy was judged by its own edited version.

## Scope Conditions

- Pull requests whose commits abcd composed, carrying the per-role model lines of itd-2612161516007424. A commit written by hand, or by a tool other than abcd, carries whatever its author wrote, and the policy reads it as that author's claim.
- A model named as asked rather than served, such as a host-route role's, is judged as asked; the policy cannot know what the host actually ran.
- The policy is a repository's choice, read from the merge base with the default branch as every role input is (adr-2612161234535631). It spends no money and routes nothing, so adr-2612100728170293 does not bear on it.

## Acceptance Criteria

- **Given** no model policy in the repository, **when** abcd opens or lands a pull request, **then** nothing about the models used changes what happens to it. *(Proposed; unconfirmed.)*
- **Given** a policy at the base that marks pull requests whose reviewer ran on a listed model, **when** abcd opens a pull request one of whose commits names that model for a reviewer, **then** the pull request body carries a line naming the role, the model and the policy's file, and the pull request otherwise proceeds. *(Proposed; unconfirmed.)*
- **Given** a policy at the base that holds such pull requests, **when** the facilitator is on auto and the pull request is ready to land, **then** it waits for a person, naming the role, the model and the policy's file. *(Proposed; unconfirmed.)*
- **Given** a change that edits the model policy itself, **when** a lane reviews and lands it, **then** the policy at the base judges it, never the version the change brings. *(Proposed; unconfirmed.)*
- **Given** a policy line that names a role or a model in a form abcd cannot read, **when** abcd reads the policy, **then** it refuses it naming the line and the file, and never reads it as matching nothing. *(Proposed; unconfirmed.)*

## What's Out of Scope

- Choosing or refusing a model before a run: which model meets each class stays the person's own setting (adr-2612100728170293), and a project's least acceptable reviewer is itd-2612161234177016's project minimum.
- Pull requests abcd does not open or land; a team that wants the check on those uses its forge's own rules over the recorded lines.

## Open Questions

- **Where the policy lives.** A key in the repository's `.abcd/config.json` beside the role layer of itd-2612161234177016, or a file of its own.
- **Overlap with the project minimum.** A policy that holds a pull request reviewed by a weak model judges after the run, while itd-2612161234177016's project minimum refuses the run before it starts; whether a team needs both is for the product thinker.

## Typed Links

- builds on itd-2612161516007424: the per-role model lines this policy reads.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
