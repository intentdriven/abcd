---
schema_version: 1
id: "iss-2612112240390193"
slug: "abcd-guard-settings-asks-git-for-one"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "autoscope-1211 security review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard_settings.go"
remedy: "Ask git merge-base --all, require each answer to be a full object name, and judge every pending side against every base, keeping the least strict, as the merge gate already does for the mode line in internal/core/landing/facilitator.go."
---

abcd guard settings asks git for one merge-base where a criss-cross history has several, so in such a history it can judge a change against one base only and report a different answer from the one the merge gate would reach. Advisory verb; found by the autoscope-1211 security review at 171cf3a.
