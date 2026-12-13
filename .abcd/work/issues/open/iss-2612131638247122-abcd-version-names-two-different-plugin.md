---
schema_version: 1
id: "iss-2612131638247122"
slug: "abcd-version-names-two-different-plugin"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/vintage.go"
remedy: "Have the staleness line and the copies list read the same installed-plugins record, so both name the same plugin root and version."
refines: [iss-2610241228359748]
---

abcd --version names two different plugin versions in one output. Right after the update on 13 Dec 2026, abcd --version said its staleness differs from the plugin manifest (v0.18.2), while its copies list showed the user-scope plugin at v0.18.3. The staleness line takes its reference from the manifest of whichever plugin root it resolves (rootReference in internal/core/ahoy/vintage.go), while the copies list reads the host's installed-plugins record (plugins/installed_plugins.json, internal/core/copies/copies.go), so the two can read different roots. Related, not a duplicate: iss-2610241228359748 (which abcd runs when several copies are installed).
