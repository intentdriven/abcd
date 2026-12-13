---
schema_version: 1
id: "iss-2612112258517630"
slug: "at-the-hidden-key-paste-in-ahoy-connect"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "connect-1211 review at 2738990"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/hiddenback.go"
remedy: "In the after-ESC state of the hidden-line reader treat a second ESC as the start of a new sequence, and add a pty row for ESC ESC [ D."
---

At the hidden key paste in ahoy connect, a second ESC straight after an ESC is dropped without starting a new sequence, so Option-arrow on a terminal that sends ESC ESC [ D appends [D to the key, which is then refused with a 401 and asked again. Found by the connect-1211 ruthless review at 2738990.
