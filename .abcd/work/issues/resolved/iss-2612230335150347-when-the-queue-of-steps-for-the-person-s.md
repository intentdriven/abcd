---
schema_version: 1
id: "iss-2612230335150347"
slug: "when-the-queue-of-steps-for-the-person-s"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/settle.go"
remedy: "Stop deleting. Under the store's lock, move a settled step whole (words, time, copy, class and settling) to a second file of the same store and take it out of the queue in record.json. Let abcd mode back, bare abcd mode and mode queue --settled print from that file. When the second file is full, refuse the settling and leave the step open: nothing is lost, and mode back clears it. Correct commands/mode.md. Test: fill the queue, settle and queue past its limit, and find every settled step's words in what mode back prints. Build it together with iss-2612230335178826, which needs the same second file."
resolution: "Settling a step now moves it whole into settled.json beside the away record, under the store's lock, so no settled step is let go and every listing and mode back prints each one; a settle settled.json has no room for is refused and the step stays open."
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

When the queue of steps for the person's return is full, abcd deletes steps from it that were settled but that the person has not seen, and keeps only a count. The queue holds 24 KB. A new step or a settling that passes that limit removes the oldest settled step with no act class, with its words, what settled it and who did, and the command says nothing about it (Settle in settle.go, AddStepAct in record.go). Any agent may settle a step with no class, so three ordinary commands can take an act of the person's out of everything they are shown: the step is queued with no class, which is accepted while facilitator.mode is human and was the only way up to v0.19.1; an agent settles it; and a later write deletes it. dcn-2612201925414700 says that every settled step stays listed so that nothing settled is hidden from the person, while commands/mode.md says that one with no class may be let go. In this repository 13 steps went this way within half an hour on 22 December 2026. All of them had been settled for good reasons, and their words were found again in an earlier audit. No release has this code yet.

## Grounds

- pursued: every settled step's words stay in what mode back prints after the queue passes its budget; a settled step missing from mode back, bare mode --json, --list or --settled after a full queue would show it wrong
