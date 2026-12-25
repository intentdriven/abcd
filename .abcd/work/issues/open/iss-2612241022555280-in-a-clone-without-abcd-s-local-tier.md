---
schema_version: 1
id: "iss-2612241022555280"
slug: "in-a-clone-without-abcd-s-local-tier"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/status_summary.go"
remedy: "In `statusWarnings`, add `Never fetched` only where the local tier is present, and say so in `commands/status.md`. Test, failing first: with an origin, no age, no fetch error and `LocalTierMissing`, no warning names `abcd status`. With the tier present, `Never fetched` stays."
---

In a clone without abcd's local tier, `abcd status` warns `Never fetched` and names `abcd status` as the step. Running it again prints the same. The fetch did succeed, but without `.abcd/.work.local/` its time is not kept (`stampFetch` in internal/core/claim/remote.go), so `statusWarnings` (internal/surface/cli/status_summary.go, line 85) finds no age. The next warning, `No local tier` with `abcd ahoy install`, is the real cause and names the step that works. A fresh clone of a repository abcd manages shows it too. Since v0.18.2.
