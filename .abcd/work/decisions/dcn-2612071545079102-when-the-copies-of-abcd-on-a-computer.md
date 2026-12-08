---
id: dcn-2612071545079102
slug: when-the-copies-of-abcd-on-a-computer
date: 2026-12-07
door: two-way
risk: low
reverse: "restore the bare Plugin copies differ warning in board_inuse.go and board_summary.go, the per-copy host commands in copies_render.go, and the old StartLine"
files: ["internal/core/copies/notice.go", "internal/core/board/board_inuse.go", "internal/surface/cli/copies_render.go"]
on_auto: true
---
2026-12-07 — When the copies of abcd on a computer differ, the board, the ahoy copies list and the session-start line say it once, from one notice core builds (internal/core/copies Notice): which copy is behind in plain words with its version (one copy by name, several by count with their names on a grey line), abcd update as the one step when it levels a copy behind (a host-recorded plugin copy or the binary on the command path), a grey line that abcd update levels every copy while the host's /plugin updates one scope when plugin copies sit at more than one scope, and start a new session when the copy answering is a plugin the host loaded and it is behind. A session whose loaded plugin is behind copies that already agree is told only to start a new session, never abcd update, which would have nothing to level. The ahoy list stops printing a host command under each copy; --json keeps each copy's step. Grounds: on 7 Dec 2026 the host's /plugin update reached the project scope only, the session kept the older user-scope copy, and the board said only that plugin copies differ, so the person took a shipped fix for a missing one. Reverse by a new decision that puts the per-copy steps back in renderCopies and the bare warning in board.InUse.
