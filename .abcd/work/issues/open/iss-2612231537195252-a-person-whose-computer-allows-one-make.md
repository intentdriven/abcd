---
schema_version: 1
id: "iss-2612231537195252"
slug: "a-person-whose-computer-allows-one-make"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/defaults/rules.json"
remedy: "Change the words only. In the LOAD rule, at both places in `commands/implement.md` and in the help in `internal/surface/cli/implement_load.go` (then regenerate `docs/reference/cli/commands.md`), say that a trial by variable is the person's, and that an agent lowers a limit with `abcd implement load limit` and never raises one. What stays: the variable still wins over the file. Making it only lower, or having the guard refuse it on an agent's line, needs a new decision that changes dcn-2610161814279204. Test, seen failing first: the LOAD rule that names either variable also says that the trial is the person's."
---

A person whose computer allows one `make preflight` at a time can get up to four, because an agent may put `ABCD_LOAD_PREFLIGHTS=4` in front of the command. `PersonPreflightSlots` and `PersonRaceRuns` (`internal/core/implement/load_slots.go`) read the variable before the person's file and take it as the person's own value, which also bounds `abcd implement load limit`. The LOAD rule sent to agents (`internal/core/rules/defaults/rules.json`) offers both variables for a trial and does not say that the trial is the person's; nor do `commands/implement.md` and the command's help. Yet an agent may move a limit only the safer way (dcn-2612111730178396). `ABCD_LOAD_RACE_RUNS` alone does nothing at one preflight at a time, so two race runs need both variables. Rare: a search of this checkout's local logs and scratch folders found no agent doing it. The load limit and the memory floor still bound the harm. `abcd guard check` allows the line; the rest was read in the code, and no test was run. That the variable wins follows adr-2611011332427073; dcn-2610161814279204 lets a person raise the limit.

Added 24 December 2026, from a comparison of all the open records with each other: The LOAD rule that names both variables never reaches an agent whole, because the domain is longer than the prompt hook may send (iss-2612230853211192). Build that first or both together. Keep the variables and the sentence that a trial is the person's side by side, in the part that is sent or on the page the rule names. The test must read the place where the variables then stand, and fail when it finds none.
