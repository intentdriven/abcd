---
schema_version: 1
id: "iss-2612132139425479"
slug: "two-gaps-in-the-gated-precheck-s"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "Cancel precheck-audits' runs by signalling the child's process group (start each go run in its own group, kill the group on cancel) with a test that signals precheck-audits alone and finds no waiter or test left; and bind a sequence's waiver to one waiter at a time (the hold records the holder's pid and a second live holder of the same token waits out the settle) with a stand-aside spend that lapses after a bound such as an hour, each with a test."
---

Two gaps in the gated precheck's sequence handling (branch precheckgate-1213, iss-2612131723222298) left after its review: a signal sent to cmd/precheck-audits alone (not to its process group) cancels with a SIGINT to go run, which ignores it, so the gate waiter and its go test child keep running after precheck has gone; and the narrow gate trusts any same-account caller carrying a sequence token (the token is checked only against the caller's own hold file, so it crosses no account boundary), so callers sharing one token at once (a constant token, an inherited ABCD_PRECHECK_SEQUENCE, make -j precheck) pass each other's settle, and a long-lived token whose five-minute stand-aside is spent never stands aside for an overdue whole run again while it stays in use (internal/core/implement/load_wait.go).
