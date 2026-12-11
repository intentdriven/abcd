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
resolution: "Under facilitator.mode auto, as origin's default branch holds it, embargo triage takes a verdict recorded as the technical facilitator's (the name refused off auto, a mistake filter since --by is free text), and the away list and drain hand-backs follow the mode. abcd guard settings advises whether a staged .abcd/config.json change is stricter, so an agent may commit it under auto; nothing at land enforces it yet (iss-2612112016576942). abcd implement load limit moves a load limit only the safer way in run state, a value lapsing after a day, and every reader of a limit takes the safer of it and the person's. Rulesets and the spending cap are carried by iss-2612111802085221."
impact: additive
resolved_by:
  commit: "73405836b6ddb8dfb78372842d75ea1397832301"
---

With the technical facilitator on auto, abcd still reserves to the person the embargo triage verdict, the drain's hand-back and in-repo setting and ruleset changes, and gives an agent no way to move a machine limit such as load.race_runs at run time; the person ruled on 11 Dec (dcn-2612111730178396) that auto covers these, within bounds.
