---
id: dcn-2612300100300879
slug: the-fenced-session-s-plan-waits-on-more
date: 2026-12-30
door: two-way
risk: low
reverse: "Record a new decision that drops those waits, and amend steps 3 and 5 of spc-2612261243535264."
files: [".abcd/development/specs/open/spc-2612261243535264-a-session-abcd-starts-can-be-held-to-one.md"]
rule_texts: none
on_auto: true
---
2026-12-30 — The fenced session's plan waits on more of the sandbox's, by the session mending the records on auto: the step that opens a session (step 5 of spc-2612261243535264) also waits on sandbox steps 13, 15 and 18, and looks at the profile's login file as step 18 does before it opens; the step that builds the session's fence (step 3) also waits on sandbox step 4. Grounds: each brings something the waiting step's tests, or the open session, rest on.
