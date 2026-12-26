---
schema_version: 1
id: "iss-2612251411081218"
slug: "a-ruling-passed-on-by-another-session"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-second round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decisions"
remedy: "When `abcd decide` records a ruling, note which session the person answered in and at what minute. Keep that note out of the committed record, in a place below `~/.abcd.noindex/`, keyed by the root commit's id, so that all of the account's worktrees see it. A new read, run on the same computer, puts the person's answer next to the decision. Only their own typing or choice is shown; if what stands at that minute came from the host or another agent, the read refuses and says which. Seeing the answer proves something but permits nothing. Tests: after the recording worktree is removed, another worktree still reads the source; a message passed on by an agent at that minute is refused; where the transcript is elsewhere, the read says so."
---

Word of a ruling often comes through another session, and the receiving one has no way to check it. It may not treat such a report as the person's consent, so it has to search the first session's transcript by hand or drop the act.

Two sessions searched in this way on 25 December 2026, four searches in all, each with a script made up for the occasion; one script searched for words the answer did not use and found nothing (reported, as is a cost of some 5 minutes over two rulings, estimated). In each case the ruling turned out to be what had been relayed. Any set-up with several sessions serving one person meets this.

Its neighbour is iss-2612251306520272: a decision should say who made it, and abcd should confirm the answer in the transcript before releasing a hold. Both would draw on one store. The committed record states who ruled; this issue's part is where the answer can be found, and that stays on this computer.

## Note, 25 December 2026, twenty-third round

What the person was shown can matter as much as where they answered. A plan recorded their agreement to seven criteria, while they had been shown a summary of seven points and not the criteria. A session took the record at its word, told another, and a decision was built on it and then withdrawn (about half an hour for two sessions, estimated). For the same reason a later rewrite can change wording a person did confirm without anyone seeing it, since the record marks no sentence as confirmed. Asked for: the line that records an agreement says which of two things the person was shown, the full text itself or only a summary of it, and for a text keeps its digest. Test, failing first: a change of the text after the agreement is reported.
