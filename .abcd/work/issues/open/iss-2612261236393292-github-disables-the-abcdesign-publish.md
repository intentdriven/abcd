---
schema_version: 1
id: "iss-2612261236393292"
slug: "github-disables-the-abcdesign-publish"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "restoring abcdesign.app on 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "the publish workflow of intentdriven/abcdesign"
remedy: "Waits on the technical facilitator's ruling on whether a job in intentdriven/abcdesign may be given actions: write there. Proposed, not chosen: on every scheduled run, a job of its own with that right and nothing else switches the publish workflow back on (not proven to restart the 60-day count), and abcd's repository watches its state without writing"
decision_needed: "For the technical facilitator: should a job in intentdriven/abcdesign be given actions: write at all, a right over the whole repository that also allows dispatching and cancelling runs, disabling workflows and removing past runs and caches, so that it can switch the publish workflow back on?"
---

GitHub turned off the daily workflow in intentdriven/abcdesign that publishes abcdesign.app, once so far. The rule, from GitHub's documentation (https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows), is that a public repository with no activity for 60 days has its scheduled workflows disabled; what counts as activity is not said. The research note `notes/2026-10-14-partners-and-no-server-options-for-the-hosted-sites.md` had already recorded this limit. Here the last push was on 15 October and the last scheduled run on 14 December 2026, so the switch-off is inferred to date from then. Apart from the workflow there is just a licence and a README, so new commits are unlikely and it can be expected to happen again.

For as long as it stays off, the site receives no new abcd release, so a repair to the session page waits too: only this workflow fetches a release and deploys the page (spc-2610141709430146).

Someone re-enabled it manually on 26 December; GitHub's documentation does not say whether that restarts the 60 days. HTTPS had also been missing until then: re-entering the custom domain got GitHub to issue a certificate, and the site now enforces it.

## Proposed remedy

An agent wrote this proposal down, and nobody with the authority to decide has ruled on it. Whether to give the right it needs at all is an open question for the technical facilitator, stated in `decision_needed`.

The daily run would turn its own workflow back on through the enable-workflow endpoint (https://docs.github.com/en/rest/actions/workflows#enable-a-workflow). That call would sit in a separate job with actions: write and no other permission, no checkout and no third-party action, so build and deploy would keep only the rights they have now.

Switching one workflow on takes far less than `actions: write` gives. The right applies to the repository as a whole and cannot be narrowed to the publish workflow. Among other things, whoever holds a token with it may dispatch runs, stop them midway, switch workflows off, and remove past runs or stored caches. What would hold this risk in check is confining the right to the job described above, which would never check out the code and would use no action written by a third party. Whether that is check enough is part of the open question.

Alternatives the proposal sets aside:

- Keepalive commits, which need contents: write and pile machine commits into history.
- A trigger fired by abcd's releases, which requires a stored token with write access to the other repository and cannot start a disabled workflow.
- Going private, which escapes the documented rule but alters who can read the repository and may hinge on the organisation's plan.

Unproven: nothing in the documentation says that enabling an already active workflow resets the 60-day count. Only a longer quiet spell, survived with the workflow still active, will show it. The proposal therefore also has abcd's repository read the workflow's public state, changing nothing, and report if it is off.
