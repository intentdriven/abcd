---
schema_version: 1
id: "iss-2612111654587344"
slug: "ahoy-connect-ends-a-successful-setup"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "abcd ahoy connect, the success output"
remedy: "End with one short line saying what the provider can now be used for and one Run line naming the config key to set, in the CLI output style; put the routing detail behind --json and the command page. Grounds: the person read the paragraph as error messages on 11 Dec."
resolution: "a setup ends on a short screen: ready, the model that answered and how fast, one line per use, and the --use command that changes them; the routing detail stays in --json"
impact: additive
resolved_by:
  commit: "7dccde5f90"
---

ahoy connect ends a successful setup with a paragraph of routing advice (oracle.roles, oracle.judgements, ruling DR5, oracle.bundled_context_providers) that reads like an error and names internals the person cannot act on.
