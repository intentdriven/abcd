---
schema_version: 1
id: "iss-2612232322350923"
slug: "you-keep-a-note-deploying-the-site-that"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/fill.go"
remedy: "Count a session as fresh when its transcript is missing, or was read whole and holds no answer and no compaction mark. For a Claude model the table lacks, divide by the table's smallest window: if 70 percent is free even so, it is fresh, otherwise unknown as today, so rules never shrink by a guess. End a block of titles with a line naming `abcd memory list`. Record both cases in spc-2610111627213138. Test a first prompt, an invented newer model and a compacted session."
---

You keep a note `Deploying the site` that says never to run a certain command. In the next session you ask for a deployment, and the agent is sent the note's id and title only. abcd sends the text when it knows how full the session is, and before the first answer it never knows, with or without its status line. It then counts the note as sent, so the text comes only at the periodic refresh, by default the fifteenth prompt. Without the status line, which `abcd ahoy install --yes` does not set up, the whole session stays like this with newer Claude models: the window table in `internal/core/rules/fill.go:620` ends at Opus 4.5 and Haiku 5.5. Only stderr says so. `docs/explanation/memory.md` promises the full text while most of the window is free. `abcd memory list` shows it. Since v0.16.1. Seen with nine newer model names.
