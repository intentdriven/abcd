---
schema_version: 1
id: "iss-2612161522224382"
slug: "an-ascii-list-draws-arrows-in-its-key"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "building the shared question lists"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/list.go"
remedy: "Name the arrow keys UP/DOWN in a list's key line where the list is drawn in ASCII."
resolution: "A list drawn in ASCII names the arrow keys UP/DOWN in its key line, at every kind of list, and the line still breaks between keys in a narrow window."
impact: fix
---

Where the locale has no UTF-8, the list that asks what a provider should do drew its key line with arrow characters such a terminal cannot show, though its pointer and ticks were drawn in ASCII.
