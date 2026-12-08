---
id: dcn-2612071747087416
slug: the-drive-asks-the-harness-for-the-login
date: 2026-12-07
on_auto: true
---
2026-12-07 — The drive asks the harness for the login from disk before its question and refuses there only on an answer of logged out; a harness that does not answer is left to the checks after the yes, as before. Its refusal prints with the drive's own prefix alone: writeRefusal drops the generic abcd: word only for a message opening abcd drain --drive:, and the other verbs keep theirs, which their tests assert. Grounds: iss-2612071554438056; widening the prefix rule to every verb is a separate change across the CLI style batch.
