---
id: dcn-2612071609495930
slug: a-drive-that-meets-a-lapsed-login-ends
date: 2026-12-07
on_auto: true
---
2026-12-07 — A drive that meets a lapsed login ends on the existing wall ending (TerminalWall, exit 2, the stop line as its why) rather than a new terminal ending: the login is one of the drive's walls (WallLogin), so the stop, summary and exit paths already fit, and the live check's refusal is marked a wall so a resuming start neither retries it nor goes back to the kept release over it (iss-2612071552382466). Reverse by adding a TerminalLogin ending in internal/core/implement/loop/terminal.go and its exit code in drain_drive.go.
