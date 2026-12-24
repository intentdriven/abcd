---
schema_version: 1
id: "iss-2612230014555726"
slug: "each-time-a-sub-agent-ends-abcd-checks"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_subagent.go"
remedy: "In both hooks (surface/cli/hook_subagent.go and hook_session_end.go), take only the repository's identity: export deriveIdentity from the ahoy package, or read the root commit with gitutil.RootCommitContext as the prompt hook does. Keep a failed git apart from a repository with no root commit, so the retry added for iss-2610051434156079 still works. Nothing needs to be kept between runs."
---

Each time a sub-agent ends, abcd checks the repository's whole installation to learn one thing, which repository this is. The hook takes about 0.2 seconds and starts 17 git processes, and a session that sends out twenty agents pays it twenty times. The hook at the end of a session makes the same call. The cost is older than December 2026.
