---
schema_version: 1
id: "iss-2612090653248021"
slug: "agy-step5-lacks-relative-outcome"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "add the relative-outcome condition to step 5's build text, criterion 141 and the intent's matching criterion, with a step 5 fixture in which a third file tool probed only in absolute form stays denied by the settings"
---

The Antigravity plan's rule that a file tool opens only when its relative-path probe logged one of the three admitted outcomes (relative-as-written, relative-root-joined, relative-refused-by-agy) is stated in the spec's Approach, the ADR and dcn-2612090546498863, but not in step 5's build text, criterion 141 or any step 5 fixture; today criterion 145's step 4 test covers view_file and write_to_file, so it matters only once a later change probes a third file tool in its absolute form alone. Found by the security review of itd-2612081252093459's records at 9ed9b0d.
