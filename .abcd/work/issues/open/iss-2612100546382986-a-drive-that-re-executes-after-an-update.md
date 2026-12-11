---
schema_version: 1
id: "iss-2612100546382986"
slug: "a-drive-that-re-executes-after-an-update"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "Refuse a carried review set whose class list is empty, since a drive always writes the full class map, with a test that such a value is refused."
---

A drive that re-executes after an update accepts a carried review set whose class map is empty, and the drift check then compares no class at all, so such a set would hide any later change to the reviewer classes. Only an agent that strips the host markers and starts a resuming drive by hand can supply one, and that agent could already edit the configuration directly, so this is hardening, not new exposure.
