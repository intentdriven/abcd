---
schema_version: 1
id: "iss-2612230003071260"
slug: "when-a-llama-server-will-not-give-its"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/tokens.go"
remedy: "Keep the status the metrics page gave. When it was 401 or 403 and the status page does not answer 200, say that the metrics page wants a key and that abcd sends none there. When neither page is served, say so without naming a product, after checking the wording against dcn-2612170856193255. Test each of the three cases."
---

When a llama-server will not give its speed, abcd names the wrong reason. If the server wants a key on its metrics page, or was started without that page, abcd goes on to ask for oMLX's status page and then reports that oMLX's status page is missing, or that oMLX wants a key. A person following that advice looks in the wrong place. The earlier message, that the server tells its speed only with a key, was removed in 17d758b68a. Not sending the key to the metrics page is a decision (dcn-2612161820255565) and is not in question. iss-2612170857556368 asks for the speed of more servers to be read, so build the two together.
