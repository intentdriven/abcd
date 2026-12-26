---
schema_version: 1
id: "iss-2612232149566399"
slug: "you-set-abcd-up-to-keep-its-records-out"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/occupancy/occupancy.go"
remedy: "Before writing a record in a linked worktree, ask git whether its path is ignored. If so, write nothing and name the ignoring line, the main checkout and the command to type there. Do not take a submodule for a linked worktree, and say what a build or drain lane does in such a repository, since its records are lost today too. Letting agents write in a main checkout that ignores `.abcd/` needs a later decision refining dcn-2612111200395493. Test, failing today: with visibility public, `capture` in a linked worktree is refused and names the main checkout; with visibility private it still writes."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: it has stood since v0.19.0, so this cut makes nothing worse, and it was confirmed only while the cut was being tested. The record is not deleted: it stays in the worktree's folder, the clean-up names that folder before it removes it, and the automatic sweep keeps such a worktree. Repositories set to private, and those that commit .abcd/, are not affected. The first step, refusing the write and naming the main checkout, is built right after the release."
resolution: "Where git ignores your records, as in a repository set up as public, abcd no longer says it filed one that no commit can carry: it writes nothing, names the ignore line and, where you have a main checkout, what to do there, and a build or a drain stops at the start with nothing reserved."
impact: fix
resolved_by:
  commit: "e183bd024a7308248dca13562bd26078d5160087"
---

You set abcd up to keep its records out of git (`--visibility public`), and later ask your agent to file a bug. It reports success. Your own list still says 0 open issues, even after the agent's branch is merged. The issue sits only in the agent's separate working copy and goes when that copy is removed. An agent also cannot see or close issues you filed. The cause: since v0.19.0 abcd sends agents to a linked worktree to write records, and there git ignores the whole `.abcd/` folder, so no commit can carry them back. A `.gitignore` line such as `work/` does the same in any repository. The setting leaves a repository that already commits `.abcd/` alone. The removal is not silent: `ahoy worktree prune` names the folder. Seen in throwaway repositories.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: it has stood since v0.19.0, so this cut makes nothing worse, and it was confirmed only while the cut was being tested. The record is not deleted: it stays in the worktree's folder, the clean-up names that folder before it removes it, and the automatic sweep keeps such a worktree. Repositories set to private, and those that commit .abcd/, are not affected. The first step, refusing the write and naming the main checkout, is built right after the release.

Added 23 December 2026: builds and drains stop in such a repository too. Git ignores the plan as well, so it never reaches origin, and `abcd build` of an intent reserves it, opens a lane and is then refused at the brief, each time; the advice to land the plan on the default branch first cannot be followed there. `abcd drain` plans from origin and says that nothing eligible is left while issues are open in the checkout. The first step of the repair should say so at the start of both, before anything is reserved. Seen in two throwaway repositories set to public.

Added 24 December 2026, from a comparison of all the open records with each other: Ask the ignore question in one function beside `gitutil.CheckIgnored` that returns the deciding file and line; iss-2612232152004764 and iss-2612232328358294 need the same answer. `CheckIgnored` reads a failed git as nothing ignored, which would let the write through, so report the failure. It also switches off the person's own ignore file, which can keep a record out of git too. Test that case under a temporary home. iss-2612232223253714 needs only a yes or no from the same function.
