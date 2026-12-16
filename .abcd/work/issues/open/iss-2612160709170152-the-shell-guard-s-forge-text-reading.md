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
remedy: "teach forgeValues which gh pr and gh issue flags take a value, so a value is never read as a flag; a fail-first test puts a text flag as the value of an unknown value-taking flag and expects the guard to judge the text gh posts, and once title shadowing lands, a test with a label named --title expects the posted title still judged"
---

The shell guard's forge text reading (forgeValues in internal/core/guard/forge.go) does not know which gh flags take a value, so a word gh takes as the value of a flag such as --label can be read by the guard as a text flag, and the guard can judge a body or title other than the one gh posts. Branch guardmention-1216, not yet merged, adds title shadowing (only the last title counts), which widens this: a value spelled --title would shadow the real title and skip its issue mention. That half needs a label, milestone or branch literally named like a flag, and gh pr create may refuse such a line, so it bites mainly on gh pr edit. Found in review of guardmention-1216. abcd added this gap: the guard states a check it does not fully perform, so it is abcd's to fix; the only input is the agent's own command line, and on a pull request the hosted checks judge the title and body again after the push, so it is an open bug, not a private advisory.
