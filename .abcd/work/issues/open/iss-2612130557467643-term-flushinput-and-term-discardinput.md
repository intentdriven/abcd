---
schema_version: 1
id: "iss-2612130557467643"
slug: "term-flushinput-and-term-discardinput"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "connect-1211 ruthless review of 027114e"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode.go"
remedy: "Move the callers onto DiscardInput and drop FlushInput with its refusal test."
---

term.FlushInput and term.DiscardInput make the same call and differ only in an error FlushInput returns that no caller reads. Found by the connect-1211 ruthless review of 027114e.
