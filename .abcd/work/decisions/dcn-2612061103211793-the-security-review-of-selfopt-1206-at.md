---
id: dcn-2612061103211793
slug: the-security-review-of-selfopt-1206-at
date: 2026-12-06
---
2026-12-06 — The security review of selfopt-1206 at 29b68a8bd noted that the HTML-comment warning's fence tracking (issuemention CommentLines and fenceOf) is looser than the forge's renderer: an indented fence line, or a backtick fence whose info string holds a backtick, is counted as opening a fence, so a comment after it gets no warning. Deferred: the warning refuses nothing and RS004 reads the whole body regardless, so no gate is passed by it; matching CommonMark's fence rules exactly is a parser change past this cut. Reverse: adopt CommonMark's fence rules in fenceOf, with a test of each shape.
