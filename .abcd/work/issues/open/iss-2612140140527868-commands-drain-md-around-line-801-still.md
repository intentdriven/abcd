---
schema_version: 1
id: "iss-2612140140527868"
slug: "commands-drain-md-around-line-801-still"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Reword the bounded-run sentence in commands/drain.md, and the brief's drain chapter if it matches, to say a held setting that changed holds the pass until the person settles it, as holdAtPass does, citing the held-change paragraph; check every other mention of a held change ending a run with a grep in the same change."
---

commands/drain.md (around line 801) still says a bounded drive run ends on the refusal of a held setting that changed, while the same page's held-change paragraph (around line 355, from the drive-hook fix, iss-2612131638030281) and the loop's holdAtPass say a pass waits for the person instead; the brief's drain chapter (.abcd/development/brief/04-surfaces/35-drain.md, around line 932) appears to say the same stale thing. A reader of the bounded-run paragraph expects the drive to end where it now waits.
