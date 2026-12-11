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
remedy: "Rule, before step 2 reads the classes, whether the SessionStart and PreCompact ledger reset and the PermissionRequest refusal are controls, revisiting the spec's sentence that classes hook:SessionStart a convenience; for each ruled a control, widen criterion 8 and classOf in internal/core/parity/manifest.go to name it, with a test that it is classed control."
---

itd-22's parity manifest classes only PreToolUse, its matcher tokens, UserPromptSubmit, the shim controls and health:guard as controls (spc-2612090343258694, step 1, criterion 8). Three other wired hook events class as conveniences, so a later host could drop them as an accepted degradation, and two of them do part of the safety work:

- SessionStart and PreCompact both run the rules-injection ledger reset, so the secret and private-name rules are injected again after a compaction. Without it those rules stop being restated, while the guard, which enforces, stays in place. The spec already classes hook:SessionStart a convenience on purpose, and the host notice rests on that sentence, so a ruling that it is a control revisits it.
- PermissionRequest (matcher Bash) only ever refuses: while a build or drain runs, or the person is away, it refuses the host's approval prompt with a hint to rewrite the command into steps the guard can judge, never grants, and fails open on any error. Dropping it loses no check; an unattended run would stall on a prompt nobody answers instead.

abcd added this gap (it is abcd's own manifest), so under the principle abcd-fixes-what-it-adds it is abcd's to fix, not to close. Found by the security review of step 1's lane; nothing reads the class yet, so nothing is exposed today.
