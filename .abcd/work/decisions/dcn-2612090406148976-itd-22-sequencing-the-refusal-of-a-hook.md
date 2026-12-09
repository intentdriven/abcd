---
id: dcn-2612090406148976
slug: itd-22-sequencing-the-refusal-of-a-hook
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision landing the refusal behind a version check"
on_auto: true
---
2026-12-09 — itd-22, sequencing the refusal of a hook command with no --host: the reference shims start passing --host in the seam step, and the refusal itself is the spec's last step, which lands only after a release carrying those shims. An installed plugin's shims run a dogfood build of the default branch, or an abcd on PATH, that can be newer than themselves, and a binary refusing their missing --host would hold every guarded call on that machine. Until itd-22 ships no host but the reference host is declared, so the reference default does no harm meanwhile. Grounds: the security review's decision that a missing --host is refused, and the reference shim's dogfood path, which exits with whatever the dogfood build returns on the guard event. Reverse: a release cadence too slow for the step, and a decision landing the refusal with a version check instead.
