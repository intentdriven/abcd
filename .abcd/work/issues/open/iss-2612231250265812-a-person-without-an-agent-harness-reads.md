---
schema_version: 1
id: "iss-2612231250265812"
slug: "a-person-without-an-agent-harness-reads"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Change the harness line under Requirements in README.md to \"The plugin route, setting a repository up (`abcd ahoy install`), and the verbs that hand their work to a model.\" Change the later sentence to say that the other commands run in any repository without one. No code change: the stop stays. Test, failing first: a new TestReadmeSaysSetupNeedsAHarness in internal/core/site fails while that requirements line does not name `abcd ahoy install`."
---

A person without an agent harness reads in the README that only the plugin route and the verbs that hand work to a model need one. They install the command-line app, and `abcd ahoy install` stops before its first question. It stops when the account has neither the harness's folder nor its command (setupBasicsStop in internal/core/ahoy/setup_basics.go). The stop is a recorded decision (itd-2610240823055889), so the README is wrong: its requirements line says "and nothing else", and setting a repository up hands no work to a model. The message is plain, nothing is written and nothing is lost. Read in the code, not run. Older than the reviewed commits.
