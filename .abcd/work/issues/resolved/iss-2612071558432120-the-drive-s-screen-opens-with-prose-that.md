---
schema_version: 1
id: "iss-2612071558432120"
slug: "the-drive-s-screen-opens-with-prose-that"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_permission_request.go"
remedy: "Shorten the approval notice to one grey line under the header (approval prompts refused while the drive runs) with the full text in the log and the plan's ? view, and render the drain line as short facts with times in local hour and minute (drain since 7 Nov, 189 lanes); test both at 52 columns"
resolution: "After the yes the drive says the drain in short facts with local day and clock, and the approval prompts' notice in one short line, whole in the log"
impact: fix
resolved_by:
  commit: "bfe56c57d"
---

The drive's screen opens with prose that runs past the window: on 7 Dec 2026, after the header, it printed a two-line paragraph saying that while the drive runs the host's approval prompts for shell commands in this checkout and its lanes are refused and the agent is told to rewrite the command, and before it the drain line with two raw RFC 3339 instants, pace and cap in one line of about 200 columns; neither follows the approved CLI style.
