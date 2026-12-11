---
schema_version: 1
id: "iss-2612111112303523"
slug: "the-guard-s-implement-stop-store-write"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "removing a reviewer's stray empty folder"
origin: researcher-authored
production_mode: hand-written
remedy: "Anchor the stop-store rule to the stop store's resolved location under the account's home (as the person-only store rules resolve it), not to any folder named .abcd.noindex, and add a test where removing an empty .abcd.noindex folder under a temporary directory is allowed while removing the real stop file is still refused."
---

The guard's implement-stop-store-write rule refused rmdir /private/tmp/claude-501/.abcd.noindex, an empty folder a reviewer agent made by mistake under the host's temporary directory, as if removing it lifted a stop: the rule matches any path segment named .abcd.noindex rather than the account's own home store, so a stray folder of that name elsewhere cannot be removed by an agent and its refusal names the wrong act.
