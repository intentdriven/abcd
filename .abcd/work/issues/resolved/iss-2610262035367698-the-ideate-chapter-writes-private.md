---
schema_version: 1
id: "iss-2610262035367698"
slug: "the-ideate-chapter-writes-private"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 583 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/18-ideate.md:88"
remedy: "In 03-configuration.md:621 add the ideas store (private idea verdicts, owner-only, keyed on the root commit; internal/core/ideate) and the after-update store (internal/core/afterupdate) to the user-scope inventory, and to the matching tree in 01-ahoy.md, which the chapter says must agree."
finding_ref: cfk-cfff9aff74f1b24a
resolution: "Fixed by f8de4f61c, first released in v0.16.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.1
resolved_by:
  commit: "f8de4f61c5543c1fc33db5a8540bde03eb59cdc0"
---

The ideate chapter writes private verdicts under `~/.abcd.noindex/ideas/<root-sha>/`; the configuration chapter's inventory of the user scope has no ideas store.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/18-ideate.md:88` — "`~/.abcd.noindex/ideas/<root-sha>/` and nothing else: no decision points at it,"
- End B: `.abcd/development/brief/05-internals/03-configuration.md:621` — "**User scope, `~/.abcd.noindex/`** — one per machine, machine-local shared state only: the"

18-ideate says a private verdict is written owner-only under `~/.abcd.noindex/ideas/<root-sha>/`. 03-configuration enumerates what the user scope holds and says that enumeration is the one list. It names no `ideas/` store, so the inventory and the verb disagree about what lives in the user scope.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 583.
