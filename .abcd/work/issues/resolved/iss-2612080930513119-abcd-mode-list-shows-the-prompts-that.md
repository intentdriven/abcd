---
schema_version: 1
id: "iss-2612080930513119"
slug: "abcd-mode-list-shows-the-prompts-that"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "away interview, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode"
remedy: "mode --list prints each queued step with its time and text under its own heading, newest last, and --json carries them as a list beside the count; a step settled since it was queued can be marked done with a mode verb so the list stays current"
resolution: "mode --list prints the queued steps with their times under their own heading, and --json carries them as away.steps beside the count; a verb to mark a step done is left for later"
impact: fix
resolved_by:
  commit: "f5ef6fdaa"
---

abcd mode --list shows the prompts that waited but none of the steps queued for the person, and its JSON gives the queue only as a count (away.queued). The only way to read the 21 queued steps on 8 Dec was to open the away store's record file by hand, so a person or agent asked what is waiting for them cannot see it from abcd.
