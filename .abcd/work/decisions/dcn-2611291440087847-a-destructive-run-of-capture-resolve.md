---
id: dcn-2611291440087847
slug: a-destructive-run-of-capture-resolve
date: 2026-11-29
---
2026-11-29 — A destructive run of capture resolve, capture wontfix, spec close, history discard or embargo triage stands on a receipt its dry run wrote within the last 30 minutes (iss-2611281623098395 step 1). Grounds: long enough to read a preview, run checks and come back to it in one sitting, short enough that a preview from an earlier task never admits a later run; the receipt is also keyed on the state, so the bound guards only against a preview going stale in the reader's mind, not against the tree moving. Reverse: change receipt.Bound and receipt.BoundText in internal/core/dryrun/receipt, which the refusal text, the flag help and the docs all name.
