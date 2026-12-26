---
schema_version: 1
id: "iss-2612250053461569"
slug: "the-form-abcd-land-review-brief-rests-on"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a delta review on 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/brief.go"
remedy: "Run the path check of the recording over base..head when the delta form is asked for, and refuse in the words of the recording, naming the full review pair as the next step."
resolution: "abcd land --review-brief --rests-on now judges the delta as recording it does and prints no delta review form where the delta does not stand, for example where the change reaches a decision, an open issue or a spec, adds or removes a file, or rests on a commit with no full review pair recorded: it refuses in the words the recording would use and names the full review pair as the next step. The returns themselves are still judged when they are recorded."
impact: fix
---

Asking for a delta review brief (`abcd land --review-brief` with `--rests-on <base>`) produced a return to fill in without first checking that the delta could be recorded. Where the change reaches something a delta review is not allowed to cover (specs, decisions and open issues are examples), `--record-review` rejects the finished return and the reviewer's work is wasted. This happened to two returns on 24 December 2026.
