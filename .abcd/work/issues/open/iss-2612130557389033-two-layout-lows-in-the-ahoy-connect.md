---
schema_version: 1
id: "iss-2612130557389033"
slug: "two-layout-lows-in-the-ahoy-connect"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "connect-1211 security review of c9887a3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_wizard.go"
remedy: "Make the tree above a list a function called at each draw, and count the pad and the source when deciding to break a value."
---

Two layout lows in the ahoy connect answers tree: the Address row above a step's list is computed once per step, so a window resized during the step cuts it; and a value exactly the room's width is not broken although its pad and source push it past the window. Found by the connect-1211 security review of c9887a3.
