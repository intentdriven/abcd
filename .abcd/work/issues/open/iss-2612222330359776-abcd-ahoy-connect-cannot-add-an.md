---
schema_version: 1
id: "iss-2612222330359776"
slug: "abcd-ahoy-connect-cannot-add-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/connect.go"
remedy: "When the refusal names max_tokens, ask once more with max_completion_tokens 16. Only when that is refused too, ask with no output limit, bounded by the adapter's own time and size limits, since the call is paid for and some compatible servers know neither field; and let the refusal name the field and the way round. Accept max_completion_tokens as a setting in the adapter. Grounds: OpenAI's chat-completions reference, read on 22 December 2026, says to remove max_tokens and set max_completion_tokens for those models."
---

abcd ahoy connect cannot add an OpenAI-compatible provider whose first model refuses the max_tokens field. The setup proves a new block with one call that always sends max_tokens 16 (oracle/connect.go), and the adapter accepts no other name for the limit. OpenAI's API reference says its o-series and some other reasoning models reject max_tokens and take max_completion_tokens. The one second try drops only the stream-usage field, so it is refused again, no block is written and the typed key is not stored. The way round is to list another model first or write the block by hand, and the refusal names neither.
