---
id: dcn-2612050456269242
slug: the-drive-s-answers-reader-the-terminal
date: 2026-12-05
---
2026-12-05 — The drive's answers reader (the terminal reader that takes a person's keys during a drive) can outlive Restore at the drive's end; the finding from the full review of drivetui-ma is deferred to Milestone B. Grounds: it is the residual already recorded as F6 in the drive's terminal header (drain_drive_term.go), and Milestone B takes the terminal reader over, so a change here would be rewritten there. Reversed when Milestone B lands its reader, or by a reproduction in which a byte the person types is lost to the shell after the drive ends: then stop the reader before Restore returns.
