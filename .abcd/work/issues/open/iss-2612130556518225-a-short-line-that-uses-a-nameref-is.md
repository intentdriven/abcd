---
schema_version: 1
id: "iss-2612130556518225"
slug: "a-short-line-that-uses-a-nameref-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/carried.go"
remedy: "Read -n in declare and typeset as making the name stand for its target, array-like where the target is an array, so the value reading resolves it once instead of exhausting its budget; add rows for both lines."
---

A short line that uses a nameref is refused as command-too-long: arr=(a b); typeset -n ref=arr; echo $ref, and typeset -n ref=arr; cd $ref && make > b.log (declare -n too), are refused with a reason that says the guard could not read every value the line gives a word, though the line is short. The routeflag-1210 security review of 4a4a540 found typeset -n not read as making a name array-like, so cd $ref went unread; on main that line is refused, through this budget rather than by reading the option.
