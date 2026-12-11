---
schema_version: 1
id: "iss-2612111730242945"
slug: "with-the-technical-facilitator-on-auto"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/embargo.md"
remedy: "Implement dcn-2612111730178396: under facilitator auto, let embargo triage and the drain hand-back take an agent verdict recorded as the technical facilitator's; let remote apply and in-repo config edits pass only when every change is stricter (a change of unknown direction refused); add a run-time effective value for machine limits (load.*, spend caps, the memory floor) that an agent may move only in the safer direction and back to the person's value, stored in run state, never in ~/.abcd.noindex/config.json; keep choices, GitHub settings and the person's own machine file theirs. Update the away block's person-only list and the command pages to match."
refines: [iss-2610161639025702]
---

With the technical facilitator on auto, abcd still reserves to the person the embargo triage verdict, the drain's hand-back and in-repo setting and ruleset changes, and gives an agent no way to move a machine limit such as load.race_runs at run time; the person ruled on 11 Dec (dcn-2612111730178396) that auto covers these, within bounds.
