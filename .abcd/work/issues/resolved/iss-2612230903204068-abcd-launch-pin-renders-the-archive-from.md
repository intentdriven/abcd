---
schema_version: 1
id: "iss-2612230903204068"
slug: "abcd-launch-pin-renders-the-archive-from"
severity: "minor"
category: "security"
source: "review-followup"
found_during: "review of the owed catalogue pin line"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/pin.go"
remedy: "Refuse, before anything is rendered, fetched or written, a tag whose commit HEAD of the checkout does not reach, telling apart a commit not reached from a git failure and from a shallow checkout."
resolution: "abcd launch pin now refuses, before anything is rendered, fetched or written, a release tag whose commit is not on the first-parent line of the checkout's HEAD, or that is stored only under another name, and says what to do; a shallow checkout and a git failure are refused apart. Which branch is checked out is not judged, and a pull request's inner commits are off that line only where pull requests land as merge commits: landed by rebase or fast-forward, each of them is on it and passes."
impact: fix
---

abcd launch pin renders the archive from the tree a release's tag names and never asks whether that tag is part of the reviewed history, so a tag put on a commit no review passed, with a published release serving the archive that tree renders, is pinned in the plugin catalogue.
