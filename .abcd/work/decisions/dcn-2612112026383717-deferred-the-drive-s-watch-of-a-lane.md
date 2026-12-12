---
id: dcn-2612112026383717
slug: deferred-the-drive-s-watch-of-a-lane
date: 2026-12-11
on_auto: true
---
2026-12-11 — Deferred: the drive's watch of a lane preflight's output still takes any line that begins like the load gate's own (waiting for capacity:, load gate open) as the gate's, so a lane's tests can set the pull-request row's note. Grounds: the note is status text only, in fixed words with an integer, and nothing acts on it; the overflow half of the finding (a line past 4096 bytes read on as a fresh line) is fixed on drivescreen-1211; telling the gate's own lines from the tests' output needs a separate channel. Reverse by giving the gate a marker on its lines and having the watch take only marked lines. Finding F3 of the security review of drivescreen-1211 at 625e395cd2.
