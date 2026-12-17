---
schema_version: 1
id: "iss-2612170857556368"
slug: "a-local-model-s-speed-is-read-from-one"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "experiment screens tried by the product thinker"
origin: researcher-authored
production_mode: hand-written
found_at: "the experiment's machine-load recorder, the tokens-per-second reading (not yet on main)"
remedy: "Detect the server behind each local route by asking its identity pages (oMLX /health and /api/status, LM Studio's model listing, Ollama /api/version, llama-server /props) and read its speed through a table of server kinds kept as JSON: for each kind, how to recognise it, the speed page, the field names, whether the counts are totals or an average to be turned back into totals, and whether the route's key is needed. abcd ships the table and a person's file under ~/.abcd.noindex may add a server or a newer version without a release; a server no entry knows reads as not available, naming the server and that the table lacks it."
---

A local model's speed is read from one server's page only: abcd asks GET /metrics, which is llama-server's, so oMLX (0.8.6rc2, verified 17 Dec: /metrics 404, while /api/status with the server's key carries total_completion_tokens and avg_generation_tps) and others such as LM Studio and Ollama give no figure. The product thinker asked that abcd find out by itself, on macOS and Linux, which local server answers at a route and read its speed from the right place, and that the places be kept in a form that grows as more servers are learnt, since not all can be covered at once.
