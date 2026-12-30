---
schema_version: 1
id: "iss-2612240125252367"
slug: "after-a-local-live-session-its-tailscale"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "Where abcd manages the share (itd-2612301143198696, adr-2612301145285541), turn off the share it made, and only that one, when the session ends, and say so. Wherever the person runs the step themselves (the by-hand option and session serve), print the command that turns the share off beside the one that turns it on, and again when the relay stops, with one sentence: until then, the next program on this port is shared too. Say the same in the --json answer, on the command page and in the how-to, and test the printed lines and the JSON answer."
---

After a local live session its Tailscale share stays on, and the command that asked for it does not say how to end it. `abcd session start` prints `tailscale serve --bg` with the session's port as its first step, and says that Tailscale keeps this until you turn it off. It does not print the command that turns it off, and says nothing when the session is stopped (`internal/surface/cli/session.go`, lines 311 and 317). `abcd session serve` names the same step and does not say that it stays (line 467). So whatever you start on that port later, a web project for example, can be reached at your computer's tailnet address too. The how-to names the command, `tailscale serve --https=443 off`; the printed lines and the command page do not. Read in the code; Tailscale itself was not tried. Present since v0.16.0.

## Evidence 30 December 2026

The first use of a live session on v0.19.3 asked for more than the turn-off line: that abcd turns the share on and off itself, changes only a share it made, and keeps an option for doing it by hand. The product thinker ruled for that the same day (adr-2612301145285541, proposed; itd-2612301143198696, a draft). The remedy above replaces the earlier advice not to run the step for the person: its concern, ending a share of the person's own, is now a requirement that abcd changes only its own. Nothing is built.
