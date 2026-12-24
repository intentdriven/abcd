---
id: dcn-2612230938175620
slug: a-refused-intent-audit-verdict-has-moved
date: 2026-12-23
door: two-way
risk: low
reverse: "Revert the change that adds checkBeforeLedger in internal/core/intent/audit.go and auditUndo in internal/core/capture/auditundo.go."
files: ["internal/core/intent/audit.go", "internal/core/capture/auditundo.go"]
on_auto: true
---
2026-12-23 — A refused intent-audit verdict has moved nothing, except what another run's recorded verdict rests on: an issue its flag names, or one whose flag it cleared. The ingest composes and checks the whole Audit Notes block before it asks the issue ledger, and a write that fails after the ledger moved puts it back: resolved and declined issues return to open with their bytes and links, and a record the same ingest had just filed is withdrawn. Where another ingest has meanwhile recorded a flag naming that record, it stays, with what was declined for it, and an issue a pass resolved stays resolved once no flag names it. The record is written under the ledger lock and the intent lock, once an owed check's flag names an issue that still carries it, or a passing verdict's check has no open issue, and the ledger is asked again where not. Grounds: a passing verdict refused for a citation, a size or a degraded redactor had already resolved the issue the release's findings gate reads, so the gate passed while the audit was still owed. Withdrawing the filed record keeps a failed ingest from leaving anything behind. Where a carrier cannot be reopened the filed record stays, and the refusal says the ledger was not put back.
