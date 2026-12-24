---
schema_version: 1
id: "iss-2612230003090042"
slug: "with-the-technical-facilitator-on-auto"
severity: "minor"
category: "inconsistency"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Until iss-2611101316403474 is ruled on, name the route that works under auto, abcd capture promote and then a build of the planned issue, in the dry run, its help and commands/drain.md, and change drain_summary_test.go with them. Letting the build accept serious issues on auto is a change of trust and belongs to that ruling. Resolve the two together."
---

With the technical facilitator on auto, abcd drain --dry-run and commands/drain.md tell an agent to run abcd build on serious issues, and abcd build refuses every one of them, saying the issue is a person's. Only the listing reads the facilitator's mode; the build does not. The refusal is clear and harmless, but the listing never names a command that works. iss-2611101316403474 records the refusal itself and waits on a ruling.

Added 24 December 2026, from a comparison of all the open records with each other: Write the whole route: abcd capture promote, plan the draft intent, push the plan to origin's default branch (iss-2612232223198337 will refuse an unpushed plan), then abcd build <itd-N>. Do not say to build the issue: a serious issue is still refused after promotion. Use the same words for pushing the plan as the new refusal. Test: under auto, the dry run and help name this route.
