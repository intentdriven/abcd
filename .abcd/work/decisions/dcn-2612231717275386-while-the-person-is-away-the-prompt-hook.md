---
id: dcn-2612231717275386
slug: while-the-person-is-away-the-prompt-hook
date: 2026-12-23
door: two-way
risk: low
reverse: "Have the prompt hook put the whole block in every prompt's text again: drop the standing line in internal/surface/cli/cli.go and the away_sent field in internal/core/rules."
files: ["internal/surface/cli/cli.go", "internal/core/rules/inject.go", "internal/core/autonomy/lines.go"]
on_auto: true
---
2026-12-23 — While the person is away, the prompt hook sends a session the whole AWAY block once and then names it in one line (iss-2612230853209315), refining dcn-2610180913406972, whose purpose stays: an instruction must not be lost with the context a compaction summarised. The block goes whole on a session's first prompt, when its words or its window change, after a compaction or a new start, on the dedup ledger's refresh backstop (at least every 15th prompt: the repository's configured interval may bring it back sooner and never thins it out), and on every prompt with no session id or whose session state cannot be kept; it counts as sent only once the hook has written it and its transcript step is over, so a hook the host ends before then sends it whole again; the session-start hook still sends it on every source. Every other prompt gets one line of at most 300 characters: the mode still holds and until when, never ask the person, queue what the block reserves to them and decide and record the rest, the block sent earlier stands, and abcd mode --list shows it again. Repeating the whole block with each prompt cost about 2.8 million tokens in one day of one repository's away sessions, since a host counts each notification, wake and message of another session as a prompt, and it left the matched rules cut to their first rule.
