---
schema_version: 1
id: "iss-2612160701192184"
slug: "abcd-asks-opencode-for-the-permission"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the opencode launch fix"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode_grant.go"
remedy: "read the one key default_agent from the person's opencode configuration file, passing over and keeping nothing else, ask opencode for that agent's rules, and name the same agent on the run; where the file cannot be read, ask for build's as today and say so"
---

abcd asks opencode for the permission rules of the agent named build before an opencode run, but a run names no agent, so the person's default_agent is the one that works. Where that is another agent, its own denial of the run's brief or receipt folder is found only at run time, as a missing receipt; a denial kept for build alone refuses a run that would have worked; and a machine with build switched off has every run that needs the grant refused. The comment in the file states the first two as a known limit. The one opencode command that names the default agent prints the whole configuration, keys included, so abcd must not read it.
