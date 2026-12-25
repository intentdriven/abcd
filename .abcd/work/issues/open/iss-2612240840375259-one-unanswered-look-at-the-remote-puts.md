---
schema_version: 1
id: "iss-2612240840375259"
slug: "one-unanswered-look-at-the-remote-puts"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/dogfood/dogfood.go"
remedy: "When the remote gives no answer (a timeout or no network), keep the last verified tip for up to 24 hours, only while that build is not older than the installed release, say so in a note, and look again after two minutes and then at the usual pace. A remote that answers and refuses, a branch that is gone and an answer naming another commit stay as strict as today; the builder tells these apart and records a decision, since this changes a written promise."
---

One unanswered look at the remote puts the hooks back on the installed release for up to 30 minutes. Where a checkout is listed for dogfooding, a background check asks the remote for the reviewed branch's tip. When `git ls-remote` fails, the check writes a new record that names no commit (`Build` in `internal/core/dogfood/dogfood.go`), so the hooks find no build and run the installed release, although the verified build of the last tip lies ready. The next look comes after 30 minutes, or when the remote-tracking branch moves. `Build` treats every such failure alike: a timeout, no network, a remote that refuses and a branch that is gone. Seen on 24 December 2026 at 07:01 and 07:16 UTC, after the remote had not answered from about 06:55.
