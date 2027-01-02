---
schema_version: 1
id: "iss-2701020403361465"
slug: "second-drive-of-another-build-ends-first"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Before the question, read the record of running drives and, where one on the same profile runs another build, say that a yes ends it; the record has to hold the profile the drive resolved, not only a typed one."
---

Starting a second drive from another build on the same profile ends the first one without saying so beforehand. Drive A runs one version in one checkout; abcd is updated and A carries on; the person starts drive B on the same profile in another checkout and says yes. B writes the path of its own private copy into the settings of the profile (internal/core/runner/wall.go), so the comparison A makes before its next stage finds other settings and ends A. The plan B shows speaks of other drives only for a later move to a new release, not for the start itself. Drive A stands still until it is started again; its lane is let go and its work is kept. Two drives of one build write the same settings and are not affected. Read in the code, not run.
