---
schema_version: 1
id: "iss-2612222340054220"
slug: "in-a-repository-whose-git-object-names"
severity: "nitpick"
category: "inconsistency"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviews/docs.go"
remedy: "Use pinRe, which takes both widths, in place of receiptRe in reviews.go and docs.go and drop receiptRe; widen the pattern in scripts/check-reviews.sh to the one its template has; correct the package comment; add a 64-digit folder to the board and docs-owed tests."
---

In a repository whose git object names are SHA-256, abcd never says that a docs review is owed before a release. The check (reviews/docs.go) and the reviews board accept a receipt folder only when its name is 40 hex digits, while the release gate that refuses the cut accepts 40 or 64. scripts/check-reviews.sh has the same 40-only pattern, and the template abcd scaffolds from it already takes both, so the two copies have drifted. No forge that runs the release workflow hosts such a repository today.

## Further cases, added 2026-12-23

The cold-reading assembler has the same limit. It takes a commit name of 7 to 40 digits (targetRe in reading/assemble.go), so the full name in such a repository is refused, both as a target and as a preset's measured_at. A shorter form still works. Widen the pattern and both messages to 7 to 64, and test each with a 64-digit name. Found by the review of the commits of 7 to 20 December 2026.
