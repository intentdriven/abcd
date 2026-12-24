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
remedy: "Have both review agent definitions and the brief that writeValidatorBrief renders ask the reviewer to add each finding, and what it has read, to a progress file beside its return as it goes (never at the return path, which holds the finished return alone), and have a fresh reviewer in the same place start from that file; before a pair is handed out, ask each model for one word (ProbeLimit for a runner, a tiny agent the host starts for a reviewer the host runs), which shows that the model answers then, not that enough is left for a whole review. Test: a rendered brief names the progress file."
---

A reviewer that stops partway leaves no report, so its whole review is done again. This happens when the credit for its model runs out. On 24 December 2026 at about 20:25 UTC six reviews stopped this way, two in each of three sessions, with nothing saved (reported by those sessions; not reproduced). The brief of a build lane reviewer asks for the whole return at one path (`writeValidatorBrief`, `internal/core/implement/loop/validate.go`), and neither `agents/ruthless-reviewer.md` nor `agents/security-reviewer.md` asks for anything to be written before the end. abcd reads no remaining credit: neither shipped runner reports a quota (`internal/core/runner/runner.go`), and a limit met by a reviewer the host runs never reaches the loop (iss-2610100913095172). abcd can ask a model for one word (`ProbeLimit`, `internal/core/runner/limit_probe.go`, claude runner only), which a drive uses to ask whether a limit has lifted.
