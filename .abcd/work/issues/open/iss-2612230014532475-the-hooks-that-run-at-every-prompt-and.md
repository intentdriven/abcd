---
schema_version: 1
id: "iss-2612230014532475"
slug: "the-hooks-that-run-at-every-prompt-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Work out the root and the root commit once in each hook and pass them to the packages that need them, and list the worktrees once in owedReader. Do not keep them for the whole process, because the drive and the dashboard live for hours while worktrees come and go. Go on reading facilitator.mode from origin's committed settings, never from a kept copy an agent can write, and go on looking for unpushed branches when nothing is recorded as owed. The guard's list of hazards could be read with one git call instead of two, still from HEAD."
---

The hooks that run at every prompt and at the end of every turn start 16 and 18 git processes each, and take about 0.17 and 0.15 seconds with nothing to report. Much of that asks the same question again: the prompt hook asks git for the checkout's root six times and for the root commit twice, and the stop hook asks for the root four times and lists the worktrees twice. It is not noticed on a quiet machine. On a loaded one it uses up the time the prompt's status block has (iss-2611060835502818). The cost is older than December 2026. The guard makes its second git call at every tool call it judges, which is the most frequent hook of all, and leaving that call out changes no outcome. The status line, drawn every few seconds, asks for the root commit twice each time.

Added 23 December 2026: on an invented repository of 500,000 commits, asking once per hook also shortens the root-commit walks but does not bring the status block back (iss-2610142227520380).

Added 23 December 2026: `readPinOwed`, not in v0.19.1, adds git calls to each prompt where the checkout has an `origin` remote and `.abcd/.work.local/`; no result is kept between prompts. One where origin's default branch does not declare `publishes_plugin_archive`, whether or not it holds a catalogue. Where it does: six while the catalogue is current, five if it names no release, seven when later releases are dated but untagged, eight when a pin is owed. Counted in the code for git 2.44 or later, not run; an older git adds a settings read to each object read.

Added 24 December 2026: v0.19.2 adds up to eight more git processes to each prompt in a repository that publishes a plugin archive, about 45 ms here while a release's pin is owed; elsewhere it is one. `readPinOwed` (`internal/core/claim/pinowed.go`) starts one for each file and ref. Reading the four files in one batch, with their size limits kept, would save about 11 ms. More is saved by reading the changelog and the tags' kinds only when a tag newer than the catalogue's release exists.
