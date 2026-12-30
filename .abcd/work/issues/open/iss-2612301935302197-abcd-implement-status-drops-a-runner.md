---
schema_version: 1
id: "iss-2612301935302197"
slug: "abcd-implement-status-drops-a-runner"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Keep the load error in implement status, name the fault in one redacted line on stderr, say that the time shown comes from the bundled timeouts, and still render the runs. Test, seen failing first: with a configuration that does not load, status names the fault."
---

abcd implement status drops a runner configuration it cannot load without a word, and then shows times from the bundled timeouts. The command (`internal/surface/cli/build.go`) reads it as `statusRunners, _ := loop.LoadRunners(statusRoots)` to say from when a step gives a review out with Codex to the host. Where the configuration does not load, the error is discarded and that time is worked out as though no `roles.<role>.timeout` were set, so it can differ from the one the settings mean. `abcd implement step` reads the same configuration and refuses, naming the fault, so the person learns of it only there. On the default branch the status reads no runner configuration and shows no such time: the line comes with the Codex reviewer of itd-2612090324132384 (branch `codexstep2f-1230`). A later commit on that branch prints the notes of the configuration layers, and the load error still goes unsaid. Found by reading; no command was run against a broken configuration.
