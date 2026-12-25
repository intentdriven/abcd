---
schema_version: 1
id: "iss-2610262032308835"
slug: "docs-and-launch-each-own-a"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 278 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/10-docs.md:140"
remedy: "Have `make docs-lint` judge the pages the launch gate reads (Markdown under docs/ and at the root, the release records excepted) with the launch gate's own narration rule, so that a sentence the gate would refuse fails the quick check, and say in 10-docs.md and 04-launch.md that the gate's rule is the authority. A test, failing first, gives the docs check a page holding one sentence that the launch gate refuses and docs lint only warns about, and sees it refused."
finding_ref: cfk-8dbe1c46c7bdf182
---

docs and launch each own a change-narration check over the same doc bodies and give opposite verdicts on an ambiguous phrase: a warning in the docs lint, a refusal in launch

A scope leakage (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/10-docs.md:140` — "Unambiguous change-narration blocks; phrases that can also describe present state warn advisorily rather than block."
- End B: `.abcd/development/brief/04-surfaces/04-launch.md:304` — "A pair the words cannot tell apart is refused, not passed: the tier is a release gate"

10-docs.md gives change-narration to the currency lint, which it presents as the check that gates a release, and says phrases that can also describe present state only warn. 04-launch.md runs its own hard-fail change-narration gate over the shipped doc bodies and refuses any pair the words cannot tell apart. The same ground is covered twice with contradictory outcomes, so a sentence that passes CI's docs lint with a warning refuses the cut. Neither chapter names the other's rule as the authority.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 278.

## Note, 24 December 2026, fifteenth round

A full run stopped after 77 minutes on one sentence of a help text that the launch gate's narration rule refuses. `make docs-lint`, `make precheck-gates` and both reviews had passed it, and the tests that see it, in internal/core/launch, take about ten seconds. The remedy above is changed to match: the earlier one changed only the words of two chapters, which would have left the late refusal in place.
