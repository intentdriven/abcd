---
schema_version: 1
id: "iss-2612231116170143"
slug: "fsutil-redacthome-shows-a-sibling-folder"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "records-1223c review of the land command"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/fsutil"
remedy: "Shorten the home only where a path separator or the end of the path follows it, with one test; rule first on what a sibling then shows, because this reverses iss-2608292037564347, and a line ending in the home followed by a full stop must still be shortened."
wontfix_reason: "The boundary iss-2608292037564347 chose stays. A sibling folder that shares the home folder's prefix has no spelling that is both a right path and free of the account name. RedactHome is for text that is shown, and there keeping the name out counts for more than a path that can be pasted. A command meant to be pasted does not go through RedactHome; the land review command's next line is already fixed that way, in a change of its own."
---

fsutil.RedactHome shows a sibling folder that shares the home folder's prefix, <home>-other, as ~-other, which is a wrong path; the land review command's return line shows it. This is the right boundary iss-2608292037564347 chose on purpose: only a letter or a digit continues a name (fsutil.NameContinues), so <home>.old, <home>-old and <home>_x are all shortened, which keeps the account name out of the output, and TestHomeRedactorsAgreeOnTheTrailingBoundary holds RedactRoot and the scanner's sweep to it. Shortening only at a separator would print the sibling's whole path, account name included.

## Grounds

- declined: The boundary iss-2608292037564347 chose stays. A sibling folder that shares the home folder's prefix has no spelling that is both a right path and free of the account name. RedactHome is for text that is shown, and there keeping the name out counts for more than a path that can be pasted. A command meant to be pasted does not go through RedactHome; the land review command's next line is already fixed that way, in a change of its own.
