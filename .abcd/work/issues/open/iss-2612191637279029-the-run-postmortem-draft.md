---
schema_version: 1
id: "iss-2612191637279029"
slug: "the-run-postmortem-draft"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2611221049176607-after-every-unattended-run-abcd-writes.md"
remedy: "At planning, put the scratch repository under abcd's home with alternates to the checkout and remove it after, check the bundle header against the recorded tip, name the as-stored runner and its limits, cap and redact before cutting and fail closed on a residual, read a landed lane's commits from its own recorded range whatever the merge method, and add the unit key to the loop's archive manifest."
---

The run postmortem draft itd-2611221049176607 carries minor gaps its fifth review round found, left for its planning after the round cap. The hand-back bundle is thin, made against the default branch, so unbundling it into a fresh scratch repository needs the checkout's objects as read-only alternates. The scratch repository's place is unstated; it belongs under abcd's home, owner-only, removed afterwards. At read time the bundle's header should be checked against the tip the run state recorded. The commit-text step should name the isolated as-stored git runner, take full ids from the run state, avoid signature display and fetching, and treat a head not held locally as absent. The raw git read needs its own cap, with redaction before the 256 KiB cut, and the step does not say what it does with a residual the redactor cannot mask. The base-to-pushed range holds only for a merge commit, not for a squash or rebase. Trimming to the last 50 units needs each archive entry tied to its unit, which the manifest does not carry today.
