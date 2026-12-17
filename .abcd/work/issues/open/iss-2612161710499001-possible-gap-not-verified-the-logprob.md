---
schema_version: 1
id: "iss-2612161710499001"
slug: "possible-gap-not-verified-the-logprob"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "itd-2612161234177016 planning round 3, class-vocabulary research"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decide/judge/logprob.go"
remedy: "Confirm the chat-completions logprob path against a live Jev call, or add a Decisions API adapter that returns native per-option probabilities, which also lifts the 24-option and 0-to-9 limits"
---

Possible gap, not verified: the logprob judge in internal/core/decide/judge/logprob.go asks a provider for a one-token chat completion with the top log-probabilities of its first token, and abcd's tests name OpenRouter's typesafe/jev model as such a target, yet the Jev documentation a research pass read on 2026-12-16 describes only its own Decisions and SystemOne endpoints. Whether the chat-completions path returns log-probabilities for that model is unconfirmed. A local-model lab kept outside this repository may already have confirmed the path; its result has to be filed here before it counts. The one-token reading also caps a choose question at 24 options and a score at 0 to 9.
