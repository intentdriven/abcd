---
schema_version: 1
id: "iss-2612230851246500"
slug: "abcd-offers-abcd-launch-ship-dry-run-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/examples.go"
remedy: "Make the example abcd launch ship --changelog-json changelog.json --dry-run, which is accepted and writes nothing; bare abcd launch ship composes and ingests the cut when the composer is routed to a provider. After docs fidelity record offer abcd launch --dry-run, and after abcd launch drop the preview step. Reword the two steps that call the bare command the whole cut, and update the command pages that copy these. Test: each worked example and next step gets past flag validation."
---

abcd offers abcd launch ship --dry-run as the worked example and as a next step, and that exact call is always refused with exit 2. ship.go refuses --dry-run without --changelog-json. The example is in examples.go and reaches the help, the explanations and the generated pages. next.go gives the same call after abcd launch and after abcd docs fidelity record. A related next step calls the bare command the way to cut the release, which is loose: with the host as composer, the default, it is only the first half. This was found by reading; no command was run. It happens to anyone who copies the line. The refusal does name both ways forward.

Added 24 December 2026, from a comparison of all the open records with each other: Write this test once for both tables. If it runs each row up to the verb's own argument checks, it will also fail on the rows of iss-2612230851270175 (no `--by`) and iss-2612230851278199 (no source path), so fix those in the same change. It will not catch iss-2612230851251369 or iss-2612232322445231, whose flags are valid. They need their own tests.
