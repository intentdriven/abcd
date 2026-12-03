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

A JSON file, payload, request body or answer that abcd reads as one document is refused when anything follows that document: a second document, a stray '}' or ']', or any other text. Whitespace after the document is not content. Such input used to load as its first document alone; what is read now is exactly the one document written, never a part of it. A committed .abcd/guard.json with content after its document is read as malformed, and the guard falls back to the bundled defaults until that content is removed.
