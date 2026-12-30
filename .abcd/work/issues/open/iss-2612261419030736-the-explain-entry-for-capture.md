---
schema_version: 1
id: "iss-2612261419030736"
slug: "the-explain-entry-for-capture"
severity: "nitpick"
category: "inconsistency"
source: "user-observation"
found_during: "record review, 2026-12-26"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/refusal/refusal.go"
remedy: "Add both commands to the RaisedBy list of CaptureInvalidInput."
---

The explain entry for capture/invalid-input omits abcd capture promote and abcd capture wontfix, though both answer with that code (captureRefusalCode in internal/surface/cli/cli.go falls back to it).
