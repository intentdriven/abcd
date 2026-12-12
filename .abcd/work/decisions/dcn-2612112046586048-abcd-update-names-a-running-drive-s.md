---
id: dcn-2612112046586048
slug: abcd-update-names-a-running-drive-s
date: 2026-12-11
door: two-way
risk: low
reverse: "bind each record's checkout to the live pid's working directory, read from the process table, and name a drive only where the two agree"
files: ["internal/core/runner/running.go", "internal/surface/cli/update.go"]
on_auto: true
---
2026-12-11 — abcd update names a running drive's checkout and profile from its record without proving them: a process of the same account can plant a record whose checkout and profile it chose, and nothing short of the person's own account could stop it, since that writer could equally edit the checkout or the installed binary. The exposure is accepted because every token the receipt prints is a flag of abcd's own drive command, composed by loop.DriveResumeCommand with the profile held to a plain name and the checkout masked, never text read from the record, and because a drive started from that line still shows its plan and waits for the person's yes before it does anything (security review of c549acaf3b, low finding 2).
