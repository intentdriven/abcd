---
schema_version: 1
id: "iss-2612251722102963"
slug: "spend-cap-has-no-run-time-value"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "preparing the release, 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix"
remedy: "Add matrix.spend_cap to the run limits as a ceiling the matrix cap resolver reads, taking the lower of it and the configured value."
---

The key matrix.spend_cap has no value a run can lower. abcd implement load limit moves the other load limits only the safer way for one run, and refuses matrix.spend_cap as not movable yet, so a session on auto has no way to set a tighter spending ceiling for the matrix runs it starts.
