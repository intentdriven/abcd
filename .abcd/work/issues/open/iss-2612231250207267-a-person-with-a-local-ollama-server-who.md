---
schema_version: 1
id: "iss-2612231250207267"
slug: "a-person-with-a-local-ollama-server-who"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_wizard.go"
remedy: "Where the address is on this computer, end the empty-paste refusal with \"if this server takes no key, run abcd ahoy connect --home none\", and show the same words in grey under the question about where the key should live. Keep the rows as they are: a row of its own, \"It takes no key\", would change the approved mock, so it is the product thinker's choice. Test, failing first: a new TestConnectLocalAddressNamesHomeNone in internal/surface/cli picks the Ollama address and checks that the question and the empty-paste refusal both name --home none."
---

A person with a local Ollama server who picks it in `abcd ahoy connect` is not told how to set it up without a key. The setup offers Ollama as an address, then asks where the key should live and has no row for no key (internal/surface/cli/ahoy_connect_wizard.go). An empty paste ends the run with advice to paste a key, with an OpenRouter command as the example. A made-up word gets through, and the provider then counts as having a key: intent audits and release notes are not offered, and a weekly spending limit is asked for a server that costs nothing. `abcd ahoy connect --home none` works, but the setup's screens never name it. Leaving the row out follows the approved mock, and the guided setup does ask whether the service takes a key. Read in the code, not run. From 11 December 2026, so within the reviewed commits.
