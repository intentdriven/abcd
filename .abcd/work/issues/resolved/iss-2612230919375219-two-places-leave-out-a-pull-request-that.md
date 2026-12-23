---
schema_version: 1
id: "iss-2612230919375219"
slug: "two-places-leave-out-a-pull-request-that"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code and security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain.go"
remedy: "Carry the lane's open pull request into the drain's route and name it in the line, as leftOpenNote does. Where the lane's branch was pushed and no number is stored, say that the branch is on origin and may have a pull request. Test both."
resolution: "The drain's summary line, the line of a failed bundle's split, and a drive's own line and note on a stuck lane now name the pull request the lane left open. Where the lane pushed its branch and its run stored no number, those lines, the run's record, its next line and a later step's refusal say that the branch may have a pull request and give the command to look for it."
impact: fix
---

Two places leave out a pull request that a handed-back lane has open on the forge. The drain's summary line does not name it: routeHandBack in internal/core/implement/loop/drain.go carries only the kind, the reason and the home, though the build loop's record, its next line and a later step's refusal do name it. And where a lane opened its request but the check of the request's text then failed, the run's state never stored the number, so a lane handed back as stuck after that names no request anywhere, though that check's own refusal usually does.
