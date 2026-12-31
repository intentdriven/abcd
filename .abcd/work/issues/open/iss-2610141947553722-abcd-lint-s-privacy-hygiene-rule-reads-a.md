---
schema_version: 1
id: "iss-2610141947553722"
slug: "abcd-lint-s-privacy-hygiene-rule-reads-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "hosted-sites build, bare abcd lint run"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/research/notes/2026-10-14-abcdev-app-github-builds-and-cache.md"
remedy: "Treat a dotted number as an address only where its context reads as one (not after 'section', '§' or 'RFC N'), or skip prose files' section citations, with a test on '[redacted-address]'"
refines: [iss-2609290845269642]
---

abcd lint's privacy-hygiene rule reads a dotted RFC section number such as [redacted-address] in prose as a non-reserved IPv4 address and fails the file

Added 31 December 2026: section numbers are not the only shape read wrongly. On this day's bare `abcd lint`, three comments in internal/core/matrix (report.go, rerun.go, run.go) that give a matrix cell id, one line of drawing data in internal/surface/session/web/session.js, and a comment in internal/core/guard/hostheld.go naming the shell's assign-default operator (two colons and an equals sign) are each reported as a network address. A repair that knows only section citations leaves these five.

Added 31 December 2026: a four-part number directly after a section word or a section sign, with parts of one or two digits and nothing but a space, closing punctuation or the end of the line after it, is no longer read as an address. The RFC citation and the other shapes above remain.
