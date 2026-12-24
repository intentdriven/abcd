---
schema_version: 1
id: "iss-2612230950510254"
slug: "seven-text-lines-repeat-words-abcd-did"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/loop.go"
remedy: "Print each value quoted, with %q, after the masking it already gets, and leave abcd's own words around it as they are. Test each line with a value that reads as a second clause of abcd's sentence."
resolution: "Each of the seven lines now quotes the text it repeats: the model a receipt, a runner or a provider reports, an issue's or a spec step's title, a refused schema_version (a reading's too), a skip's reason, a recorded ground, a paused runner's first line of stderr, and an ADR's title in a brief."
impact: fix
---

Seven text lines repeat words abcd did not write without marking where those words begin and end, so a reader or a driving session cannot tell them from abcd's own sentence. They are the model name a receipt reports (renderRunRecord in internal/surface/cli/build.go), the title of an issue or a spec step in the note that a lane opened (laneWork in loop.go, openLaneRecorded in schedule.go), the schema_version of an issue record the reader refuses (internal/core/issuerecord/validate.go), the reason given to a drain's skip (skipPassed in drain_skip.go, and the held back line in internal/surface/cli/drain.go), an intent's recorded ground in the readiness and auto-plan checks (internal/core/intent/ready.go and autoplan.go), the first line a paused runner wrote to stderr (runner_pause.go), and an ADR's title in a lane's brief (brief_standing.go). None was found to lead to an act taken on abcd's authority; each is text a person committed or typed, or a tool's output.
