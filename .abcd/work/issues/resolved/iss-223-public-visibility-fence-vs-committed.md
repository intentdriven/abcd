---
schema_version: 1
id: "iss-223"
slug: "public-visibility-fence-vs-committed"
severity: "minor"
category: "inconsistency"
source: "manual-test"
found_during: "manual-capture"
found_at: "internal/core/ahoy/gitignore.go"
related_issues: ["iss-169"]
details: "Second reproduction 2026-08-15 (later session): a fresh /abcd:ahoy install run reported the absent fence as required .gitignore drift and re-applied it on this repo; while present it gitignored /.abcd/ and silently hid seven uncommitted record files (two intent drafts, five ledger entries) from git status. Reverted again by hand. The fence actively fights the committed-record repo until the visibility table gains a committed-record mode."
related_intents: [itd-159]
deferred_after: "v0.11.1"
deferral_reason: "ruling owed to the product thinker (renewed by run A 2026-09-29 after the v0.10.0 grant lapsed at the v0.11.0 anchor): In the itd-159 planning interview: is the committed-record declaration a switch value or an exception to the public-visibility fence?"
remedy: "Waits on the itd-159 planning interview: if a switch value: the visibility table gains a committed-record value that suppresses the /.abcd/ and /memory/ fence; if an exception: a declared marker in the repo's .abcd/ exempts the fence under the public value; either way a test in internal/core/ahoy proves ahoy install on a committed-record repo writes no fence and reports no drift."
resolution: "Setup in a public repository where git tracks a record below .abcd/ writes the narrower block, with no line for all of .abcd/, and reports no drift for it. Where the block already holds that line, setup asks before replacing it, at a terminal only, naming the files git would stop ignoring; until a yes the line stays and no drift is reported. The answer the person gives is the declaration that the records are committed: there is no further visibility value. Declined of what the issue asked: a declaration of its own (a setting or a marker), since what git tracks already says it and a second statement could disagree with git; and lifting the /memory/ line, which public visibility keeps, since a record git tracks below .abcd/ says nothing about the root memory/ folder."
impact: fix
resolved_by:
  commit: "a88f514983"
---

the managed .gitignore visibility table has no mode for a public repo that commits its record: on abcd-cli (public, single-repo-curated-release, .abcd/** deliberately in-tree) ahoy install applied the public policy and fenced /.abcd/ and /memory/, contradicting the repo's own boundary that the record is present in every checkout. The visibility table needs a committed-record declaration (config or marker) that suppresses the fence

## Remedy grounds (2026-09-29)

Both forms stop the fence hiding uncommitted record files, which the 2026-08-15 reproduction showed. Rejected: dropping the fence for every public repo, which would publish the record of every public repo that does not mean to commit it.
