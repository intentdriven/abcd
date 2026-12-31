---
id: dcn-2612292333069931
slug: a-waiter-inside-a-fence-is-served-from
date: 2026-12-29
door: two-way
risk: low
reverse: "Have the outer waiter judge as the asking waiter again: put the asker's process id in the order, hold in its name, and drop the asking spelling."
files: ["internal/core/implement/load_ask.go", "internal/core/runner/gatedir.go", "internal/core/machineload/asking.go"]
rule_texts: none
on_auto: true
---
2026-12-29 — A waiter inside a fence is served from outside by a waiter that stands in the queue as itself (spc-2610161751056096 step 16, ruled on auto by the session that coordinates the build). The outer waiter is abcd's own process, with its own start, and holds in its own name. From its view of the machine it leaves out only the processes of the launch it serves, known from what abcd itself started (the launch's process, its descendants and its group, checked by start time) and never from a name, an argument, a file or a parent the inside can shape; a process that left that tree counts like any other, which can only slow the launch it came from. The asking waiter's earlier start is given up. A hold the outer waiter takes is its own. It gives it up where it is released before it answered, and where it gated a command, however it ends. The settle hold of a wait that gated no command, a race gate's among them, lasts its settle after the waiter has gone, as one taken outside a fence does: what it admitted has not yet shown in the load or in the process table.

The asking waiter takes --wait or --race-gate off its own arguments before it asks. Two served launches would otherwise each count the other's asker as an older queued waiter and never open. The inside may take itself out of a queue, never put itself forward. That it does so stays an honest asker's courtesy, and nothing outside relies on it: the launch's own outer waiter leaves the whole launch out either way, abcd finds an asker spelt either way, and the launch's clock is stopped by what abcd knows of its own outer waiter.

A request is tied to the waiter that wrote it by its id, which that waiter's own arguments carry and abcd reads from its own process table. The request names no process, since the number a process has inside a fence need not be the one it has outside. So one waiter's end ends neither another's request nor the place it was given, and a request that ends before it was answered is answered as shut.

The outer waiter's arguments name the asking waiter it stands in for, and every waiter, the live-work count among them, reads it where that one stands: under its parent, with its children. So a preflight that asked is queued at its gate by the outer waiter's start, and once the gate is open its command runs beneath the waiter that holds. An outer waiter is read so only for a process in its own parent abcd's tree. Its arguments also say when the command it stands for is a race run, from abcd's own reading of the asking waiter's command and passing none of its words on, so every waiter counts that run from the moment its gate opens. A nested one is the exception: its outer waiter is spelt as no waiter, so its run is seen once its go test shows. Once the asking waiter runs its command the outer waiter's own mark is read as no one's, so a records-only preflight holds no place, as outside a fence. An abcd released before this reads the two apart, which is accepted: it counts a served preflight as running its stages, so it waits longer, and where it started before the outer waiter while that preflight is queued, each waits on the other until one reaches its timeout. The outer waiter does not pass the older one, since that would move its launch's place forward. This lasts only while an installed abcd lacks the reading.

A request from beneath an asker whose gate is open, at a gate that hold covers, runs under the place the launch already holds through its own outer waiter. It takes no further place: its outer waiter is in no queue and takes no hold, and it is over when the hold ends or the launch does. It changes no other launch's or person's place, order or count, whatever parent relation the inside shows. Without this the nested request waits on its own launch's hold until it times out.

The outer waiter reads the releases being cut in the checkout abcd itself runs in, and marks itself for one there, as a waiter outside a fence does in its own. The launch's checkout is the launch's to write, so it is not read; where abcd runs in it, or in no checkout, a served run is not held for a release and carries no mark.

Grounds: the outer waiter's place in the queue then rests on nothing the inside chooses. Reverse by having the outer waiter judge as the asker again, with the asker's process id in the order and the hold in its name.
