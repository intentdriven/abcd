---
id: dcn-2611290352428177
slug: a-drive-s-start-declines-to-fast-forward
date: 2026-11-29
---
2026-11-29 — A drive's start declines to fast-forward the checkout when the default branch's merge options hold any word that starts with --verify or --no-verify other than the whole --verify-signatures or --no-verify-signatures, the plain --verify and --no-verify hook options included, and when the merge options hold a quote or a backslash anywhere. Grounds: git takes a unique abbreviation of an option, so a word the judge does not read exactly could change what the merge checks, and git splits the merge options as a shell would, taking a quote or a backslash out of the middle of a word, so a value holding either can name a check the judge, which splits on spaces alone, never sees; declining costs only the fast-forward, and the person's own pull still runs. To reverse: accept the plain --verify and --no-verify words in ffVerifies once a test proves the drive's merge treats them as the person's pull does, and accept a quoted or escaped value only once ffVerifies splits it as git does.
