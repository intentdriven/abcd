---
id: dcn-2612161712289726
slug: a-repository-s-own-check-that-is-set-and
date: 2026-12-16
on_auto: true
---
2026-12-16 — A repository's own check that is set and cannot run refuses the bare experiment command with exit 2 under the code experiment/not-started, giving the reason a run would be refused for, and is never read as no check. The lab report's check for a task is empty where its run names no check and holds no result, and the experiment's report prints that as not recorded. Grounds: the person has set a check, so being told to set one misleads; the message already names the fault, so a code of its own would add a name and no help; and an empty field says less than a kind nothing scored by. To undo it: give the refusal its own code in codes_experiment.go and regenerate the ledger, or restore the hidden-tests default in the report's checkUsed.
