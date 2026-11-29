---
id: dcn-2611291107520618
slug: a-waiting-approval-prompt-is-not
date: 2026-11-29
---
2026-11-29 — A waiting approval prompt is not recorded when the same session has a refused prompt recorded in the 10 seconds before it (PromptEchoWindow in internal/core/autonomy/prompts.go, checked under the store's lock in RecordPrompt). Grounds: it is not shown that the host skips its permission_prompt notification for a prompt the PermissionRequest hook already answered, and if it does not, the one prompt would be listed twice, once refused and once waiting; a waiting line for a prompt nobody is waiting on misleads the person into looking for a session that went on long ago. Ten seconds covers the host sending the notice straight after the hook's answer, and a session that truly waits on a later prompt is recorded once that window has passed or when its prompt follows no refusal. The cost is that a real waiting prompt from the same session inside those ten seconds goes unlisted. To reverse: set PromptEchoWindow to zero, or drop the echoesRefusal check in RecordPrompt, once the host's behaviour is shown.

Superseded by dcn-2611291145517049, 29 Nov 2026: every waiting prompt is recorded, the skip and its window are gone, since an unproven duplicate does not justify losing a real prompt.
