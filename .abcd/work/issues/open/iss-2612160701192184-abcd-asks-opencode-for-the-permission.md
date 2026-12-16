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
remedy: "work out which agent opencode itself would choose, reading default_agent from every configuration layer the comment in pin.go lists, and ask for that agent's rules; where any layer cannot be read, ask for build's as today and say so; name an agent on the run only where it is the one opencode would choose; those files can hold keys, so no error, log or record repeats what they hold"
---

abcd asks opencode for the permission rules of the agent named build before an opencode run, but a run names no agent, so the person's default_agent is the one that works. Where that is another agent, its own denial of the run's brief or receipt folder is found only at run time, as a missing receipt; a denial kept for build alone refuses a run that would have worked; and a machine with build switched off has every run that needs the grant refused. The comment in the file states the first two as a known limit. The one opencode command that names the default agent prints the whole configuration, keys included, so abcd must not read it.
