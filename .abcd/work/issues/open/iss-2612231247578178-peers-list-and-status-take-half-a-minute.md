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

Added 23 December 2026: read in the code, not profiled. `peers.Read` runs `git rev-parse` in every linked worktree and `git config` and `git status` in each merged one, one at a time. Estimated from single git timings with about 380 worktrees, 180 merged: statuses 7 to 42 s, rev-parses 3 to 8 s. Each unmerged branch without a worktree costs one `git ls-tree`, and each title read from it one `git cat-file`; a worktree's title is a file read. `abcd status` skips this scan, so this does not explain its time. Reservation reads: iss-2612230853248952 and iss-2612231432434120. The same scan is in iss-2612230006420867, whose remedy drops the rev-parses; beyond that, ask a few worktrees at a time.

## Note, 24 December 2026, fifteenth round

Two scripts were written to list the live reservations from `abcd peers --list --json`, about 86 KB of it. `abcd status --list` already prints each reservation on one line with its state, holder, end and paths, but among the announcements and with the released ones, and `peers --list` prints them after its list of worktrees. Asked for: the live reservations alone, one line each, in text and `--json`. Test, failing first: with one live and one released reservation that list holds the live one alone.
