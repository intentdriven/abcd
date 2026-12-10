---
id: dcn-2612090322585877
slug: itd-22-open-question-1-where-a-host
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision moving the profiles into a validated data file behind the same interface"
on_auto: true
---
2026-12-09 — itd-22 open question 1 (where a host profile lives): in code, one Go type per host behind one interface in the front-door tier (internal/surface/hostprofile), since adr-23 keeps transport knowledge such as a hook's payload and exit codes out of internal/core, never in committed configuration a generic adaptor reads; the core's parity package holds only the manifest, the interfaces a host implements and the check, and each host's profile, emitter and declaration live in that front-door package and are handed to the check (dcn-2612090333469548). The reference host is profile 1 and its hook entrypoints keep their behaviour byte for byte. Grounds: the 2026-10-23 SOTA note found the documented hook contracts differ in event names and in which events honour a blocking exit, which is logic rather than data; one-canonical-primitive requires the guard's and the prompt router's payload handling to share one profile rather than carry one each; and a configuration file would be a second, unvalidated way to change what a hook decides. Reverse: a host whose contract proves to be pure data, and a decision moving the profiles into a validated data file read by the same interface.
