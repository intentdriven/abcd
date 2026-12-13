---
schema_version: 1
id: "iss-2612131553567155"
slug: "the-about-text-of-abcd-reading-shown-by"
severity: "nitpick"
category: "ux"
source: "user-observation"
found_during: "abcd explain reading, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/reading.go"
remedy: "Reword the opening of the reading verb's About text, and anywhere else the user-facing surface uses blindness for this property, to say the reader is handed no context (the reading is cold), and update the help goldens."
---

The About text of abcd reading, shown by abcd explain reading and its help, opens with the word blindness for the property it describes, which reads as jargon to someone who has not met the term: what it means is that the reader is handed no context, which is what makes the reading cold.
