---
schema_version: 1
id: "iss-2612161445239288"
slug: "typing-at-a-plain-choice-takes-another"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "building the shared question lists"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/picker.go"
remedy: "At a plain choice, keep the answers whose label starts with the typed text, and only where none does those that hold it."
resolution: "Typing at a plain choice keeps the answers whose label starts with the text, decide later among them, and only where none does those that hold it, in the arrow-key list and the numbered one; a long list and one with a typed part are searched as before."
impact: fix
---

Typing letters at a plain choice kept every answer whose label held them anywhere, so with answers such as "Yes, record the change" and "No, leave it" typing n and then ENTER took the yes.
