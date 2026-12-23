---
schema_version: 1
id: "iss-2612230012428522"
slug: "the-figure-for-how-long-a-release-cut"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/cuttiming.go"
remedy: "In readCutTiming (reflect/cuttiming.go), start the span at the first emit step of launch ship, count previews that begin after it, and report earlier ones apart, as how many and when the first ran. Show a release with previews and no emit as previewed, not cut. Correct the two sentences in commands/reflect.md and state the rule in the brief's reflect chapter in the same change. Test with a preview five days before the emit and one after it."
---

The figure for how long a release cut took can start days too early. It opens at the first launch preview anyone ran after the previous release, although previews are also run to see what is queued or to learn which docs reviews are owed. In six release cycles since September 2026 the first preview came between 7 hours and five and a half days before the tag, and two of those were builders trying the command. The printed line gives that moment as the cut's start with no caveat. commands/reflect.md admits that an early preview stretches the span and says the times per phase show where it went, but they hold only a count and a total for each phase, so they cannot. The figure was asked for so that two cuts could be compared.
