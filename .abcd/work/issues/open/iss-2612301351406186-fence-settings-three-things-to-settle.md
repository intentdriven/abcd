---
schema_version: 1
id: "iss-2612301351406186"
slug: "fence-settings-three-things-to-settle"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "second round of reviews of the fence settings, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "config_sandbox.go line 95 in internal/core/runner, not yet on the default branch"
remedy: "Tell a home that is another one from a home that could not be told, say which in the line, and have step 8 not start where a block is there and was not read; print the diagnostics in a matrix run or narrow the sentence of the brief; and except a key written twice from the sentence on refusals."
---

Three small faults in how the settings of the fence are read and told, to be settled before sandbox step 8 acts on them. They come with the change that reads the block runner.sandbox, which is not on the default branch yet; nothing acts on the keys today.

1. On a Linux account that the passwd file does not list, such as one served by a directory service, the person's own home cannot be told from another. The block reads as unset and the line says HOME is not the home the account database names, with the advice to run under their own home, which the person already does (internal/core/runner/config_sandbox.go line 95).
2. The brief (05-internals/03-configuration.md, near line 625) says one line tells of a block that was not read. A matrix launch and its offers drop the diagnostics of the load, so they pass over the block in silence (internal/core/matrix: launch.go 426 and 445, consent.go 219, offers.go 77, metricoffers.go 78). The build, the drain and the written interview print the line.
3. The same page (near line 628) and the comment in config_sandbox.go say no refusal repeats an unknown key of the block. A key written twice is refused by the duplicate check, which runs before the block is read and names the key.
