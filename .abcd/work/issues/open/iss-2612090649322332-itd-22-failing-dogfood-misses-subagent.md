---
schema_version: 1
id: "iss-2612090649322332"
slug: "itd-22-failing-dogfood-misses-subagent"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "hooks/subagent-start.sh"
remedy: "run the failing dogfood setup at two statuses (1 and 3) so every shim's fallback is reached, and word the expected answer as the reference shim's own answer on that setup"
---

The itd-22 plan's failing dogfood setup runs the stand-in build at exit 1, but the sub-agent start shim exits 1 on that status before its fallback (hooks/subagent-start.sh:4, pinned by TestSubagentStartTakesTheBuildsOwnFailureAsItsAnswer), so a generated sub-agent start shim that defers to an inherited ABCD_HOST at its fallback passes the hostile runs; the spec's stated expected answer for the pre-tool shim at that setup is also wrong (it re-asks the installed binary but prints no fallback line). Found by the security review of the itd-22 plan at 2e42922 (spec line 58, dcn-2612090619278584).
