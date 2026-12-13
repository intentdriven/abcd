---
schema_version: 1
id: "iss-2612130557433251"
slug: "a-drivepin-1211-test-compared-a-raw-t"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "drivepin-1211 CI"
origin: researcher-authored
production_mode: hand-written
remedy: "Add a test helper that redacts an expected path as the output is redacted, or a lint that flags a t.TempDir() path compared with redacted output."
---

A drivepin-1211 test compared a raw t.TempDir() path with output that had passed through RedactHome, so it passed only where TMPDIR sits outside HOME and failed on CI; nothing catches the shape before CI does.
