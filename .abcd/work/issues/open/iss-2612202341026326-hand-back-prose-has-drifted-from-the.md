---
schema_version: 1
id: "iss-2612202341026326"
slug: "hand-back-prose-has-drifted-from-the"
severity: "nitpick"
category: "documentation"
source: "agent-observation"
found_during: "review-of-stophold-1220"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/doc.go"
remedy: "Bring doc.go's record field list up to date (handed_back carries an optional note), and word the note's time as last moved or last fetched by which source fetchedAt used."
---

Hand-back prose has drifted from the code in two places: the record field list in doc.go still describes handed_back as once per branch and head and omits the optional note, and the note says when the default ref last moved although fetchedAt falls back to the last fetch time when the ref has no reflog.
