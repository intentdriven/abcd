---
schema_version: 1
id: "iss-2612231247578178"
slug: "peers-list-and-status-take-half-a-minute"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/peers.go"
remedy: "Time each part of peers --list and status on a busy computer and cut the largest; when several calls come together, reuse the last fetch of origin for a short, stated time."
---

abcd peers --list and abcd status are slow. Timed once each on a busy computer on 23 December 2026, peers --list took 34 s, with 39 s of system processor time, and status 24 s, so the time is not only the fetch of origin. In another session one implement heartbeat followed by two peers --list took over two minutes together (not timed apart). Both are run many times a day; AGENTS.md asks for peers --list before a record is captured, resolved or picked. Not checked: where the processor time goes. Any project whose sessions share a remote uses the same commands.
