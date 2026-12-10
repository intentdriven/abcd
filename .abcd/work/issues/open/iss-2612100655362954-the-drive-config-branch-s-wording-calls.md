---
schema_version: 1
id: "iss-2612100655362954"
slug: "the-drive-config-branch-s-wording-calls"
severity: "minor"
category: "documentation"
source: "review-followup"
found_during: "second review of drivecfg-1209 at 8af7e01, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Restate the bound as it is (the denylist and, where configured, the vendor's provider block) in internal/core/runner/wall.go near takenPerRun, internal/core/implement/loop/reviewset.go near the class-route read and commands/drain.md, in a follow-up to the drive-config branch once it lands."
---

The drive-config branch's wording calls model admission a bound on what the unheld models member can name (only models the walled login admits launch), but for the harness's own vendor admission is granted by the class map naming the route, so on a machine with no provider block for that vendor the real bound is the denylist and the route's shape; the claim is circular in the takenPerRun comment, the reviewer-set comment and the drain page.
