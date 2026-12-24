---
schema_version: 1
id: "iss-2612231537189535"
slug: "a-repository-loses-what-it-added-to-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/root.go"
remedy: "In `resolveFrom`, a `.abcd` below the top counts as the root only when it holds `rules.json`, `guard.json`, `config.json`, `config/oracle-routing.json` or `memory.json`. Ask with `Lstat` and pass over a name only when it does not exist. Where the top is the home folder, keep today's answer. Keep the bound at the top (iss-2609012039211929). Amend the sentence in `.abcd/development/brief/05-internals/03-configuration.md` and the comments that repeat it. Give the empty folder a settings file in `TestResolveRootIsBoundedByTheWorkingTree`, `TestResolveRootFallsBackToTheGitMarkerWhenGitRefuses`, `TestRulesRootStopsAtGitToplevel` and `TestRootsForResolvesTheRepoLayerTheWayTheRulesLoaderDoes`. Test, seen failing first: below a folder holding only `development/`, the repository's blocker, text check and rules off switch still hold."
---

A repository loses what it added to the guard, its check of pull request text included, in a session that stands below a second `.abcd` folder holding only records, or nothing. Nothing says so. The rules loader, the guard and the layered settings take the nearest `.abcd` folder inside the working tree and do not ask whether it holds settings (`resolveFrom`, `internal/core/rules/root.go`), so the repository's own `.abcd/guard.json`, `.abcd/config.json` and `.abcd/rules.json` are not read. What ships in the binary, and the person's own layer, stay in force. Nearest-first is chosen so that a monorepo member governs its own subtree and the repository's choice holds from any nested folder; a folder without settings governs nothing, and that choice is lost. A folder with settings of its own governs its subtree on purpose, and this issue does not change that. Not affected: a `cd` on the command's own line, the approver of an agent that abcd starts, `facilitator.mode`, secret patterns, the name list. Seen with `abcd guard check` from `evals/testdata/cold-reading/order` in abcd's tree; no test was run.

Added 24 December 2026: the rules loader, the guard, the layered settings and the memory notes each name their own file in their own package. Keep the five names in one exported list that the lookup reads, and add a test that fails when one of these four reads a file that the list lacks.
