---
schema_version: 1
id: "iss-2612022151029279"
slug: "dependency-bumps-cannot-merge-on-their"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/dependency-reauthor.yml"
remedy: "list the unset re-author App and its two secrets as a gap in abcd ahoy, with the exact creation steps, and post the workflow's refusal reason as one comment on the bump's pull request"
resolution: "The attribution gate now admits the declared dependency bot as the author of an in-bound bump, so a bump merges as the bot wrote it with no App, secret or re-author step for a person to set up; the re-author route whose missing App this records retired (adr-2612162248157957)."
impact: fix
resolved_by:
  commit: "e5606bd14c"
---

Dependency bumps cannot merge on their own: the attribution gate refuses a bot author, and the re-author workflow refuses every bump because the GitHub App it signs with was never created and its two Dependabot secrets (DEPENDENCY_REAUTHOR_APP_ID, DEPENDENCY_REAUTHOR_APP_KEY) are unset. Nothing told the person: three bumps sat for two days failing two checks, and the person asked for them to be auto-merged without knowing a setup step of theirs was missing. The fix is to name the missing App as a gap where the person looks (abcd ahoy and the update news offer), with the steps to create it and set both secrets, and to have the workflow's refusal say the same on the pull request.

## Grounds

- pursued: an in-bound dependabot bump passes the attribution gate as authored; a red attribution check on one that only modifies declared files would show it wrong
