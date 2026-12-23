---
id: dcn-2612232243369337
slug: the-last-step-that-abcd-launch-ship
date: 2026-12-23
door: two-way
risk: low
reverse: "Change the text on the release branch, and review and test it again before the cut."
on_auto: true
---
2026-12-23 — The last step that `abcd launch ship` prints in a project that is not a plugin (iss-2612232243292255) is carried past the cut after v0.19.1. It names a workflow that tags the release where none does, or says that nothing publishes where the merge does. It is graded major, because a person acts on it and waits for a release that does not come. The text has been wrong since v0.11.1, but this cut is the first that such a project can make, so it becomes reachable now. It is carried because it was confirmed only while the cut was being tested, nothing is lost, and pushing the tag by hand completes the release. The pull request of the cut says so. The repair, in the next release, chooses the step from the workflows that are there and changes no gate.
