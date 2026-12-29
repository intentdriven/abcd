---
id: dcn-2612231326202997
slug: the-merge-gate-starts-to-count-only
date: 2026-12-23
reverse: "remove the marker check once no supported release lacks the hook"
run: run-2612231305457517
agent: 97b817e9-53d9-4484-89ca-2c50edbac4ee
intent: itd-2612231258056955
on_auto: true
---
2026-12-23 — The merge gate starts to count only traced reviews once the installed plugin's session-start hook has written its marker in the review-run store; until then it judges as before and says why. Decided by the technical facilitator on auto after the plan reviews of 23 Dec 2026 of itd-2612231258056955. Grounds: the hooks of an earlier release keep no record of a reviewer, so counting at once would stop every landing on auto, the release's own included.
