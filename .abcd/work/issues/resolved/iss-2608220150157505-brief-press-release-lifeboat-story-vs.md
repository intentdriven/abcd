---
schema_version: 1
id: "iss-2608220150157505"
slug: "brief-press-release-lifeboat-story-vs"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "abcdev-site-plan investigation 2026-08-21"
found_at: ".abcd/development/brief/01-product/01-press-release.md"
deferred_after: "v0.11.1"
deferral_reason: "ruling owed to the product thinker (renewed by run A 2026-09-29 after the v0.10.0 grant lapsed at the v0.11.0 anchor): Which story leads abcd: the lifeboat (the brief's press release) or the product thinker (the README)?"
remedy: "Waits on the lead-story ruling (rulings-owed): if the lifeboat leads: rewrite README's opening to the brief's press release; if the product thinker leads: rewrite brief/01-product/01-press-release.md to README's story and close the brief's open question; either way abcd identity re-renders the tagline and pitch so every registered surface agrees."
resolution: "Fixed by c4fc433ea, first released in v0.10.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.10.0
resolved_by:
  commit: "c4fc433ea62515d038380352fb8002b939376798"
---

The brief's press release (brief/01-product/01-press-release.md) tells the lifeboat story while README tells the product-thinker story the landing page will render; the brief already records the divergence as an open question. The site follows docs/, so the question does not block the site work, but the two front doors describe different products until it is answered

## Remedy grounds (2026-09-29)

The identity block is the repository's single source for positioning, so the chosen story lands once and propagates. Rejected: keeping both stories on separate front doors, which is the divergence reported.
