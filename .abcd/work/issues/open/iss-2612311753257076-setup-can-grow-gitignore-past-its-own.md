---
schema_version: 1
id: "iss-2612311753257076"
slug: "setup-can-grow-gitignore-past-its-own"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Check the complete new content against gitignoreMaxBytes before each of the three writes and leave the file as it was on refusal; a test with a file at the limit expects a refusal and unchanged bytes."
---

Setup can enlarge a .gitignore that is within its own read limit into one it then refuses to read. gitignoreMaxBytes (internal/core/ahoy/gitignore.go:30) caps the read at 256 KiB, and a file exactly at the cap is accepted. rewriteVisibilityBlock (:347-383), addMissing (:298-326) and keepLocalTier (internal/core/ahoy/ignore_tier.go:98-118) each add lines and write the result without checking its length against that cap. The next rewrite then refuses the file setup wrote as oversize. Read from the code, not run.
