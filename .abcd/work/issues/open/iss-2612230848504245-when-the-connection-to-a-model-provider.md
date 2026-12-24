---
schema_version: 1
id: "iss-2612230848504245"
slug: "when-the-connection-to-a-model-provider"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/modelapi/wire.go"
remedy: "In CallError's last branch, say the connection failed in the middle of the answer when the answer has begun. Otherwise say the request was sent only where that is known, for example from an httptrace WroteRequest hook, because a TLS or certificate failure also reaches this branch with nothing sent. Test: a server that sends part of a streamed answer and drops, and one that reads the request and drops; neither error may say could not reach."
---

When the connection to a model provider fails after the brief was sent, abcd reports that it could not reach the host. The person may conclude that nothing was sent and run the call again, although the first answer may be billed. CallError (wire.go) has no case for a connection that breaks in the middle of an answer, or before the first answer byte, with no time limit fired, so the error falls through to ReachFailure. It needs a network failure during a call. The error text still carries the transport's own fault, such as an unexpected EOF, and the typed errors are right, so only the wording is wrong. An answer that breaks after its last content and before the end marker is also discarded; that is defensible, since usage may still be to come, and is not part of this fault. It was read in the code and not run.

Added 24 December 2026: one branch earlier, a time-out is worded wrongly too. Go ends a stalled TLS handshake after 10 seconds. No limit of the call has fired, yet `CallError` reports no answer within the call's total limit, 30 minutes by default. Keep that sentence for a context error; report other time-outs in the transport's words. Test, seen failing first: a server that never answers the handshake.
