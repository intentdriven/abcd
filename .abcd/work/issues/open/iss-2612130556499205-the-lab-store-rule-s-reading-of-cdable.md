---
schema_version: 1
id: "iss-2612130556499205"
slug: "the-lab-store-rule-s-reading-of-cdable"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Read shopt -s and -u cdable_vars in lineSetsCdableVars, and stop reading the words after set's -- as option words."
---

The lab store rule's reading of CDABLE_VARS misses bash's spelling and over-reads set. lineSetsCdableVars reads setopt, unsetopt and set but not shopt -s cdable_vars, so after it a relative cd to a name that is no folder is read as that folder, while the zsh spelling is refused; and set with a word the line does not fix (set -- $x, set -- "$@" x) is read as able to turn the option on, so set -- $x; cd build && make > b.log is refused. Found by the routeflag-1210 ruthless review of round 27.
