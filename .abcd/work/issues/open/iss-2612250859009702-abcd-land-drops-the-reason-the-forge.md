---
schema_version: 1
id: "iss-2612250859009702"
slug: "abcd-land-drops-the-reason-the-forge"
severity: "nitpick"
category: "observation"
source: "impl-review"
found_during: "review of the checks-before-merge branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "Where the arming command failed and the pull request does not show as merged, armed or queued, add the forge reason to the note, and, where it was the read that failed, to the refusal that ends the step."
---

abcd land drops the reason the forge gave for a failed arming command when the next read of the pull request does not show it plainly open and not armed: the pull request closed, a field missing from the answer, or the read itself failing. The step then says neither armed nor merged, or that the merge may be armed or done, with no word of the failed command or of what the forge said about it. In enqueue in internal/core/landing/land.go. The read arrived with the change for iss-2612231314447367.
