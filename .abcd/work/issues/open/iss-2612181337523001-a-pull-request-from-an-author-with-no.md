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

## The same gap for every change, noted 2027-01-01

It is not only an outside author's change. CI runs no Mac test on any pull request or merge-queue entry: the Mac suite runs nightly, by hand and, where needed, for a release (the CI paragraphs of AGENTS.md; the product thinker ruled it, dcn-2611042202509334). What stands in before a merge is the full run on the author's own computer. That covers macOS only where the computer is a Mac and the hook that asks for the run's receipt is installed, and CI cannot see it. So a fault that only a Mac shows can be met after the merge, in the nightly run or when a release is cut. The remedy above reaches outside authors alone. A check of every change pushed to the project's own branches, on a machine its owner controls, is planned in itd-2611011325430933, without holding any merge.
