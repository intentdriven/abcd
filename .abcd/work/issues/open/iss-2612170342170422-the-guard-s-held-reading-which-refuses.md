---
schema_version: 1
id: "iss-2612170342170422"
slug: "the-guard-s-held-reading-which-refuses"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "security review of heldread-1216 at dcae37ab27"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "Refuse in the held reading a line that sets promptsubst or runs print -P with a dollar-paren in its argument, a PS4 assignment holding a substitution, and an arithmetic use of a variable whose value the line assigns with a subscript holding a substitution; where a line's own assignments are not visible, record the limit beside the globsubst route"
---

The guard's held reading, which refuses while the person is away the shell lines the agent host would stop to ask about, misses three routes by which a shell runs code from a value it reads as inert, found by the security review of heldread-1216 at dcae37ab27 with echo-only probes: zsh's print -P under the promptsubst option runs a single-quoted command substitution; bash runs a command substitution held in PS4 once set -x is on; and bash evaluates a variable holding an array subscript with a command substitution when the variable is used inside arithmetic, as in $(( x )), (( x )) or an array subscript naming it. Each predates the branch. A miss here stalls an unattended run at the host's question rather than letting a delete through, since the hazard rules judge the delete separately. The globsubst route is already recorded in iss-2612161142287792.
