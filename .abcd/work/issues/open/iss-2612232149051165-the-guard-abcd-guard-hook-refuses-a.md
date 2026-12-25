---
schema_version: 1
id: "iss-2612232149051165"
slug: "the-guard-abcd-guard-hook-refuses-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/match.go"
remedy: "Put the call's words into a body of several plain commands, as the guard does for a body of one, with the whole body as one group in the call's place, and judge that line by every rule. A command a rule names is then refused under that rule's name. Still refused, shown before and after: the same bodies with a dangerous command, a delete after a `cd` in a body, a body's output piped into a shell, a call with words inside a substitution, and every form the guard cannot fill in, which its page lists. Test: the lines above, refused today, allowed after."
---

The guard (`abcd guard hook`) refuses a small helper function called with words, unless its body is one bare command. `p(){ cat "$1"; }; p a.md` is allowed; `p(){ echo "== $1"; cat "$1"; }; p a.md` and `p(){ sed -n "$2p" docs/$1; }; p a.md 3` are refused, though they only read. The guard's page states this limit, and the refusal's reason is true. No record weighs its cost: in the transcripts read, 113 refusals were of functions called with words, and of 151 refusals over a function, 44 agents did not get through on the next call. Writing the commands out works today. Seen with `guard check`, none run.
