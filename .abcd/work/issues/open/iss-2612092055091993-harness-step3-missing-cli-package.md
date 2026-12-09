---
schema_version: 1
id: "iss-2612092055091993"
slug: "harness-step3-missing-cli-package"
severity: "nitpick"
category: "inconsistency"
source: "plan-review"
found_during: "ruthless review of the harness-age plan at 1ac84a7"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610031342374947-when-a-person-runs-abcd-s-check-on.md"
remedy: "Add internal/surface/cli to step 3's packages and the Footprint, or move the test to the step that lists that package."
---

Step 3 of spc-2610031342374947 lists TestUpdateCheckDocsAddNoAllowEscape among its tests, a test in internal/surface/cli, while the step's packages omit that package; the gap is already on main and carried unchanged by the harness-age plan.
