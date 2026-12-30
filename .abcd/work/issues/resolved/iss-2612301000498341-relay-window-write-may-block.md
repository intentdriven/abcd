---
schema_version: 1
id: "iss-2612301000498341"
slug: "relay-window-write-may-block"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of the session terminal"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hostterm.go"
remedy: "Confirm on a pseudo-terminal left unread; if it blocks, write to the window through a non-blocking handle of abcd's own, leaving the shell's descriptor as it is."
resolution: "The relay writes to the window through a handle of its own that never waits, and leaves the descriptor shared with the shell as it was. Where the window cannot be opened a second time, it writes pieces small enough for a terminal that reports itself writable. Both are tested on private pseudo-terminals."
impact: internal
---

The fenced session's relay may block on a write to the person's window, and with it stop acting on signals and on the end of the grace: the window's descriptor is in blocking mode and a terminal can report itself writable with room for less than the piece written. Read in a review and not confirmed on a machine; no command calls the relay yet.
