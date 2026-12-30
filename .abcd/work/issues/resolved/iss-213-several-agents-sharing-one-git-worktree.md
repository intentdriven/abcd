---
schema_version: 1
id: "iss-213"
slug: "several-agents-sharing-one-git-worktree"
severity: "major"
category: "process"
source: "user-observation"
found_during: "install-test round with concurrent agents (2026-08-11)"
found_at: ".abcd/work/CONTEXT.md"
related_intents: [itd-148]
deferred_after: v0.19.1
deferral_reason: "Still true in part. On main: each session's worktree has a place in abcd's store (itd-2609091014076309), abcd's record writers refuse an agent in a main checkout and anyone in one that two live sessions started in, the host's file tools are refused writes in a shared one outside the local tier, and preflight mints a receipt only for a tree that matched HEAD at its start and its end. Not built: a shell command that writes, commits or switches branch in a shared checkout is not refused. It can wait one release: a worktree of its own is the standing rule for a second session. It waits on itd-148 (spc-42) being delivered."
resolution: "Every agent and sub-agent is now refused a change in the main checkout of a repository abcd manages: a branch switch, a commit, a rebase that is no fast-forward of the default branch, and a write to a tracked file by a shell command or a host file tool. The agents of the report can no longer switch one checkout under each other; each works in a worktree of its own (itd-148). Not refused: a program that writes files its command line does not name, and a command whose folder the line does not fix."
impact: fix
resolved_by:
  intent: "itd-148"
  spec: "spc-42"
---

Several agents sharing ONE git worktree silently invalidated a verification result and came close to losing committed work. Observed repeatedly during the 2026-08-11 install-test round, in a repo that is about to run more agents, not fewer.

What happened, in one session: the working tree was switched under an in-flight agent three times (to main, to a second agent's branch, and to a dependabot branch); a "git rebase origin/main" silently rebased MAIN because the branch had changed underneath between the checkout and the rebase; a "git checkout" failed with "error: could not detach HEAD" as a transient race against another agent's git process, succeeding on retry with no lock present; and a "make preflight" running in the background spanned two branch switches, so its exit 0 described no tree in particular.

The last one is the dangerous member of the set. A long verification (preflight is several minutes here) that reports clean while the tree changes beneath it is a FALSE GREEN of the kind the loud-staging principle exists to refuse — and unlike a red result, nothing about it invites a second look. A change verified that way could merge on the strength of a run that never saw it. In this round the result was noticed and discarded, and CI was used as the authority instead; that was luck and vigilance, not a property of the setup.

The near-miss on work: two commits existed only on a local branch while another agent was pruning branches and worktrees. Pushing early is what protected them, which is a habit rather than a guarantee.

Directions, none adopted. Give each agent its own git worktree (git worktree add), so branch state is per-agent and the whole class disappears — the harness already supports worktree isolation for subagents. Or, if a shared tree is kept, treat any verification longer than a moment as untrustworthy and defer to CI, and have agents assert the expected branch immediately before and after a long-running gate rather than assuming it held. Worth settling before the next multi-agent round rather than after the first bad merge.

## Deferral 2026-09-29

Deferred past v0.11.1: Carried by the planned itd-148, rewritten on 2026-09-29 to the product thinker's rulings and now blocked on the store draft itd-2609091014076309, which owns adding, listing and clearing away worktrees; the per-agent worktree direction this record proposed is the convention in AGENTS.md meanwhile. Owed: the store draft's planning interview with the product thinker, before which nothing from the store draft is built (ruling Q4, 2026-09-29); itd-148 waits on the store's verbs through its blocked_by (ruling Q2).

## Deferral lapsed 2026-10-23

The deferral past v0.11.1 lapsed long ago and is withdrawn, on the old-majors triage of 2026-10-23. It stays open until itd-148 ships. The reason it carried stays in the body above.

## What it waits on

It is carried by itd-148, which can now build on the shipped store intent itd-2609091014076309 and its verbs that add, list and clear away worktrees.

## Deferral 2026-12-23

Deferred past v0.19.1: Still true in part. On main: each session's worktree has a place in abcd's store (itd-2609091014076309), abcd's record writers refuse an agent in a main checkout and anyone in one that two live sessions started in, the host's file tools are refused writes in a shared one outside the local tier, and preflight mints a receipt only for a tree that matched HEAD at its start and its end. Not built: a shell command that writes, commits or switches branch in a shared checkout is not refused. It can wait one release: a worktree of its own is the standing rule for a second session. It waits on itd-148 (spc-42) being delivered.
