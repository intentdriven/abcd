---
schema_version: 1
id: "iss-2612130557348586"
slug: "a-run-limits-file-that-does-not-parse"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "autoscope-1211 reviews of 64ecf3b"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_limits.go"
remedy: "Let --reset replace a run limits file that does not parse with one that holds no run-time limits, saying it did so, or have the refusal name the file and how to clear it; with a test."
resolution: "A reset over a run limits file that does not parse replaces the whole file with one holding no run value and says so, in the text and as replaced_unparsed in --json; the listing and a set still refuse the file and name that reset. A file refused for what it is, or that cannot be read, is left as it was."
impact: fix
resolved_by:
  commit: "8363fd0907c2f154d0338a6067e59dfc5feabaaf"
---

A run limits file that does not parse blocks abcd implement load limit <key> --reset, the one command meant to take a key back out of it, so the person has to remove the file by hand. Carried by the autoscope-1211 reviews of 64ecf3b.

## Grounds

- pursued: a person clears a run limits file that does not parse with the reset alone, never by hand; a reset that still refuses such a file, or one that replaces a file refused for another reason, would show it wrong
