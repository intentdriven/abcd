---
schema_version: 1
id: "iss-2612192135268647"
slug: "ahoy-connect-s-weekly-limit-view"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "spendcap-1218 round-5 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Report an unreadable ledger as an error or leave the figure out, carry the week fields on the limit-only output or skip the read there, and word the screen line as will be refused, as commands/ahoy.md does."
---

ahoy connect's weekly-limit view (spendcap-1218) drops the spend ledger's read error, so a ledger with a malformed line, a second hard link or a level failing the home-scope check shows spent 0, where the ledger's own check refuses those states; the limit-only path reads the ledger and then discards the figure; and one screen line says a route is refused and in the same breath that it is not yet enforced.
