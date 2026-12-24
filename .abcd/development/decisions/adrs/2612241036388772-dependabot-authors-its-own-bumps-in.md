---
id: adr-2612241036388772
slug: dependabot-authors-its-own-bumps-in
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-24T11:06:45Z
date: 2026-12-24
supersedes: null
superseded_by: null
related_intents: [itd-2612241036548918, itd-2609221842494980]
related_rfcs: []
related_adrs: [adr-2612162248157957]
---

# ADR-2612241036388772: Dependabot authors its own bumps in every repository abcd manages

## Context

[adr-2612162248157957](2612162248157957-the-dependency-bot-authors-its-own-bumps.md) made dependabot the author of its own bumps in abcd's repository. Its item 6 retired the re-author route here and kept it for managed repositories, where `abcd launch scaffold` still offers a workflow that writes each bump again as a commit by the repository's owner and force-pushes it over the bot's branch.

On 24 December 2026 the product thinker ruled that the same rule holds in every repository abcd manages ([dcn-2612241036379340](../../../work/decisions/dcn-2612241036379340-2026-12-24-the-product-thinker-ruled.md)). One cost of the old route: a repository that refuses forced pushes on the bot's branches cannot use it without excepting the App from that rule.

The attribution gate that refuses a machine author is abcd's own (`scripts/check-attribution.sh` and its workflow). abcd lays neither in a managed repository, and no ruleset it applies looks at an author, so nothing abcd sets up there refuses the bot's commit, apart from the old workflow itself where it is still installed.

An accepted record is not edited, so this record carries the change.

## Decision

This record amends adr-2612162248157957. It replaces the last sentence of that record's item 6; the rest stands.

1. **Dependabot authors its own bumps in every repository abcd manages.** We will offer no route that lands a bump under a person's name instead: not the re-author workflow, and not the command that does the same by hand (`abcd launch reland`). The ruling named the workflow's alternative author; that it takes the hand command too is the technical facilitator's reading. One case is not covered: in abcd's own repository the gate admits the bot for the dependency files its declaration names and refuses it on a workflow file, so a pinned-action bump there is still landed by a person, as adr-2612162248157957 says. That stands until the product thinker rules on widening the bound.
2. **Nothing abcd lays in a repository or runs there will force-push.** By a force-push we mean a push that moves an existing ref to a commit that does not descend from its tip. Deleting a spent branch under a lease is not one: the lease makes the deletion fail when the branch has moved, so the sweeps that delete that way must keep it. This definition is the technical facilitator's reading of the ruling.
3. **Nothing replaces the workflow.** A managed repository gets no attribution gate from abcd, so there is no bot to admit and no declaration to lay. A repository with a check of its own that refuses a bot's commit decides for itself whether to admit it.
4. **A repository that already has the workflow is told, not changed.** `abcd ahoy` will name the leftover files and give the removal steps: any rule that requires the old check, and any exception a rule gave the App for this route, first, then the App's access to the repository, then its two Dependabot secrets, then the files. The files go last because they are all abcd can see; once they are gone it can no longer mention the App or its key. abcd carries out none of these steps. They are the repository's owner's.

## Alternatives Considered

- **Keep the re-author workflow on offer (item 6 as it stood).** Rejected by the ruling: it names a person as the author of a change a bot wrote, and it needs an App, a stored key and a forced push over a branch another party writes to.
- **Keep it on offer, but push to a new branch and open a second pull request.** This removes the forced push and nothing else, and the App would need the right to open pull requests. Rejected by the ruling, which leaves no alternative author.
- **Lay abcd's own attribution gate and bot declaration in managed repositories.** This would add a gate those repositories have not asked for, only to exempt the bot from it. Rejected: it solves a problem abcd does not cause there.
- **Offer nothing, and name the old workflow where it is installed (chosen).** One rule everywhere, fewer parts, and no file removed without its owner.

## Consequences

- A bump in a managed repository merges as dependabot wrote it, under whatever checks that repository has.
- The bound the old workflow judged (the declared bot, one commit, only the manifest files) is judged nowhere in a managed repository. It never stopped a merge there: it only decided which bumps were re-authored. The bound in brief invariant 20 is abcd's own gate's.
- A bump's checks run as dependabot's own event, without the repository's Actions secrets. The re-authored push ran them with those secrets, so a check that needs one will now fail on a bump. That is the safer state; running bumps on `pull_request_target`, or copying secrets into the Dependabot secrets, would undo it.
- `abcd launch scaffold --dependency-reauthor` and `abcd launch reland` go, which breaks a script that calls either. The intent that builds this, itd-2612241036548918, is declared breaking for that reason.
- Until that intent ships, the workflow is still on offer; this record states the rule, and nothing enforces it yet.
- Shipped itd-2609221842494980 describes a route that no longer exists once it does.
- The draft itd-2609301020001595, which would re-author a pinned-action bump, and the remedy of iss-209 behind it, rest on the retired route and have to be rethought before either is built.
