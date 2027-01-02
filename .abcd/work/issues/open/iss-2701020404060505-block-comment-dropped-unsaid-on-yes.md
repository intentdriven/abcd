---
schema_version: 1
id: "iss-2701020404060505"
slug: "block-comment-dropped-unsaid-on-yes"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Either make the consent check compare the block's text byte for byte, comments included, or state in the ahoy command page that a rewrite does not preserve comments inside the block."
---

Setup can drop a comment somebody added to the abcd block in .gitignore while its question was open. Setup asks about the /.abcd/ line, a comment line is added inside the block before the answer, and on a yes writeVisibilityBlock (internal/core/ahoy/gitignore.go) compares the block by its patterns alone, which are unchanged. The rewrite goes ahead, the comment is gone and nothing says so. The header of the block says not to edit it, and every rewrite drops such a comment.
