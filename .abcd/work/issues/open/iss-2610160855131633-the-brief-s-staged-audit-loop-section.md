---
schema_version: 1
id: "iss-2610160855131633"
slug: "the-brief-s-staged-audit-loop-section"
severity: "minor"
category: "drift"
source: "user-observation"
found_during: "v0.15.0 deferred findings, PR2, 2026-10-16"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/05-intent.md"
remedy: "Rewrite the staged audit-loop section (05-intent.md) and the 'Audit-loop mode and budget (staged: itd-50)' paragraph of 03-configuration.md to describe the loop as abcd build's last stage for every intent, with its per-run round count (--fix-rounds, pace.fix_rounds, bundled 3), per itd-50's 2026-09-21 re-scope, or drop the per-intent audit_mode and audit_budget keys from the brief; check against itd-50 and its spec."
---

The brief's staged audit-loop section (05-intent.md, the per-intent audit_mode and audit_budget keys) and 05-internals/03-configuration.md:353-363 still describe the audit loop as a per-intent mode, while itd-50 records that on 2026-09-21 the loop was re-scoped to the last stage of abcd build, not a per-intent mode; the staged text contradicts the intent it cites. Found while fixing iss-2610160608394392, 2026-10-16.

Carried over from iss-2610262039297157 when it was closed as a duplicate: the 'Audit-loop mode and budget (staged: itd-50)' paragraph of 05-internals/03-configuration.md (line 417 when filed, now 993-996) has audit_mode and audit_budget (default 3) elected per intent in the intent's frontmatter, so that one intent can loop while another stays record-only. itd-50's decisions of 2026-09-21 (planned/itd-50-loop-toward-acceptance.md:98) make the loop build's last stage for every intent the run ships, with the round count a per-run value: --fix-rounds, pace.fix_rounds, bundled 3. A builder following the brief would add per-intent keys the intent's own rulings replaced, which is why the duplicate rated the finding major. The consistency pass of 2026-10-26 filed it as finding 864 (cfk-4bc2a0e6ab6ec723).
