---
schema_version: 1
id: "iss-2612112258499363"
slug: "after-ahoy-connect-takes-back-a-block-it"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "connect-1211 review at 2738990"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "Keep a list of every credential name the run stored, have the cancel note name each one with abcd ahoy credential <name>, and when the note replaces the kept-saved-key refusal's own words say the command once."
---

After ahoy connect takes back a block it wrote, the note on what stays stored is incomplete: it names only the last credential the run stored when the run verified under two names, since the run keeps one name and each verification overwrites it; and after a take-back the kept-saved-key refusal names the credential command twice in one sentence, its own words and the cancel note that replaces its nothing-was-written part. A third part of the review, Ctrl-C at a step list printing a bare interrupted, was fixed on the branch before it merged (PR #2104). Found by the connect-1211 review pair at 2738990.
