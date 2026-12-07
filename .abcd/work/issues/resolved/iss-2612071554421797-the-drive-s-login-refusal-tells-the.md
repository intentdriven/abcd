---
schema_version: 1
id: "iss-2612071554421797"
slug: "the-drive-s-login-refusal-tells-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Name the profile's real directory in the refusal, home shortened to a tilde (CLAUDE_CONFIG_DIR=~/.abcd.noindex/profiles/drive claude), in the wall error and in commands/drain.md's example; test the refusal names the profile in use"
resolution: "The no-login refusal and the lapsed-login line name the profile's own directory, home shortened to a tilde, never a placeholder"
impact: fix
resolved_by:
  commit: "3b845fcb1"
---

The drive's login refusal tells the person to run CLAUDE_CONFIG_DIR=<the directory> claude with a placeholder, though the drive knows the profile it runs on (its plan says login drive): on 7 Dec 2026 the person had to work out the directory themselves after the drive refused with no login in the profile directory.
