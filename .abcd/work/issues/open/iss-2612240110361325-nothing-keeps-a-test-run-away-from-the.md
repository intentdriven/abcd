---
schema_version: 1
id: "iss-2612240110361325"
slug: "nothing-keeps-a-test-run-away-from-the"
severity: "minor"
category: "future-work-seed"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Have the load gate put the command it starts, and nothing of its own, under write protection for the person's home folder, with the protected places listed in its settings, and say in one line when a write was refused; a test starts through the gate a command that writes below a stand-in home and finds the write refused."
---

Nothing keeps a test run away from the person's own settings files. After a test overwrote a person's git configuration on 23 December 2026 (iss-2612232316506102), write protection for test runs was made by hand, and its first form would have stopped every test that starts `ps` (reported). It cost 10 to 15 minutes in each of three sessions (estimate). iss-2612170710530084 asks for a run of that kind for shell probes; this is about test runs, and the load gate already sees every one of them. Any project whose tests write settings files has the same.

## Note, 24 December 2026

Added 24 December 2026: Protect only the listed settings files and folders, not the whole home: Go's caches, abcd's own folder and a test's temporary folder can lie there. Keep `/bin/ps` startable: a protected full run waits at the gate again inside, and the gate reads with it. Also test an ordinary `go test` run and a protected command that waits at the gate.

## Note, 25 December 2026

Built on macOS, and left open: the gate puts its command under a write refusal where the repository asks, with a test that writes below a stand-in home through the gate and is refused. Two parts of the remedy are not met. The protected places are a fixed list in the code, not listed in settings. The gate cannot see a refused write, so it says one line when a protected command fails, not when a write is refused. Linux has no protection yet.
