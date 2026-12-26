---
schema_version: 1
id: "iss-2612251829092490"
slug: "a-temporary-folder-that-cannot-be-made"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "Give a failed temporary repository its own reason in the merged judgement, and have the refusal name the temporary directory and the error and say to try again once it can be written. Test with a temporary directory that does not exist."
---

A temporary folder that cannot be made for a replay is told to the person as a limit reached or a failed git read. gives in internal/core/ahoy/worktree/patches.go makes a throwaway repository with replayRepo, and where that fails it only marks the judgement partial. A refused delete then says abcd could not finish checking because it reached a limit on its reads or replays or a git read failed, and to leave the target in place. A full disk or a temporary directory that is missing or not writable is what needs fixing, and nothing names it. This holds once the change that replays a landed commit is on main. Found by reading on 25 December 2026; no run has shown it.
