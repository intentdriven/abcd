---
schema_version: 1
id: "iss-2612301144060031"
slug: "a-live-session-is-called-ready-before"
severity: "major"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "session start turns its own share on, explaining and waiting for the one-time Serve approval where it is missing, loads the session link before it says ready, and, where the person manages Tailscale by hand, says plainly when the link does not load instead of saying ready"
deferred_after: v0.19.3
deferral_reason: "The product thinker asked for the first use of a live session to be recorded with nothing built yet; the fix belongs with itd-2612301143198696, still a draft. Until then, as far as seen: in that use a session, its invite link and a send as a pull request worked, with the printed Tailscale step run and Serve approved by hand."
---

A live session is called ready before anyone can reach it. abcd session start checks only that Tailscale names this computer, then prints that the session is ready, with its link, under a step that tells the person to run tailscale serve themselves (internal/surface/cli/session.go, session start). It does not ask whether Serve is approved for the tailnet and does not load the link. Reported from the first use and not confirmed here: with Serve not yet approved, the link just hangs. The Tailscale documentation, read on 30 December 2026 (https://tailscale.com/docs/features/tailscale-serve), says the serve command, not abcd, sends the person to a web consent page for whatever is not yet enabled. The product thinker has since asked that abcd manage the share: with Serve approved, session start turns it on itself and says in one line what it shared and who can reach it; without approval, it explains the one-time approval, shows the link, waits and carries on by itself; it turns off only its own share when the session ends.

With that, the addition asks further: after a crash or a closed terminal no share is left behind, or the next session start finds it and cleans it up; abcd never changes a share it did not make, and where one is in the way it says so and uses another port or stops; an option keeps today's behaviour for a person who manages Tailscale by hand; and a session is never published on the open internet. The same addition reverses the choice to print the step (decision 5 of adr-2610161400542916), recorded as the proposed adr-2612301145285541. The intent is itd-2612301143198696.

## Deferral 2026-12-30

Deferred past v0.19.3: The product thinker asked for the first use of a live session to be recorded with nothing built yet; the fix belongs with itd-2612301143198696, still a draft. Until then, as far as seen: in that use a session, its invite link and a send as a pull request worked, with the printed Tailscale step run and Serve approved by hand.
