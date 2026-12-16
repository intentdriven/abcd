---
id: dcn-2612160349369092
slug: how-the-login-a-person-copies-into-a
date: 2026-12-16
door: two-way
risk: low
reverse: "Edit the paragraph on the drive's login under A machine without a fence, and steps 1, 14 and 18, then record the new choice."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — How the login a person copies into a drive's profile is guarded (spc-2610161751056096 steps 1, 14 and 18, technical facilitator). abcd looks at the file without opening it: an lstat that asks for a regular file, owned by this account, with no permission for group or other, and anything else is a missing piece with its step. The step abcd names makes the file under umask 077, keeps the login out of the command line, where a shell's history would hold it, and ends by replacing what the clipboard holds. Grounds: an ordinary umask of 022 makes the file readable by others, and DriveProfile refuses a profile's folder only where others can write it. Whether a fenced command can read the clipboard is not known, and step 1 measures it.
