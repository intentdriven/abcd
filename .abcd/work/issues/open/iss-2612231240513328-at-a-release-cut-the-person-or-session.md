---
schema_version: 1
id: "iss-2612231240513328"
slug: "at-a-release-cut-the-person-or-session"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/receiptwrite.go"
remedy: "Add a required gate field to the return and refuse a return whose gate is not the one it is given for, naming both. In the same change, update the example in internal/core/surface/examples.go, commands/launch.md, the release-gate README and the tests that give one return to both gates. Build it with iss-2612230003527090, which changes the same call. Do not refuse equal bytes alone, since two honest returns that found nothing can be equal. Test, failing first: in internal/core/lint, the return written for one gate is refused when given for the other."
---

At a release cut, the person or session writing the receipts can file one reviewer's return as both release reviews, or swap the two returns, and the release gate admits it. abcd launch receipts write takes each return as <gate>=<file>, but the return has no field saying which review it is (ReceiptReturn in internal/core/lint/receiptwrite.go). The writer fills in the gate as the detector and, for the cross-check, the hash of its pinned prompt, from what was typed. Nothing compares the two returns, except that one deferred record may not be named twice, and that does not catch a swap. It takes one slip in a command typed about once a cut, and no case was found. Read in the code; nothing was run. The writer arrived in the reviewed commits and is released in v0.19.1.
