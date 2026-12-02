---
schema_version: 1
id: "iss-2610252214458874"
slug: "37-reserve-md-29-33-says-the-verb-does"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S08"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/37-reserve.md"
remedy: "Name the sweep as the fourth form in one sentence that points at adr-2610161940004937 and commands/reserve.md § Sweep spent reservations, and add its exit 0/2 to Exits, or replace the forms paragraph with that pointer."
resolution: "Fixed by f8de4f61c, first released in v0.16.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.1
resolved_by:
  commit: "f8de4f61c5543c1fc33db5a8540bde03eb59cdc0"
---

37-reserve.md:29-33 says the verb 'does one of two things' (reserve or release) plus 'a third form, the holder query'; the sweep form shipped on 2026-10-16 (internal/surface/cli/reserve_sweep.go:30; commands/reserve.md:293-329; adr-2610161940004937) and is absent from the chapter's prose and its Exits (:364-390), though its own appendix lists the three flags (:415-421).
