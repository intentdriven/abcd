---
schema_version: 1
id: "iss-2612311745047850"
slug: "one-reduced-coverage-message-is-dropped"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/list.go"
remedy: "Reword that message so it holds the word the filter looks for, and add a test that every reduced-coverage message of the list passes the filter. Test: the lab store message passes `protection`."
---

One message saying the write proof covers less than usual is dropped by the filter that is meant to keep every such line. cmd/precheck-audits keeps a gate's line only when it holds the word protect, and its comment says none is dropped. The message list.go writes when the lab store cannot be listed whole says the proof does not try every record of an approved run, without that word. The whole run beside the audits prints it, so it is still seen there.
