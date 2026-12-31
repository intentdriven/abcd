---
schema_version: 1
id: "iss-2612281625237005"
slug: "a-cut-does-not-name-changes-no-record"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/emit.go"
remedy: "Have launch --dry-run and launch ship list, as a report that refuses nothing, each first-parent change since the base tag that touches shipped files (tests alone apart) and moves no record into a finished folder, by short commit id and subject"
---

A cut does not name the changes since the last tag that no record announces, so a change without a record leaves no trace in the changelog. The changelog of v0.19.3 has no line for commit 6b4ac608a7 (in pull request 2251), which moved no issue or intent into a finished folder. Neither the preview nor launch ship lists such changes: the cut is read from the record folders alone (internal/core/release/emit.go). Between v0.19.2 and v0.19.3, 9 of 53 merged pull requests changed code, command pages or the plugin and moved no record into resolved, wontfix, shipped or superseded. A list by commit would be far longer (104 of the fix, feat and perf commits carry no Resolves, Delivers or Refs line), so the pull request, a first-parent merge or a single first-parent commit, is the unit to name.

Added 31 December 2026: three more merges since v0.19.3 change shipped behaviour and finish no record, and the 0.19.4 changelog has no line for them. Pull requests 2279 and 2285 make `abcd land review` refuse more texts, encoded ones among them, and pull request 2276 adds write protection to gated test runs and the `--unprotected` flag, for repositories that ask for it.
