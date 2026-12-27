---
schema_version: 1
id: "iss-2612241043310887"
slug: "a-review-by-a-thinking-model-has-a-wait"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/vertexai/client.go"
remedy: "Let `abcd land review` take the wait for the first byte, as a flag or from the provider's block in the person's own settings, inside the bound of the whole call, and say in the refusal at the limit how to raise it. Test, failing first: a stand-in provider that answers after the default limit is read when the wait is raised."
resolution: "A run may now choose how long an answer has to start (--first-byte-wait, 10 minutes unless set, never past the 30 any call gets). Timing out names the option, and a request that went out unanswered is noted in the local tier."
impact: additive
---

A review by a thinking model has a wait for its first byte that nothing moves. `abcd land review` gives a provider five minutes to send the first byte (`DefaultFirstByteTimeout` in `internal/adapter/vertexai/client.go`, the same in `openaiapi`), and neither a flag nor a setting changes it. On 24 December 2026 a review by a Vertex model was abandoned at that limit and nothing was kept, although the provider may bill what the model had thought until then. Two later reviews answered after about 4 and 4.6 minutes, with 26,677 and 28,189 thinking tokens, so the limit leaves little room; whether the first call was merely slow or hung is not known.
