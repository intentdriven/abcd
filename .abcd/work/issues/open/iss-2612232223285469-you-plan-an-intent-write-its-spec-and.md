---
schema_version: 1
id: "iss-2612232223285469"
slug: "you-plan-an-intent-write-its-spec-and"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/record/record.go"
remedy: "Where a ready intent's spec lists no steps, give `abcd build <itd-N>` as the next command on both pages, and show the close beside it as the step for when the work is built. Keep today's close for a spec whose steps have all landed. Change the test that pins the close for a spec with no steps, and watch it fail first."
---

You plan an intent, write its spec and look at it with `abcd <itd-N>`. Nothing is built yet, but the page ends with `Run abcd spec close <spc-N>`, and so does the spec's own page. That command asks for a dry run of itself first and then moves the intent to shipped, with no code behind it. At the same moment `abcd` counts it as ready to build, and `abcd intent` says `Run abcd build <itd-N>`. It happens when the spec lists no steps, which is how `abcd intent plan` writes it (`internal/core/record/record.go:190`). The `--json` form still says `when done`; the text form leaves that out. A review stays owed afterwards. The advice is in releases since v0.6.0, the bare command since v0.18.2. The choice for a spec with no steps came with iss-2612071605438809. Seen in two small repositories.
