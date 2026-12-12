---
schema_version: 1
id: "iss-2612112016576942"
slug: "abcd-guard-settings-only-advises-nothing"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard_settings.go"
remedy: "Have abcd land (and the merge gate's settings read) judge the branch's .abcd/config.json against its merge-base with the fetched default branch through settingsdir.Compare, refusing exit 3 when the facilitator is not on auto or any change is not stricter."
---

abcd guard settings only advises: nothing at land runs it, so under facilitator.mode auto an agent that skips it and commits a change to .abcd/config.json that loosens something (outbound.forge turned off, say) is not stopped by abcd land or the merge gate. The check reads the staged file against the merge-base with origin's default branch fetched at the time (dcn-2612112016461400), which is the base a land-time check needs.
