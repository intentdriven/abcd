---
schema_version: 1
id: "iss-2612240353431064"
slug: "a-consistency-pass-sent-to-a-provider-in"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/intent_consistency.go"
remedy: "On a provider route only, ask `refuseSharedMainCheckout` before the send. Keep the single answer as a chunk's is kept, name the file when the ingest refuses, and let the next run use it if it validates, so a corrected file costs no second call. Remove it after a successful ingest, as chunk answers are. Tests, failing first, with the stand-in provider: an agent's session in a main checkout makes no call; an answer with an unknown field is kept, and once corrected is ingested without a second call."
---

A consistency pass sent to a provider in one request loses its answer when the ingest refuses it. A person has routed the intent-auditor to a provider, and the corpus fits in one request. `abcd intent consistency` sends it, waits, and only then ingests the answer. If the ingest refuses, the answer is gone: it was held in memory, no file has it and the message does not show it. The next run sends everything again. Two ordinary causes: the model added a field abcd does not know, or an agent runs the command in the main checkout. There the ingest always refuses (exit 3), which the command could have known before it sent. When the corpus is split into chunks, each answer is kept and used again. The loss is mostly time, since a provider with a key gets this step only if the person allows it; then it is money too. Read in the code; nothing was sent. Since v0.12.0.
