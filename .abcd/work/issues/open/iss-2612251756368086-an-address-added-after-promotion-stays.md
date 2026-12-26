---
schema_version: 1
id: "iss-2612251756368086"
slug: "an-address-added-after-promotion-stays"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the report-address branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/reported.go"
remedy: "When capture reported adds an address to an issue that was promoted, add it to that intent in the same command, under the same refusals, and name both records written."
---

A report address added to an issue after its promotion never reaches the intent. abcd capture reported writes the issue alone, a second promotion of the issue is refused as already promoted, and a release line that cites only the intent then acknowledges nobody.
