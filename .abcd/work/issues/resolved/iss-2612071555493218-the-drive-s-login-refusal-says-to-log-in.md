---
schema_version: 1
id: "iss-2612071555493218"
slug: "the-drive-s-login-refusal-says-to-log-in"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Make the refusal a short numbered how-to: run CLAUDE_CONFIG_DIR=<profile dir> claude, type /login and choose the subscription account, check the banner names the subscription (not API usage billing), then /exit and rerun the printed --until line; mirror it in commands/drain.md and test the refusal text"
resolution: "The login refusals give the steps in order: run the harness on the profile, type /login and choose the subscription account (a session already showing API Usage Billing is not that login), then /exit"
impact: fix
resolved_by:
  commit: "3b845fcb1"
---

The drive's login refusal says to log in once with the harness's own login step, but on 7 Dec 2026 the person followed it, the harness opened on that profile already showing a model and API usage billing with no login prompt, and the person exited, believing it done; the drive refused again twice. Nothing says the step is the harness's /login command, choosing the subscription account, nor that a session showing API usage billing is not the login the drive runs on.
