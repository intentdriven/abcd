---
schema_version: 1
id: "iss-2612231851206277"
slug: "from-between-about-may-and-september"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/mentions.go"
remedy: "Stream git with `gitutil.EachAsStoredContext`, judge each commit as it ends, and keep only the evidence rows and the commit count. Keep two things: a commit starts only at a sha that `rev-list` named, so a message cannot invent one; a commit past its own limit refuses the run by sha, never skipped or cut. A line at the line limit counts as too long. `walkedShas` must read history as stored too, or a graft or replace ref gives different sets. Tests, failing first, limit lowered: many small commits past it are listed whole; one oversized commit refuses; a replace ref gives both reads the same commits. The forged-mark test passes."
---

In this repository, from between about May and September 2027, `abcd capture mentions` will refuse every run, so a person loses its list of open issues that commits have named. `walkMentionCommits` holds the log of all non-merge commits, with messages and file names, under `mentionsLogCap`, 32 MiB (33.55 MB), and gathers every commit before any is judged. Here the log was 15.87 MB for 15,391 commits on 23 December; any other repository meets the limit at its own pace. History only grows, and `--ref` takes one commit, not a range, so the run cannot be narrowed to recent commits. The message prints git's raw format string and offers no next step. No gate, hook or writer calls the command. The size was measured and the dates calculated; the refusal was read in the code, and no test was run.
