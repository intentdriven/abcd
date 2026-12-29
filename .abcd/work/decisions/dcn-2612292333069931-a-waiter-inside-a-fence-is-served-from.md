---
id: dcn-2612292333069931
slug: a-waiter-inside-a-fence-is-served-from
date: 2026-12-29
door: two-way
risk: low
reverse: "Make the outer waiter a waiter of its own and teach internal/core/machineload to leave out, for that waiter alone, the asker in the tree abcd started."
files: ["internal/core/implement/load_ask.go", "internal/core/runner/gatedir.go"]
rule_texts: none
on_auto: true
---
2026-12-29 — A waiter inside a fence is served from outside by a waiter that judges the gate in its place (spc-2610161751056096 step 16, ruled on auto by the session that built it). abcd finds the asking waiter in the process tree of the command it started; the outer waiter judges the machine as that process, writes the hold in its name, and is itself no waiter in the process table. The asking waiter is the one entry in the queue, seen by every account's waiters as any waiter is. Grounds: on macOS the outer side sees the fenced asker in the process table, so an outer waiter queued under its own name would see its own asker ahead of it and never open, and two launches could each hold the other shut; leaving the asker out by a word, a marker or a file the fenced side writes would let a fenced process be left out of the queue or counted as smaller; and standing in the asker's place needs no change to how any waiter is counted. This replaces the step text's outer waiter that is itself the one other accounts see. Reverse by making the outer waiter a waiter of its own and teaching internal/core/machineload to leave out, for that waiter alone, the asker in the tree abcd started.
