---
schema_version: 1
id: "iss-2612251928441854"
slug: "project-id-shown-in-four-outputs"
severity: "minor"
category: "bug"
source: "plan-review"
found_during: "writing the records of the settings screens"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect.go"
remedy: "Print one fixed word in place of the project id, keeping host and region, wherever the four outputs would show it: the address in abcd ahoy --providers and in abcd ahoy credential <name>, both forms of each, base_url in abcd ahoy connect --json, and the project and location abcd ahoy connect names when Vertex lacks the model. Keep provider and key names. Strip any id inside a name from JSON, from all output of a process that carries an agent-host marker or a stage marker, at a terminal or not, and from anything written elsewhere than the terminal the person types at. Add a test with an invented project id that fails if any of the four prints it."
---

A Vertex provider's address holds the Google Cloud project id, as /v1/projects/<project-id>/locations/<location>. abcd prints the address or the id in four outputs, so the id lands on a terminal, in a host session and in whatever logs either one.

The four outputs:

1. The provider listing of `abcd ahoy --providers`, as text and as JSON, which gives each provider's address.
2. `abcd ahoy credential <name>`, given no home, in its plain output and its JSON, where it describes what the credential unlocks.
3. The `base_url` field of `abcd ahoy connect --json`.
4. `abcd ahoy connect` on a block set up by project, when Vertex has no such model. The final refusal names project and location, and so does the request for another model that a terminal shows first.

One other place is not meant. While a person runs the setup of `abcd ahoy connect`, it keeps a list of the answers given, the project id among them. That list shows the person what they have just typed so that they can check it, and it stays as it is.

These outputs also print the names of a provider block and of its key. The person usually chose them; the guided setup of `abcd ahoy connect`, given no name, makes one from the server's host. A name is not a secret and stays visible here, and no host or address is masked: `abcd ahoy --providers` goes on showing them, less the project id. A project id that sits inside such a name is still masked in JSON and in whatever is read anywhere but the terminal the person types at. A terminal does not count as theirs when the process writing to it is marked as run by an agent host or as a stage of a run: the caller there is an agent or a stage, so the id is masked.

The person ruled on 25 December that `abcd ahoy connect` is to stay as it is today. The technical facilitator, on auto, takes that to mean its questions, its flags and what it does, and holds that masking an id in what it prints is allowed. The reading about the list of answers is theirs too.

Found by reading `runAhoyProviders` (internal/surface/cli/ahoy_connect.go), internal/surface/cli/ahoy_credential.go, `where` and its two callers (internal/surface/cli/ahoy_connect_flow.go), the `Unlocks` text and `ConnectResult` (internal/core/oracle/connect.go) and `BaseURL` (internal/adapter/vertexai/client.go). Nothing was run.
