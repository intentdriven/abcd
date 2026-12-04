---
id: dcn-2612040531430607
slug: jsonend-1203-reword-s-preflight-starts
date: 2026-12-04
---
2026-12-04 — jsonend-1203-reword's preflight starts now rather than after the v0.18.1 tag, partly reversing dcn-2612032158390910. Grounds: #1982 and #1988 have merged, so the only cut-path run left is the release preflight already running; jsonend's run waits at the whole-run gate behind it, and if the release run fails this session stops jsonend's run (its own process) before re-running, so it never stands ahead of the cut. Reverse: stop the jsonend run and start it after the tag.
