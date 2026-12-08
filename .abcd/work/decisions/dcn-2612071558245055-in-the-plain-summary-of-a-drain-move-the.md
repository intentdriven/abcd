---
id: dcn-2612071558245055
slug: in-the-plain-summary-of-a-drain-move-the
date: 2026-12-07
on_auto: true
---
2026-12-07 — In the plain summary of a drain move, the off-profile warning is one line, '! Session off a profile', with abcd start beneath it as the command that clears it; with --full or --json the whole WARNING line still goes to stderr, unchanged. abcd start is named rather than abcd drain --drive because the warning is about the session, and abcd start is what puts a session on a profile; the drive stays named in the whole line and in the help. Grounds: a safety notice may be shortened but never dropped, and the long paragraph buried the summary. Reverse by a decision that names the drive instead or restores the paragraph.
