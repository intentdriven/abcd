---
schema_version: 1
id: "iss-2612232007285612"
slug: "a-person-packing-a-very-long-history"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/probe.go"
remedy: "Have `SourceContext.Git` keep whether any output was cut, and say once, in the graveyard and in the coverage report, that the history was read back to a certain date only. The notice needs a field of its own: the present one hangs on a last finding, so with no findings it says nothing. It must stay a notice, never a refusal, so a very large project still packs. Test, failing first: with the limit made small, packing a history over it names the cut in both."
---

A person packing a very long history with `abcd disembark` can get a lifeboat that leaves out abandoned files without saying so. `SourceContext.Git` (`lifeboat/probe.go`) reads git through `RunLimited`, which cuts at 16 MiB and reports success. `gvPathTouchCounts` counts one newest-first `git log --name-only` over the whole history, so a deleted path whose touches lie past the cut falls below the threshold of ten and vanishes, and one straddling it is undercounted. Reverts, rewrites and the deleted-path list use the same reader. It takes tens of thousands of commits: this repository gives 4.4 MB for about 19,000. Read in the code; no lifeboat was packed. In v0.2.0 and later.
