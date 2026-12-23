---
schema_version: 1
id: "iss-2612230123262643"
slug: "abcd-drain-with-full-or-json-shows-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/judgement.go"
remedy: "Take the home folder out where each reason is first stored (implement/loop/judgement.go, and both places in receipt.go), and only then mask control characters. Clean the hand-back's reason and home in state_mask.go in the same way, so a run's state written before the change reads clean too. Give the two lines of surface/cli/drain.go that print a waiting hand-back's reason and a held target's reason the treatment of the lines around them. Test with a reason that holds a path under the home folder."
---

abcd drain with --full or --json shows a judge's reason, and the reason a lane gave when it handed an issue back, with the person's home folder written out. The other texts beside them have it removed. A model writes both reasons, so any path in them is likely to be a full one, and the command page has an agent run the --json form, whose text the agent may then quote elsewhere. The bare command shows no reasons. What leaves the computer is not affected: the issue record, the pull request, the notes and the reservation are all cleaned.
