---
id: adr-2612231300046742
slug: only-a-traced-review-lets-a-change-merge
status: proposed
date: 2026-12-23
supersedes: null
superseded_by: null
related_intents: [itd-2612231258056955, itd-2610150602547271, itd-2612161234177016, itd-2610161621364075]
related_rfcs: []
related_adrs: [adr-2612181424594452, adr-2612161234535631, adr-56, adr-42]
---

# ADR-2612231300046742: Only a traced review lets a change merge with nobody present

## Context

With the facilitator on auto, a receipt naming two passing reviews of a commit is what lets its change merge with nobody present. The receipt records no reviewer, and abcd builds it from files it cannot tie to one: a lab of 23 Dec 2026 saw a passing pair accepted with no reviewer behind it (`.abcd/development/research/notes/2026-12-23-traced-reviews-and-cited-records.md`). adr-2612181424594452 (proposed) would let only abcd's review roles give the verdict the landing gates read, and names no way for a gate to tell. adr-2612161234535631 (proposed) would settle which instructions a reviewer reads in the lanes abcd launches, and leaves a reviewer a session dispatches to detection. adr-56 and brief invariant 16 already bind a receipt to state no more than was examined; what they leave open is which reviews a gate may act on.

## Decision

We will let a change merge on auto only when at least two of its passing reviews are traced and no review of that commit fails, neither one abcd's own loop had made and taken in, which abcd keeps for the commit where every checkout on the computer reads it, nor one in a receipt the gate reads, and a review is traced in one of two ways: abcd started the reviewer itself, or the coding host reported that one of abcd's own reviewer roles, under its plugin-qualified name, ran and gave that verdict on that commit. A review by a role whose installed instructions abcd finds to differ from the ones it shipped at that version does not count; where it has nothing to compare them with, the review counts and says so. A reviewer started through a runner, which is handed no role file, counts and is recorded as such. A review that is not traced is recorded as not traced, and abcd arms nothing on it: the change lands once the missing review is recorded, or when a person merges it on the forge's page. This changes the auto row of the gate's table (itd-2610150602547271) and adds no approval path to it. abcd calls a host's report a report, never proof.

## Alternatives Considered

- **Count only reviews abcd started itself.** Stronger, and the direction reviews are moving (dcn-2612170910000611). Rejected for now: the verb that would start them is not built, so every change reviewed from a session would wait for a person. When it is built and sessions are steered to it, the question goes back to the product thinker.
- **Refuse to record an untraced review.** Rejected: it hides what happened and leaves no record to act on.
- **Hash every agent file against a store in the home folder, or a copy fetched before each run.** Rejected: the account that can alter the file can alter the store, a fetch asks the same publisher twice, and neither says who gave the verdict.
- **Trace by the host's report or by abcd's own launch (chosen).** Uses evidence that already exists and closes the ordinary ways a review is missing.

## Consequences

Easier: a person can see for each review how abcd knows it happened, and a return a session typed no longer admits a change when it is recorded. The receipt itself is a file and is trusted as abcd wrote it. A commit the loop's reviewers refused does not merge on two passes recorded by hand: it takes a later passing round of the loop whose reviews are traced to runs that started after the refusal, a new commit, or a person. A return the loop never took in, refused for its form, cut short or left unread, leaves no refusal. Harder: a review made under another account, on another computer or on a host that reports nothing waits for a person. Within abcd's own gate it holds against mistakes and shortcuts, not against a program running as the person (adr-42). Nothing holds that today; for agents abcd launches the planned sandbox will (itd-2610161621364075), and for a session's own sub-agents no record does. Two cases stand outside the rule. While the installed plugin is one abcd can read whole and knows to be an older release whose hooks keep no reviewers' runs, the gate judges as before but for a review that fails, and says so; that ends when the plugin is updated, and never applies where no plugin is installed. And on auto the guard allows a session to merge with the forge's own command, and such a merge does not pass through the gate; that is worked as iss-2612231347466028. It binds abcd as it builds itd-2612231258056955; nothing enforces it yet, and a brief invariant is owed when the person accepts it.
