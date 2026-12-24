---
schema_version: 1
id: "iss-2612240932288817"
slug: "the-mark-that-says-a-person-has-to-act"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "the review round of the drive's wait for free disk space"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/driveevent.go"
remedy: "Show such a line differently on the screen, or drop the mark. Test: an event with the mark is drawn differently from one without it."
---

The mark that says a person has to act on a drive's event is copied to the drive's screen and read by nothing there. The loop sets Acts on a drive event and the surface copies it into the screen's event, where no drawing reads it. Read in the code.
