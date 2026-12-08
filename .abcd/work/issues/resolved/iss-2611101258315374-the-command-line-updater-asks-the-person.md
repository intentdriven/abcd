---
schema_version: 1
id: "iss-2611101258315374"
slug: "the-command-line-updater-asks-the-person"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "person's own terminal, 10 Nov 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/update/update.go"
remedy: "Compare the installed binary with the resolved release before asking; when it is already current and verified, say so and exit 0 without a question. Ask only when a swap would happen."
resolution: "abcd update compares the installed binary with the resolved release before it asks: an already-current verified binary is reported up to date with exit 0 and no question, and the question, put only when a swap would happen, names both versions"
impact: fix
resolved_by:
  commit: "2518e927c1ec53ea72f8952af33a4ae3fdf283b8"
---

The command-line updater asks the person to confirm before it has checked whether there is anything to do. Run with the installed binary already at the latest release, it resolves the latest release, asks whether to proceed, and only after a yes reports that the binary is already current. The question is wasted: nothing would have changed either way.

## Grounds

- pursued: a bare update at a terminal with the binary at the latest release writes no [y/N] question and exits 0 saying up to date, and a newer release asks naming both versions; a question on an already-current binary, or one naming a single version, would show it wrong (TestUpdateAlreadyCurrentAsksNothing, TestUpdateNewerReleaseAsksNamingBothVersions, TestCheckDecidesBeforeAnythingIsDownloaded)
