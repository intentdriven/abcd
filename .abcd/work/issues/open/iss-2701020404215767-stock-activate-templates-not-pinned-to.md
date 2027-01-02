---
schema_version: 1
id: "iss-2701020404215767"
slug: "stock-activate-templates-not-pinned-to"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: ".gitattributes"
remedy: "Add internal/core/guard/stockactivate/* text eol=lf to .gitattributes, with a test that reads the attribute for each template."
---

A source build of abcd from a checkout with CRLF line ends recognises no stock activate script. The templates under internal/core/guard/stockactivate are embedded as they lie on disk and .gitattributes does not pin them to LF, so with autocrlf on they are built in with CRLF and match no script a tool wrote with LF. Every line that sources such a script and then writes by a relative path is refused on that build. A release build is not affected where its checkout uses LF.
