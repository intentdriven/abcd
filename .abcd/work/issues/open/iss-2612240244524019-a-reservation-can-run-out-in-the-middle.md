---
schema_version: 1
id: "iss-2612240244524019"
slug: "a-reservation-can-run-out-in-the-middle"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Say a failed renewal again at the end of the run, list in `abcd status` every reservation of one's own that runs out within the hour, and tell the session that owns the branch at its next prompt which reservation it is, when it runs out and the command; the next round already tries again. A test makes one renewal fail and sees it in the run's last lines."
---

A reservation can run out in the middle of a full run, and a line near the top of a long log is the only sign. While a run waits or its command runs, the load gate renews the caller's reservations every five minutes. A renewal that fails is said once on standard error and tried again on the next round, and a reservation that has lapsed is neither revived nor mentioned again (`startHoldRenewal` in `internal/surface/cli/implement_load.go`, `RenewDue` in `internal/core/claim/renewdue.go`). On the night of 23 December 2026 git had no login: the renewals of two reservations failed, said in lines 4 and 5 of a log that grew to 1,840 lines, the two ran out at 02:15 and 02:16 UTC on 24 December during the full run, and this was seen by chance one to two minutes later (measured). Another session could then have taken the same files. The listing of reservations says until when each holds, and nothing marks those about to run out. Any project with more than one session or person has the same.
