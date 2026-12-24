---
schema_version: 1
id: "iss-2612231458451843"
slug: "an-agent-that-runs-a-provider-step-under"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/reading.md"
remedy: "Add one sentence beside `--dispatch` in `commands/reading.md`, in the \"A step routed to a provider has already run\" paragraphs of `commands/intent.md` and `commands/launch.md`, at the provider route of `intent consistency`, and at `spec close`, which should also say that it can send the review: each request may take up to 30 minutes, so give the command that long, or run it in the background where the harness ends a command sooner; a command stopped early may still have been paid for. Change no limit. The stderr line before a send may also name the limit, from the adapter's constant. Test: a page test that requires the sentence at each of these places, failing today."
---

An agent that runs a provider step under its shell's short time limit can cut the call off and pay for it again. This reaches `abcd reading ingest --dispatch`, `intent audit`, `intent consistency`, `spec close` and `launch ship` when their agent is routed to a provider. Each adapter allows one request up to 30 minutes (`DefaultTotalTimeout`). Their pages say nothing about time, although `commands/build.md` and `commands/lab.md` do for long steps of their own, and `commands/intent.md` says only in its audit section, not where it describes `spec close`, that a close can send the review. A cut-off call returns no answer to keep; `intent consistency` keeps the chunks already answered, and a close stands with its review owed. The intent and launch agents go only to a provider without a key unless the person allows more, so there the loss is mostly time. Read in the pages and the code; no call was timed, no test was run, and whether a provider bills a cut call was not checked. A harness that moves a slow command to the background is not affected.

Added 24 December 2026, from a comparison of all the open records with each other: Since iss-2612231616037984 was fixed, no provider is sent the audit of one intent, from `intent audit` or `spec close`. Leave both out of the new sentence and its page test. Cover `reading ingest --dispatch`, `intent consistency` and `launch ship`. If iss-2612231709173794 has already withdrawn release notes from providers, leave `launch ship` out too. Test that each place that can still send carries the sentence.
