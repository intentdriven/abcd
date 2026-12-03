---
schema_version: 1
id: "iss-2612030733351684"
slug: "a-json-file-or-payload-that-abcd-reads"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/jsonstrict/jsonstrict.go"
remedy: "Remove what follows the document: a file that is one JSON document, with whitespace or a newline after it, loads as before."
resolution: "Fixed in this change: the readers that decode one JSON document check its end with jsonstrict.NoTrailing and refuse content after it, each in its own error form."
impact: fix
---

A JSON file or payload that abcd reads as one document, followed by a stray '}' or ']' and anything after that, loaded as the document alone. It is now refused as content after the one JSON document, so that what is read is exactly the one document written, never a part of the file. A committed .abcd/guard.json that ends that way is now read as malformed, and the guard falls back to the bundled defaults until the stray content is removed.
