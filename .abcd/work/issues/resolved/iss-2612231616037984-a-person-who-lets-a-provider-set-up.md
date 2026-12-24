---
schema_version: 1
id: "iss-2612231616037984"
slug: "a-person-who-lets-a-provider-set-up"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/dispatch.go"
remedy: "For this one audit, treat every provider as a keyed one is treated today. `intent audit <itd-N>` and `--owed` exit 2 before anything is written, naming the reason and the way out, `--route intent-auditor=host-decides`. `spec close` keeps its warning path: the close stands and the review stays owed. Leave `intent consistency` as it is. The setup stops offering `audits`, `SetUses` still clears that provider's old intent-auditor route, and the end screen's example names another use. This changes decisions 10, 12 and 14 of itd-2609081951381895 and the first criterion of itd-2609301918174237, so record a decision and update the brief, the two command pages, the `--use` help and the generated reference together. Test first: a keyless stand-in returns a complete verdict; expect no call, exit 2, the audit still owed and an open major issue still open. The same for `--owed`. `spec close` warns without a call, and `UsesFor(false)` lacks `audits`."
resolution: "No provider is sent the audit of one intent, keyed or not: intent audit and its owed drain exit 2 before anything is written, naming the reason and the host route, spec close warns and leaves the audit owed, and the setup offers no provider the audits use. Audits a provider answered since v0.12.0 are not opened again and should be checked by hand; a passed one cannot yet be asked again (iss-2612231641567244)."
impact: fix
resolved_by:
  commit: "767007266f"
---

A person who lets a provider set up without a key do intent audits gets a verdict on shipped work from a model that never saw that work, from `abcd intent audit <itd-N>`, `abcd intent audit --owed` or `abcd spec close`. `dispatchAudit` sends only the auditor's prompt and the request file. That file says the host supplies the diff, but a provider call has no host and no tools. The ingest checks the form of the answer, not the cited files. Run once, against a stand-in server with answers written by the reviewer: a "not met" citing an invented file filed a major issue, and a "met" citing the same file closed that issue. The rest was read in the code. How often a real model invents evidence was not measured. The person chooses this use, and the connect setup offers it. abcd has sent these audits since v0.12.0 and offered the use since v0.19.0. A provider with a key is refused this audit already. `abcd intent consistency` is not affected, because it sends its texts.

## Grounds

- pursued: with no provider sent the audit, no verdict on shipped work can come from a model that never saw the delivery; shown wrong if any verb sends one intent's audit request to a provider
