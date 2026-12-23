---
schema_version: 1
id: "iss-2612231101221062"
slug: "when-a-drive-s-lane-is-handed-back-for-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "security review of the lines that name a handed-back lane's pull request, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_notes.go"
remedy: "Keep the run's id in the note for these kinds too, and have the fold (foldHandBackNote) end the route's wrote with what that run's lane left open, as routeLaneHandBack does, and add it to the handed_back: line but not to the question a decision_needed: marker holds. Check first that the installed release still reads a note that names a run for these kinds. Test both kinds through a drive's note and the drain that takes it in."
refines: [iss-2612100701545475]
---

When a drive's lane is handed back for a decision of the person's while its pull request is still open, the issue the drain later writes does not say that the request is open. It happens where the lane went back through its sync and then handed the issue back as user-visible or as a trust rule: noteHandBack in internal/core/implement/loop/drain_notes.go keeps only the agent's reason or question for those kinds, so neither the handed_back: or decision_needed: line nor the route of the drain that takes the note in names the request, whose commits can still be merged. The drive's own line and the run's record do name it, and a stuck lane's note does too.
