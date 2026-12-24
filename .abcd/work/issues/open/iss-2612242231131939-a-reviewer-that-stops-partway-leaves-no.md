---
schema_version: 1
id: "iss-2612242231131939"
slug: "a-reviewer-that-stops-partway-leaves-no"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "review rounds of 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Where the brief that writeValidatorBrief renders names a progress file beside the return, the reviewer adds each finding, and what it has read, to it as it goes; both review agent definitions ask for this only where a brief names the file. The file is for whoever runs the review: as point 3 of dcn-2610100000000002 has it for a limited agent, what is left is kept for review and never built on, so a fresh reviewer starts from the change itself and is not pointed at the file, and each hand-out sets aside whatever lies at that path, as saveAside does with the return. Before a pair is handed out, ask each model for one word (ProbeLimit, which works only on a drive's walled profile, not for every claude runner; a tiny agent the host starts for a reviewer the host runs): only an answer that says the limit is reached holds the pair back, any other outcome changes nothing, and abcd never swaps a model because of it. Tests: a rendered brief names the progress file; a second hand-out finds the path empty and the earlier file set aside."
---

A reviewer that stops partway leaves no report, so its whole review is done again. This happens when the credit for its model runs out. On 24 December 2026 at about 20:25 UTC six reviews stopped this way, two in each of three sessions, with nothing saved (reported by those sessions; not reproduced). The brief of a build lane reviewer asks for the whole return at one path (`writeValidatorBrief`, `internal/core/implement/loop/validate.go`), and neither `agents/ruthless-reviewer.md` nor `agents/security-reviewer.md` asks for anything to be written before the end. abcd reads no remaining credit: neither shipped runner reports a quota (`internal/core/runner/runner.go`), and a limit met by a reviewer the host runs never reaches the loop (iss-2610100913095172). abcd can ask a model for one word (`ProbeLimit`, `internal/core/runner/limit_probe.go`) only on a drive's walled profile, not for every claude runner; a drive uses it to ask whether a limit has lifted. Whether credit that has run out reads as such a limit was not checked. Related: iss-2610090642381632 changes the same agent pages.
