---
schema_version: 1
id: "iss-2612231617587361"
slug: "a-person-whose-cold-reading-or-review-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/openaiapi/client.go"
remedy: "Move the list of length finish reasons to `internal/adapter/modelapi` and let the runner read it there. When the contract fails for one of them, both adapters return a typed error saying the service cut the answer at its length limit, with the reason and the token count. The dispatch code, which knows the agent, names `agents.<agent>.settings.max_tokens` and its file. Test first, per adapter: half a JSON document ending for length names the cut; with `stop` the words stay. A whole answer that ended for length is still accepted."
---

A person whose cold reading or review is cut at the service's length limit is told only that the answer is not one JSON document, and may wait or pay for the same cut again, for example with `abcd reading ingest --dispatch`. `admit`, in both the OpenAI-compatible and the Vertex adapter, holds the finish reason and returns the contract error without it. abcd sends `max_tokens` only where a routing row or `--route` sets it, so otherwise the server's own limit applies. With the default of 512 tokens read in the source of mlx_lm.server 0.31.3, longer answers end this way. This was read in the code and no test was run. A cut answer is never used as a whole one. The runner for agent programs already names this cause (related: iss-2612160134088532).

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612222330359776 adds max_completion_tokens for models that refuse max_tokens. Let the message name the limit field the call was sent with. With none set, for an OpenAI-compatible provider name both fields and say that some models take only max_completion_tokens; for Vertex name max_tokens. Test a cut answer with each field set and with none.
