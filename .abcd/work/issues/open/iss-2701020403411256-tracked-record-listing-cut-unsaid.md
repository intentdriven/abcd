---
schema_version: 1
id: "iss-2701020403411256"
slug: "tracked-record-listing-cut-unsaid"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Switch this call to the bounded reader that untrackedFiles relies on (gitutil.RunCappedBytesContext), which returns an error for an overlong answer. The plan then falls back to the declared ignore lines, the same result as when git cannot be consulted at all."
---

Setup reads the files git tracks below .abcd/ with a reader that cuts a long answer without saying so. effectiveVisibilityEntries (internal/core/ahoy/gitignore.go) calls gitutil.RunLimited with a 16 MiB bound; where the names before the first record pass that bound, no record is seen and the ignore block is planned as if git tracked none, so new records would be hidden from git status. It takes some hundreds of thousands of tracked files, a size not known to exist. Other listings in the same part already use a reader that reports the cut.
