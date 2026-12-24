---
id: dcn-2612230939391068
slug: the-embargo-check-searches-each-commit
date: 2026-12-23
door: two-way
risk: low
reverse: "Revert the change that adds storedMessages in internal/core/embargo/check.go."
files: ["internal/core/embargo/check.go"]
on_auto: true
---
2026-12-23 — The embargo check searches each commit message of a range twice: as the commit stores it and as git converts it to UTF-8 from the encoding the commit's header names, whatever output encoding the repository configures, reporting a message both read alike once. Where the two forms differ, or the stored bytes are not UTF-8, a finding in the message quotes no line, since each form masks only what it matched. A file text and an added line are matched with NUL bytes dropped and quoted only when they are UTF-8 and hold none; no other encoding is converted. The stored forms of the whole range are read by one capped git cat-file --batch through gitutil.CatFileBatch, not one process for each commit. Only the message is searched, as before, not the author, committer or header lines. Grounds: a header that does not match the text hides it from the converted form, while the converted form alone finds a title kept in an older encoding, so neither is enough by itself.
