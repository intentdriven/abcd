---
schema_version: 1
id: "iss-2612230851352765"
slug: "during-abcd-ahoy-connect-a-weekly"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_limit.go"
remedy: "Where ESC takes the block back (internal/surface/cli/ahoy_connect_flow.go) and --weekly-limit was not given, clear limitAsked, limit and req.WeeklyLimitUSD, so the question is put again after the next verification. Test: answer a limit, go back, set up another provider, and assert the question is put and the old figure is not written; a Vertex account left with no limit set, then changed, is asked too."
resolution: "Going back and giving the provider another name or kind drops the weekly limit answered before, and the question is put again, so no figure passes from one provider to another. A figure given with the flag stays. TestAWeekAnsweredForOneNameIsAskedAgainForAnother and TestAWeekAnsweredForOneKindIsAskedAgainForAnother hold it."
impact: fix
resolved_by:
  intent: "itd-2612232132490271"
  spec: "spc-2612232334382302"
  commit: "260167389a18442cfabe11a384d62cb185782914"
---

During abcd ahoy connect, a weekly spending limit answered for one provider can be written into the block of a different provider without being asked again. The person first sees the figure on the end screen, after the write. settleLimit in internal/surface/cli/ahoy_connect_limit.go keeps the answer for the whole run, and nothing clears it when the person goes back to change the provider. The route is long: answer the limit, press ESC at the uses step, keep pressing ESC back to the provider kind, then set up another provider. The same leftover means that a Vertex account left with no limit set, and then changed to another provider is never asked either, so the new account ends with no limit although the page says it is asked. No route enforces the limit yet, so no money moves today. Found by reading the code. Related: dcn-2612181503259527, iss-2612181504252516.
