---
id: dcn-2611291028274205
slug: the-host-s-approval-prompts-that-met
date: 2026-11-29
---
2026-11-29 — The host's approval prompts that met nobody at the terminal (iss-2611290852012305) are kept in prompts.json beside the away record, in the away store's folder for the repository (keyed on the root commit, under abcd's home), under that store's lock and file checks and replaced whole through its atomic writer, owner-only. The newest 50 within seven days (the away mode's longest window) are kept. Grounds: the record belongs to the account, not the checkout, every working copy of the repository must read one list, and the away store already gives the keying, the lock, the ownership checks and the 64 KiB bound, so no second store or lock is made; the cap keeps a night of refusals well inside that bound. The away record itself is not used, because a refusal during a build happens with no away record holding and the record closes on abcd mode back. To reverse: change PromptsFile, MaxPrompts or PromptKeep in internal/core/autonomy/prompts.go, or delete the file; nothing else reads it yet.
