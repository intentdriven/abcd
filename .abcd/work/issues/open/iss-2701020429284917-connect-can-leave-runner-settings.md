---
schema_version: 1
id: "iss-2701020429284917"
slug: "connect-can-leave-runner-settings"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the provider setup"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/runner_kinds.go"
remedy: "Have a writer of the provider configuration also make the runners' read of the file it is about to write, and refuse naming the runner setting and the ways on."
---

A provider setup can leave the runners' settings unreadable. A runner.claude or runner.codex model under the harness's own vendor is admitted while the machine has no provider block of that name. Connecting a provider under the vendor's name with a list that lacks the model succeeds, and every later read of the runners then refuses the file. The setup reads the provider configuration before it writes and does not make the runners' read.
