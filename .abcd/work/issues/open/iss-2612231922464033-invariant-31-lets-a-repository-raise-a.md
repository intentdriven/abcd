---
schema_version: 1
id: "iss-2612231922464033"
slug: "invariant-31-lets-a-repository-raise-a"
severity: "minor"
category: "inconsistency"
source: "review-followup"
found_during: "review of the ADR acceptance, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "In 03-invariants.md, bring invariant 31 into line with invariant 33: where it calls review.reviewers an ordinary preference, and where it says a repository may already name the dearest class, limit both to a route that spends no money, and add that on a route that spends money a repository's review.reviewers or review.judge must only lower the class the person's layer resolves, never raise it, linking adr-2612100728170293 and saying nothing in the binary enforces that until step 2 of itd-2612100728152309 ships; re-check the oracle.denylist sentence, which rests on the same claim, since a denylist may leave a dearer class. Change no code here: that step carries the code and its tests."
---

Brief invariant 31 calls review.reviewers an ordinary preference and says twice that a repository may choose among the machine's classes with it, up to naming the dearest. adr-2612100728170293 point 3, accepted on 23 December 2026, and invariant 33 say otherwise for a route that spends money: there a repository's review.reviewers or review.judge may lower the class the person's layer resolves and never raise it. So the two invariants give opposite answers for a reviewer on a paid route. On a route that bills nothing per use, the host session or a subscription sign-in, invariant 31 stands as written. The code follows invariant 31 today: reviewersFor in internal/core/implement/loop/reviewset.go takes the highest layer that sets the list, whatever the route, and step 2 of itd-2612100728152309's build path already owns reading both keys under the lower-only rule. The mismatch is older than the acceptance, which makes the ADR's side the binding one.
