---
schema_version: 1
id: "iss-2701011922328350"
slug: "the-landing-page-draft-bounds-the-parts"
severity: "nitpick"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Require printable ASCII with no space, quotation mark, angle bracket or backslash, anything else percent-encoded and an international host name written in its xn-- form."
---

The landing-page draft bounds the parts of a link but not its characters

itd-2701011529397548 says which parts an `https` link may have and which it may not, and states no set of characters for any of them, the host name included. A space, a quotation mark, a backslash or a look-alike letter passes as drafted, and two readers may disagree about where such a link leads. Planning has to say which characters an address may hold, in a form a test can decide.
