---
schema_version: 1
id: "iss-2612130557467141"
slug: "a-read-only-reviewer-s-probe-batch-for"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "routeflag-1210 review of 03f413a"
origin: researcher-authored
production_mode: hand-written
remedy: "Reviewer briefs forbid running a probe line through a shell: probes go only on guard check's standard input, from a file written with a delimiter that cannot occur in the probes."
---

A read-only reviewer's probe batch for the shell guard reused EOF as its outer here-document delimiter, so the shell ran probe lines and wrote four small files under /tmp; they were removed, and no repository or lab store was touched. Reviewer briefs did not forbid running probe lines through a shell.
