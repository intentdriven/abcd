---
schema_version: 1
id: "iss-2612230107074024"
slug: "a-docs-review-of-one-commit-can-be-saved"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/docfidelity/store.go"
remedy: "Have the reviewer's answer repeat the commit it was asked to read, or give abcd docs fidelity record an option for it with no default, and refuse a save when that is neither the commit checked out nor one with the same files. Use the same form as the fix of iss-2612230003527090, so both commands behave alike."
---

A docs review of one commit can be saved as the review of another. abcd docs fidelity record labels the review with whatever commit is checked out when it is saved. The request names the commit to read, but the reviewer's answer has no place for it, so nothing notices when the checkout has moved on in between. The gates at spec close and at launch ship then accept the review for the newer commit. It needs a commit made while the reviewer works, which nothing forbids in a lane. Another command has the same fault (iss-2612230003527090).
