---
schema_version: 1
id: "iss-2612240125252367"
slug: "after-a-local-live-session-its-tailscale"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "In both commands, print the command that turns the share off beside the one that turns it on, and again when the relay stops, with one sentence: until then, the next program on this port is shared too. Say the same in the `--json` answer, on the command page and in the how-to. Do not run it for the person: it could end a share of their own at that address. Test the printed lines and the JSON answer."
---

After a local live session its Tailscale share stays on, and the command that asked for it does not say how to end it. `abcd session start` prints `tailscale serve --bg` with the session's port as its first step, and says that Tailscale keeps this until you turn it off. It does not print the command that turns it off, and says nothing when the session is stopped (`internal/surface/cli/session.go`, lines 311 and 317). `abcd session serve` names the same step and does not say that it stays (line 467). So whatever you start on that port later, a web project for example, can be reached at your computer's tailnet address too. The how-to names the command, `tailscale serve --https=443 off`; the printed lines and the command page do not. Read in the code; Tailscale itself was not tried. Present since v0.16.0.
