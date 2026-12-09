---
schema_version: 1
id: "iss-2612081237070593"
slug: "abcd-ahoy-connect-given-a-key-reports-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "In openaiapi fetchList, word a 401 or 403 by whether the client holds a key: with none, keep the needs-a-key reason; with one, say the service refused the key given and name the usual causes (not enabled for this API, restricted by API or by caller). Test both branches with an httptest server answering 403."
resolution: "A 401 or 403 to a model list asked with a key now says the service refused the key given and names the usual causes; a keyless list keeps the needs-a-key reason."
impact: fix
---

abcd ahoy connect, given a key, reports a 401 or 403 from the provider's model list as the service listing its models only for a key. The key was sent as the bearer token (openaiapi fetchList sets it when the client holds one, and pickModel passes the pasted key), so the provider refused that key; the message points the person away from the real cause (a key not enabled for that API, or restricted) and toward a key they already gave. Seen 2026-12-08 connecting Google's OpenAI-compatible endpoint with --home keychain: HTTP 403 and the needs-a-key wording.
