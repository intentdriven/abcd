---
id: dcn-2611300309459496
slug: the-status-line-reads-the-prompt-record
date: 2026-11-30
---
2026-11-30 — The status line reads the prompt record through the away store's own guarded reader, bounded by the row's git share for the root commit that keys it, and never blocks or fails on it: a missing record, a repository with no root commit or a git that did not answer shows nothing silently, and a record the store refuses (unsafe, oversize, unparsable) shows nothing with one masked note on stderr. Grounds: the harness waits on the row every refresh, so the read sits inside the existing 500ms budget, and the store's reader already holds the ownership, mode and 64 KiB checks bare abcd mode relies on. Reverse: drop the note, or cache the root commit to skip the git question.
