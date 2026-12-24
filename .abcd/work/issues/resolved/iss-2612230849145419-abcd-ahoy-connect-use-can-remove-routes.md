---
schema_version: 1
id: "iss-2612230849145419"
slug: "abcd-ahoy-connect-use-can-remove-routes"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "In writeConnectEnd, print one line for each cleared key. Test: set a shadow judgement on a provider, run connect with a use that leaves it out, and check the text output names the removed key."
resolution: "abcd ahoy connect now prints one line for each route a new choice of uses removes, by the key that puts it back. TestConnectUseSaysTheRouteItRemoves holds it."
impact: fix
resolved_by:
  commit: "bd25221dbf"
---

abcd ahoy connect --use can remove routes the person wrote by hand, and the text screen does not say which. A shadow comparison, for example, stops running without a word. SetUses (internal/core/oracle/uses.go) deletes every route of an unchosen use that points at the provider and returns their keys as Cleared. writeConnectEnd (ahoy_connect_flow.go) prints only the chosen uses; only --json shows what was cleared. A whole use that went can be seen by its absence from that list, but a shadow route written by hand, or one reading role set alone, was never shown there. The removal itself is documented in commands/ahoy.md; the silence is the fault. It needs a hand-set route on the provider and a run that leaves that use out. It was read in the code and not run. Related record: dcn-2612120755234699, on undo not restoring an overwritten route.
