---
schema_version: 1
id: "iss-2612160709170152"
slug: "the-shell-guard-s-forge-text-reading"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "guardmention-1216 security review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/forge.go"
remedy: "teach forgeValues which gh pr and gh issue flags take a value, so a value is never read as a flag, and until then do not shadow a title when the word before a later title flag is an unknown flag with no equals sign; tests cover a label named --title and a body file after such a value"
---

The shell guard's forge text reading does not know which gh flags take a value, so a flag's value that looks like a text flag is misread: in a gh pr create where an unknown value-taking flag such as --label is followed by the word --title, gh takes that word as the label, while the guard reads the next word as a later title, shadows the real title and skips its issue mention; the same gap already leaves a body file unread for every forge check when its flag follows such a value. Found in review of guardmention-1216; the shadowing half needs a label, milestone or branch literally named like a flag.
