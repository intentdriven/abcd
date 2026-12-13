---
schema_version: 1
id: "iss-2612130556529652"
slug: "the-lab-store-rule-s-reading-of-editors"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Read the script and output options of the editors and decoders the routeflag-1210 security reviews name as writes of their operands, with a refusal row for each in the lab store rule's tests; judge an xargs- or -exec-fed writer by the producer's named roots against the working directory, refusing only where a root reaches the records; and list every writer the rule reads on commands/guard.md in the first follow-up after this release."
---

The lab store rule's reading of editors and other writers is uneven. Several editors and decoders that write their operand can write a run record under a lab's state/matrix/ and are allowed, while sed -i on the same file is refused; and in a lab's own state/src, sed -i or perl -pi fed by xargs or find -exec is refused though nothing walked from there reaches the records, while xargs rm, touch and gofmt -w are allowed. commands/guard.md states the general limit for a writer the guard does not read, but not which writers it reads. Filed as minor against the test iss-2612130556582501 applies, though the lines here are plain and need no evasion: the rule is a mistake filter (adr-42), these are uncommon tools for an agent to aim at a lab's matrix records, and the in-place edit an agent does reach for there, sed -i, is refused. Found by the routeflag-1210 security reviews of 3093e85, 03f413a and 99c5456.
