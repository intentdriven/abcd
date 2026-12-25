---
schema_version: 1
id: "iss-2612232016389913"
slug: "much-of-what-pages-and-help-claim-about"
severity: "minor"
category: "drift"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint"
remedy: "Extend the existing check of command pages (internal/core/lint/commandpagefacts.go), which reads written-out calls, to the argument-hint line, to a flag named alone in prose and to JSON fields; then check that every setting key the code reads is named in the configuration chapter; then list, for a changed command, the sentences about writing, exit codes and refusals for its reviewer."
---

Much of what pages and help claim about the commands is first checked against the code at release, by the two release reviews. On the evening of 23 December 2026 their 52 findings came from six kinds of claim (counted): flags, JSON fields and argument hints named on a page; counted words in prose against the list in the code; sentences saying that a command writes nothing, exits with a given code or refuses only in given cases; a rule stated on the page and again in the help, with one corrected and not the other (three cases that evening); a setting the code reads, against the configuration chapter; and the list of exempted verbs against the tree of commands, with a flag that stands in the appendix and in no prose. One part is checked already: a flag or sub-command in a written-out call on a command page must exist in the command tree. No command prints the claims a change makes, with page and line, or leads from a claim to its code, so reviewers of pages search with `git grep` each time. iss-2612181426599758 asks that `abcd explain` be derived from the registries the code reads, with a drift test: that removes one copy that can drift and could be the source for some of these checks, and it does not reach the prose of pages, help or the brief. Any project that documents its commands has the same.

## Figures 2026-12-23, fifth round

On the fourth roll of that release both documentation gates found, while reading again for one changed message, a sentence of the launch chapter that had been untrue before; two full readings had passed over it.
