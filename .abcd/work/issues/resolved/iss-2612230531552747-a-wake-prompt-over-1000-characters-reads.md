---
schema_version: 1
id: "iss-2612230531552747"
slug: "a-wake-prompt-over-1000-characters-reads"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "a scheduled wake of the pin-1222 work, away mode on"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "Read the marker on a listed prompt, keep the length and the hash of the part before it, and take a submitted prompt that opens with that part as the wake; test both sides of the cap, a cut inside a character, and prompts the person types that share a shorter opening."
resolution: "A wake whose prompt the host lists cut short at its 1000-character cap is now kept by the length and hash of the listed part, blank ends off, and a prompt that opens with that part is read as the wake firing, so an unattended session no longer reads as attended each time a long wake fires. A listed prompt is read as cut only where at least 500 UTF-16 units come before the marker; one with under 500 left once its blank ends are off has no safe key, so from the stop that lists it no prompt of the session opens a window, until a later stop has listed the wakes without it and a prompt that nothing else accounts for has ended that; that prompt opens none itself. A prompt the person types that shares a listed opening reads as the wake too, which costs them a conversation window and nothing else."
impact: fix
---

While the person is away, a session whose scheduled wake has a prompt over 1000 characters reads that wake as the person typing, each time it fires. The host lists a wake's prompt to the stop hook capped at 1000 characters with a marker saying how many were cut (code.claude.com/docs/en/hooks, Stop input), but submits the whole prompt when the wake fires. abcd keeps a hash of the listed text and compares it with a hash of the submitted text, so the two never match. The session then reads the person as present for 15 minutes, and may put a question to them that nobody answers. Seen on 23 December 2026 with a prompt of 1242 characters firing every 20 minutes: the kept hash equals the hash of its first 1000 characters followed by the marker for 242 more, and a wake of 975 characters in the same session matched.
