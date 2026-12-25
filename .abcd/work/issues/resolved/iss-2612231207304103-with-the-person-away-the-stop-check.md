---
schema_version: 1
id: "iss-2612231207304103"
slug: "with-the-person-away-the-stop-check"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/judge.go"
remedy: "Say nothing when a scheduled look falls inside the limit and the owed set and its next step are the same as when the check last spoke, and speak again when either changes; this changes dcn-2610181035361997, so it needs a decision first."
resolution: "A hold for owed work now gives its text once in a chain of held stops while a scheduled look qualifies, and the next stops of that chain are let go without counting as looks. After the first hold for a set, two looks let it go, and from then it is held once after each look that fires, and while live work stands for every item the session can do itself looks release it for up to 18 hours; this is kept as decided in dcn-2612241928313691, so the remedy of silence until the set changes was not taken. The lateness allowance on a recurring timer stays with iss-2611101316145184."
impact: fix
resolved_by:
  commit: "ec7ffcea17800e237cae7fa6fe9084bd6d3bacd0"
---

With the person away, the stop check speaks at every turn's end, also when the session already holds a scheduled look inside the limit the check names and nothing has changed since it last spoke. Its text comes back as a new turn, so the session answers, stops and gets it again. Measured in one session's log for 23 December 2026, midnight to 12:05: 511 such messages, 384 of them with no tool call since the one before, 32 in the longest row; 364 asked for a pull-request step and 102 for a full run of a branch that lands together with others. Each costs a turn that rereads the whole conversation. In the code, a look releases an unchanged set holding an item the session can act on at most twice, counted by stops released and not by looks that fired; every later stop is then held until the set changes. That rule is deliberate (dcn-2610181035361997): before it, repeated releases left a behind pull request unmoved for eleven hours. How this differs from its neighbours: iss-2611110707295084 is about which running work counts as live, iss-2612081104517463 about a live full run not counting as movement, iss-2612030730221892 about a run in a second worktree not being counted, and iss-2612092228165117 about running work of any kind; this one is about the words being repeated when nothing is new, whatever is running. The closest is iss-2611260001393033, whose later sightings saw the same repeat and whose remedy would let an unmoved hold go. Any project whose sessions work while the person is away has the same.

Graded minor: it costs time and tokens, loses no work and gives no wrong result, and the related records on the same check (iss-2611110707295084, iss-2612081104517463, iss-2612030730221892, iss-2612092228165117, iss-2611260001393033) carry the same grade. A session can avoid most of it meanwhile by holding one waiting command instead of ending its turn.

## Figures 2026-12-23, fifth round

A related report the same evening: the check's deadline does not count an hourly wake, whose start is shifted by up to half its period, so extra one-off wakes were added, and they go stale when the work moves.
