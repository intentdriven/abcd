---
schema_version: 1
id: "iss-2610152204590878"
slug: "the-outbound-runs-the-check-reading-of-a"
severity: "nitpick"
category: "bug"
source: "user-observation"
found_during: "outbound one-switch final review, 2026-10-15"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/outbound_hook.go"
remedy: "Accept braced parameter expansions as the command word in outboundHookRunsCheckRe, with a test"
resolution: "A plain unquoted ${name} standing as the command word in front of lint outbound is now read as running the check, with table cases for what must and must not match. An expansion that is only an argument, after a }, a ! or a keyword, still reads as the program."
impact: fix
resolved_by:
  commit: "8325fccce69a2e137f6bd278e330cc636ac1ceda"
---

The outbound 'runs the check' reading of a hook's text does not recognise an unquoted ${bin} lint outbound, so a hook that runs the check still draws the not-wired note and gets the copy of the check saved beside it.

## Grounds

- pursued: a commit-msg hook that runs the check through an unquoted ${name} draws no not-wired note; such a hook still drawing it because the word is not read, or a hook that does not run the check being silenced by this reading other than through an argument after a }, a ! or a keyword or a separator inside a quoted string, would show it wrong
