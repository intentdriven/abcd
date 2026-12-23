---
schema_version: 1
id: "iss-2612230855413629"
slug: "abcd-embargo-check-range-can-miss-a"
severity: "major"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/check.go"
remedy: "Search the message as git stores it as well as %B, not in place of it: read it with git cat-file commit through RunCappedBytesAsStoredContext and take what follows the first blank line. The stored bytes alone would miss a title that an ordinary commit keeps in an older encoding. Once a release holds the fix, set the advisory's patched version to it. Test: a commit object with an encoding header that does not match its body and an id the store holds makes the check exit 2; an ordinary message is still searched."
resolution: "Each commit message of a range is now searched as the commit stores it and as git converts it to UTF-8, UTF-16 text included. Decision dcn-2612230939391068. An id is found whatever is written directly before it, and only an ASCII letter or digit after it goes on with it."
impact: fix
resolved_by:
  commit: "b4265e9188"
---

abcd embargo check --range can miss a private advisory id in a commit message whose encoding header does not match its text. readRange in internal/core/embargo/check.go reads each message with git log and %B, which converts it from the encoding the header names, so an id in the stored bytes may not be in what is searched. commands/embargo.md says each commit is read as git stores it, which this makes untrue. An ordinary git commit does not write such a message; the commit object has to be built by hand, by somebody who already knows the id. Found by reading the code. The published advisory GHSA-8j32-m7wm-432f holds a reproduction, and no release holds a fix.

The forge rates the advisory high, which makes this record major. The two reviewers would rate it a nitpick, because the commit has to be built by hand by somebody who already knows the id. Only the person may lower it (invariant 34).

The fault would not exist without abcd: the check, and the promise to read each commit as git stores it, are abcd's own.
