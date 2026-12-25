---
schema_version: 1
id: "iss-2612232322406605"
slug: "two-people-plan-the-same-intent-before"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Where more than one open spec names the intent, let `abcd intent ready` add a row with their ids, as a note and not a failure, since several specs are allowed. Let `abcd build` say at its start that this run will not ship the intent, and which spec keeps it open. Test: an intent with two open specs shows both ids; one with a single spec reads as before. Whether `intent plan` should look at origin first stays with itd-2609091416304128."
---

Two people plan the same intent before either has pulled the other's change. Each gets a spec. Git reports a conflict in the intent alone, and one person settles it; both specs stay open. `abcd intent ready` then says READY and does not mention the second spec. `abcd build` runs an implementer and two reviewers, but asks for no audit, closes no spec and leaves the intent planned. That is the rule: an intent ships when its last spec closes (`auditsHere`, `internal/core/implement/loop/validate.go:368`). Nobody is told, though. Only the run's record says that the lane closes no spec. The finished work is then missing from the changelog until somebody closes both specs. This is rare, and no work is lost. Seen with two people; with a single spec the same build asks for the audit.
