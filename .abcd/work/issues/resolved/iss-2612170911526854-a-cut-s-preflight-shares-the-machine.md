---
schema_version: 1
id: "iss-2612170911526854"
slug: "a-cut-s-preflight-shares-the-machine"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "While a release reservation is held, a full run of another branch waits as long as the holder has a run at the gates on this computer and otherwise says that it slows a release, and the holder's own runs are never held"
refines: [iss-2610161639025702, iss-2612021244212147]
resolution: "The load gate reads the release reservations: a full run of an account that holds no release waits while a run of another account marked as a release's is queued or running at the gates on this computer, for two hours at most, and otherwise starts saying none was found, both lines naming the release, holder and end. The holding account's runs are not held; narrow runs and runs under way are untouched; a lapsed, released or tagged reservation changes nothing. The holder is the account, so each of its full runs holds the others, related to the release or not."
impact: additive
---

A cut's preflight shares the machine with every other full preflight and race run: the v0.19.1 cut's final preflight waited 12 minutes at the load gate, and v0.19.0's waited 66 minutes, most of it at the race gate behind other runs.

## v0.19.3, 28 December 2026

Full test runs of other branches ran on the same computer while the release reservation was held, and slowed the cut's own runs (reported). The load gate reads no release reservation, so a full run of another branch is admitted like any other. abcd already reads one elsewhere: the implement loop holds a lane's landing while a release is being cut (claim.MergeHolds, called from internal/core/implement/loop/reservation.go), so the gate has a reader to follow. To be built in the next release.

What to build. While a release reservation is held (claim's rel-vX.Y.Z, read from what origin's refs last said, so the gate needs no network), a full run started through implement load --wait on a branch that is not the release's waits, or says that it slows a release; either way it prints the release, the reservation's holder and when the reservation ends. The holder's own runs are not held, narrow runs are not touched, and a full run already under way is not stopped. A reservation can be held for more than a day, most of it waiting on the forge (this one was), so a plain wait for the whole reservation would stop every other full run that long. Proposed: wait while the holder has a run queued or running at the gates on this computer, and otherwise start and print that a release is being cut and this run slows it.

Done when: a test with a live reservation held by another session and a run of the holder at the gate shows another branch's full run waiting and naming the release; with no run of the holder at the gate it starts and prints the line; the holder's own full run starts as before; a lapsed or released reservation changes nothing.
