---
schema_version: 1
id: "iss-2612181337523001"
slug: "a-pull-request-from-an-author-with-no"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "review of the outside assessment's issues, 2026-12-18"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Run the macOS suite on a pull request whose author holds no collaborator role of triage or above, read through the API as external-review.yml reads it (never author_association), on the pull_request event only and never in the merge queue, with check-macos reporting for maintainers' pull requests as it does today."
---

A pull request from an author with no collaborator role gets no macOS run before it merges. The macos-suite job in ci.yml skips every pull request and merge-queue entry because the local preflight receipt stands in for it, but the hook that checks that receipt is opt-in per clone, an outside contributor is not asked to run the preflight, and CI cannot see a receipt in any case. A macOS-only break from an outside contributor therefore reaches the default branch untested and shows first in the nightly run.
