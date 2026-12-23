---
schema_version: 1
id: "iss-2612222330332256"
slug: "a-short-api-key-is-cut-out-of-ordinary"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/modelapi/scrub.go"
remedy: "Give the direct-call scrubber the runner's rule: below eight characters scrub nothing for a block on this machine, and refuse a shorter key for any other address when the block is opened, with the credential's name and never its value. Keep the floor in one shared constant so the two paths cannot drift."
---

A short API key is cut out of ordinary words in a model's answer. The direct-call path replaces every occurrence of the key's text in the answer, the reported model and the error (modelapi/scrub.go, keyForms) and refuses only an empty key. A local server is often given a placeholder such as test or local as its key, and then an answer that says the tests cover the latest change is recorded with both words broken, and judged by its contract in that form. The runner already leaves a key under eight characters alone for this reason (dcn-2612161057230220), but that rule covers matrix cells only.
