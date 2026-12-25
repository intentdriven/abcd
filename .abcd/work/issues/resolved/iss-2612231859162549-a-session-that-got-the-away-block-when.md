---
schema_version: 1
id: "iss-2612231859162549"
slug: "a-session-that-got-the-away-block-when"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "the last reading of the joined release bundle"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_away.go"
remedy: "In the session-start hook, once it has written the away block, leave the mark that signs no block (awayUnread) in the session's state, so that the first prompt sends the block whole while the mode holds and the line that it has ended once it does not. The reset runs after that hook at a start, so it has to keep this mark, and a reset after the end loses a prompt's mark the same way; rules.MarkAwaySent leaves a state with Count 0 alone, so the mark needs a form that writes one. Test: the start hook under a holding record, the person's back, then the first prompt, which carries the ended line, and the second, which does not; the same after a compaction. Then take the words 'whose prompt' out of the sentence in commands/mode.md, 26-mode.md and the prompt hook's help."
resolution: "A session that got the away block when it started is told once, at its next prompt, that the mode has ended. The session-start hook leaves a mark that signs no block once its output is written, and every reset keeps that a mark was there, so a session resumed or compacted after the end is told too. A prompt whose block could not be written leaves the same mark where an earlier block had reached the session."
impact: fix
---

A session that got the away block when it started is not told when the person ends the mode before its first prompt. The session-start hook gives the block on every source, a compaction included, and leaves no mark in the session's state; the prompt hook says once that the mode has ended only where its own mark stands. So a person who comes back, opens a session, runs abcd mode back in a terminal and then types has a session that still reads the block with its rule never to ask them, and hears nothing of the end. The block is a text the agent keeps to: the checks at a question and at a turn's end read the record itself and stop on their own. Read in the code, not run.
