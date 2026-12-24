---
schema_version: 1
id: "iss-2612231758261864"
slug: "in-a-repository-that-abcd-manages-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/banlist_summary.go"
remedy: "Change the words only. `abcd banlist` and `banlist list` say `checked by abcd lint docs`. After `banlist add --public`: `commit the config change; it stops a name only where your CI runs abcd lint docs`. Say the same in the `--public` flag help, the refusal in `chooseLayer`, `privateStubTail`, `publicFamilyPhrase`, both `abcd ahoy` texts (`banlist_scaffold.go`), the generated `docs/reference/cli/commands.md`, `commands/banlist.md` and the brief's `20-banlist.md` (its table, and the sentence that CI reads the config). Test, seen failing first: with one public name and no workflow, neither the summary, the list nor the add says that CI enforces it. Laying the step in a managed repository's CI is a decision of its own."
---

In a repository that abcd manages, `abcd banlist` says that the public banned names are enforced in CI, but abcd lays no CI step, commit hook or release step there that reads them before a merge or a release. So a banned name can be merged and released with every check passing. `banlistSummary` and `banlistRowsSummary` print fixed words. `abcd lint` and `abcd lint docs` read the names when run by hand, and one row of a launch warns and does not refuse. The site workflow from `abcd site setup` reads them only after a release, over the site's pages. The claim dates from 30 July 2026 and is true in abcd's own repository. It breaks `.abcd/development/principles/enforcement-claims-are-facts.md`. Read in the code; no test or command was run.
