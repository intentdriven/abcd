---
schema_version: 1
id: "iss-2612230853192589"
slug: "when-a-drain-hands-back-an-issue-linked"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/eligible.go"
remedy: "Name one command that is right for every status, abcd <itd-N>, which says what a record is and its next move. Change promotedReason, the drain help in internal/surface/cli/drain.go (then regenerate the command reference) and the row in commands/drain.md. Test: the reason names abcd <itd-N> for its intent and no longer names abcd build."
---

When a drain hands back an issue linked to an intent, the reason it gives can name two commands that both refuse. promotedReason in eligible.go suggests abcd build or abcd intent audit for any linked intent, without looking at the intent's status folder. A draft intent fails the readiness check of build, and audit refuses anything not shipped. The command that works on a draft, abcd intent plan, is not named, nor is the --auto-plan flag of build. A discipline or superseded intent has no working command at all. The drain command's help and commands/drain.md name the same two commands. On a draft, build's refusal names the right next step, so the person is one command away. This was found by reading; no test was run. It happens whenever the linked intent is a draft, which includes any issue just promoted.
