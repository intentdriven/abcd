---
schema_version: 1
id: "iss-2612111247374964"
slug: "itd-22-s-parity-manifest-classes-only"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "security review of itd-22 lane-1"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2612090343258694-harness-portability.md"
remedy: "Rule, before step 2 reads the classes, whether PermissionRequest, SessionStart and PreCompact are controls; if they are, widen criterion 8 and classOf in internal/core/parity/manifest.go to name them, with a test that each is classed control."
---

itd-22's parity manifest classes only PreToolUse, its matcher tokens, UserPromptSubmit, the shim controls and health:guard as controls (spc-2612090343258694, step 1, criterion 8). Three other wired hook events take part in safety yet class as conveniences, so a later host could drop them as an accepted degradation: PermissionRequest (matcher Bash), which answers a runner's shell permission prompts through the guard, and SessionStart and PreCompact, which reset the rules-injection ledger so the secret and private-name rules come back after a compaction. Found by the security review of lane-1 (8403a9adf); nothing reads the class yet, so nothing is exposed today.
