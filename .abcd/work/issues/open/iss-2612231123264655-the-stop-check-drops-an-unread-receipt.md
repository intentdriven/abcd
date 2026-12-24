---
schema_version: 1
id: "iss-2612231123264655"
slug: "the-stop-check-drops-an-unread-receipt"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of landbatch-1223f"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Say in the step that the preflight receipt could not be read, and where."
---

The stop check's owed reading drops the error of a preflight receipt that could not be read. hasReceipt in internal/core/autonomy/owedread.go returns no receipt for any error, and marks the reading cut short only when the check's deadline has passed, so a receipts folder that cannot be searched reads as no receipt. A branch that owes only its push is then told to run a preflight again, and nothing says why the receipt it already holds was not seen.
