---
schema_version: 1
id: "iss-2612251829061766"
slug: "the-sweep-page-says-that-no-branch-is"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/sweep.md"
remedy: "Say on the page that the refusal of a whole half holds while branches are judged, and that time running out during the deletes keeps the branches not yet reached and leaves earlier deletes done."
resolution: "The sweep page now says that the refusal of a whole half holds while branches are judged, and that time running out during the deletes keeps the branches not yet reached and leaves earlier deletes done."
impact: fix
---

The sweep page says that no branch is deleted when the time of an automatic sweep runs out on the branches, which is true only while they are being judged. commands/sweep.md says the half at work is refused, shows no row and deletes nothing. Once judging is done and the deletes have started, sweepBranches and sweepRemote stop at the end of the time with the rows shown, the deletes already made standing and the rest kept, and they report that the run was stopped before every delete was made. A person who trusts the page does not look for branches that are already gone. This holds once the change that gives the merged judgement the time of the sweep is on main. Found by reading on 25 December 2026; no run has shown it.
