---
id: dcn-2612260014286976
slug: two-rulings-of-23-dec-2026-on-traced
date: 2026-12-26
door: two-way
risk: low
reverse: "To undo the first, add the remedy of iss-2612231347466028 to the intent as one more step. To undo the second, let a missing line by itself grant the older-plugin exception, and remove the guard's refusal and the side-file check."
files: [".abcd/development/intents/planned/itd-2612231258056955-a-review-counts-only-when-abcd-can-trace.md", ".abcd/development/specs/open/spc-2612231439181841-a-review-counts-only-when-abcd-can-trace.md"]
on_auto: true
---
2026-12-26 — Replaces dcn-2612231354318404 and dcn-2612231705577334; no rule changes. ReadVerdict, named below, exists. The rest of the second ruling does not yet: abcd keeps no store of reviewers' runs today and its guard has no rule for one. Those rules bind abcd as it builds itd-2612231258056955.

A forge merge command a session types on auto: itd-2612231258056955 and adr-2612231300046742 claim nothing about it, and say so; iss-2612231347466028 carries it. The guard allows that command by an earlier decision of its own, so changing this is separate work. (Technical facilitator, on auto, after the second plan review.)

Reviewer runs. A verdict is tied to a commit in one way only, the reading a recorded return already gets (ReadVerdict in internal/core/landing/review.go), taking one message, command input or write input at a time. It wants one exact heading and the full commit name where it looks; a mere mention or quotation earns nothing. The stop hook is to take a run solely from a regular file in the host's project folder, its side file giving the same agent type (9,435 of 9,435 past sub-agent transcripts, one account, have it). The shell guard is to stop a session's command that runs that hook, and a command or file tool that writes in the store of runs. That catches slips and shortcuts but is not a boundary: the same account can still do both. A later decision, dcn-2612231758262671, refines dcn-2612231705577334 and stays in force. It widens what the guard is to refuse: the store of refusals is protected as well as the store of runs, and removing or moving a file in either, either folder or one above it is refused like writing.

The older-plugin exception needs all three, read in full. For this checkout, the one abcd install in the host's records; a release not later than the last lacking such hooks (known to the binary); files without the hooks-keep-runs line. Unreadable records, differing releases, or a newer release lacking the line leave the rule on, and the note names which case it is. The receipt's rule number is checked before the plugin; under an older plugin, the only advice for an earlier receipt is to record the pair again.

Why: a loose reading would file a pass for a commit the reviewer merely named. And were a missing line enough by itself, deleting that line from the plugin's files would be enough to switch the rule off; the other two conditions are what stop that, and the weaker form offered under reverse gives them up. Refines dcn-2612231354308709. (Technical facilitator, on auto, after two head reviews of 23 Dec 2026; itd-2612231258056955.)
