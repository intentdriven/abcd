---
schema_version: 1
id: "iss-2612250401192408"
slug: "the-drain-page-does-not-say-that-a"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Add both sentences to commands/drain.md, the second saying to look at the saved copies and bundles before anybody deletes a run's folder. Test: a page test reads the two sentences. Leave out the first sentence if the disk look before a take-over (iss-2612231936324686) is already built; whoever builds that look takes the sentence and its test out again."
---

The drain page does not say that a take-over on a completely full disk ends the drive instead of waiting, nor that saved copies and bundles may be the only copy of a lane's work. A person who reads that the drive waits for disk space, or who clears space by deleting a run's folder, can be wrong on both.
