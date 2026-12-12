---
id: dcn-2612100802429818
slug: a-provider-call-s-record-gains-an-api
date: 2026-12-10
door: two-way
risk: low
reverse: "Remove CallRecord.API and its assignment in callRecord; no reader depends on it yet."
files: ["internal/core/oracle/call.go"]
on_auto: true
---
2026-12-10 — A provider call's record gains an api member naming the block's kind, set only for a kind other than openai (omitempty), so a record of a block without an api member stays byte for byte as before (criterion 9); this is the provider kind itd-2612081243126597's typed link says judgement receipts gain (the step-4 plan's open question 7).
