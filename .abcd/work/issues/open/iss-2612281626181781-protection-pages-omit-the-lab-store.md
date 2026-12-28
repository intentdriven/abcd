---
schema_version: 1
id: "iss-2612281626181781"
slug: "protection-pages-omit-the-lab-store"
severity: "minor"
category: "documentation"
source: "review-followup"
found_during: "review of the write protection"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/proof.go"
remedy: "Say in both pages that the lab store is named as not tried and does not count against proven, because its folders of records are tried one by one"
---

Two pages say every listed path that is there and is not shown refused makes a protection record partial, and leave out the one exception. The write proof names the lab store as not tried and does not count it against the run (internal/core/writewall/proof.go, the Lab branch, which says so in its comment; each folder of records of an approved run that is there is tried by itself), so a run with a lab store there can be recorded proven. commands/implement.md, in the paragraph on the proof, names the lab store and then says every other path than one that is not there counts; .abcd/development/brief/04-surfaces/27-implement.md says the same of one that is there and is not shown refused.
