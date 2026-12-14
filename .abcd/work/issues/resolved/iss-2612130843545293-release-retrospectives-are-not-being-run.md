---
schema_version: 1
id: "iss-2612130843545293"
slug: "release-retrospectives-are-not-being-run"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut retrospective"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/reflect.md"
remedy: "Make the retrospective part of every cut: after the tag publishes, the cut's closing step runs abcd reflect interview with the reflection composer and writes it with reflect write, and the board names each released tag with shipped intents and no retrospective, so a missing one is visible until it is written"
resolution: "The retrospective is now the cut's closing step: launch.md's release day ends with step 8, which runs /abcd:reflect (the reflection composer, or abcd reflect interview in a plain Terminal) and files it with abcd reflect write, and the cut's last line names those commands; the board, in both views, names each release that shipped an intent and has no retrospective, newest first, with abcd reflect for the newest (reflect.Owed), never a release whose retrospective is present, starting at the store's oldest retrospective"
impact: additive
---

Release retrospectives are not being run: .abcd/development/retrospectives/ holds only v0.12.0, though every cut since has shipped intents; the cut ends with launch.md's hint to run abcd reflect and nothing asks for it, so a cut's lessons (such as v0.19.0's late breaking-change check, hand-built receipts and cut-day docs drift) live only in scratch notes and are lost.
