---
schema_version: 1
id: "iss-2612230020427727"
slug: "the-guard-spends-about-twice-as-much"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/guard.go"
remedy: "First profile the guard's Check at 9a23e22b4e and at the present head on one long here-document and one long quoted text that are both allowed. Then fold and expand the command once and hand that text to every store rule, in place of three passes each. Do not skip a rule because the command does not spell the store's name: 0d53bb2178 took that shortcut out on purpose. Correct the comment in labmatrixstore.go, and build lineText's replacer once."
---

The guard spends about twice as much processor time on each byte of a shell command as it did on 7 December 2026. A short command costs the same as before, about 50 milliseconds. A quoted text or here-document of 20 to 40 KB costs 15 to 30 milliseconds more. The growth is even, and nobody notices it on one command, but every agent's every command pays it. Which part costs most was not measured. By reading, it is the rules for the spend ledger, the tool list, the settings file and the lab records, which now read every command in full (0d53bb2178, d077167fcf). A comment above the lab rule still says that a line which does not name the store costs nothing.
