---
schema_version: 1
id: "iss-2612240110417845"
slug: "two-commits-that-only-add-records-can"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/preflight-receipt.sh"
remedy: "Let the push receipt of a head whose only changes since a receipted head lie under `.abcd/work/`, in files no test names, be minted after the record gates alone; and decide whether a test file belongs in what the release gates read. A test adds a record commit on a receipted head with code changes and mints without the test stages."
---

Two commits that only add records can cost a whole new local run before a release can be pushed. On 23 December 2026 two such commits on a finished release branch moved its head, and the full preflight ran again: about an hour (measured), most of it replaying results already held (reported), beside other work. The push receipt is a file named by the commit id (`scripts/preflight-receipt.sh`), and the shorter records-only rule judges the whole range against the default branch (`scripts/records-only.sh`), so a branch that also changes code never takes it. Apart from the push receipt, the release's receipts check counts a test file as something both gate reviewers read (`gateReads` in `internal/core/lint/receiptcarry.go`). iss-2611040337082034 is about review receipts bound to one head. Any project with these receipts has the same.

## Note, 25 December 2026

25 December brought four more branches that changed records alone and still ran every test stage, because tests name a file they change; iss-2611011344205894 lists the cases. One rule would serve there as well: where a test names a changed record, do what a records-only run does and run the naming tests beside it, instead of every stage.
