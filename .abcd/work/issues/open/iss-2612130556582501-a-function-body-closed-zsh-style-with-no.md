---
schema_version: 1
id: "iss-2612130556582501"
slug: "a-function-body-closed-zsh-style-with-no"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Read a bare } after a command's words as closing a brace body where zsh does, then judge the body as for the ; form, with rows for the cp, xargs and here-document shapes."
---

A function body closed zsh-style, with no ; before its }, hides the definition from the guard, so the writes in its body are not judged, while the same body with ; before } is refused, and so is the plain write. Filed as minor, not major: no line an agent would plausibly write reaches a record through it. The everyday multi-line form, with } on its own line, is refused; the same zsh-style body is still refused for every other guarded act; and reaching a record needs a one-line function wrapper, the zsh close and a body that spells the matrix path, which is refused when written plainly. That is a deliberate evasion, outside the mistake-filter bound of adr-42, not a mistake. Pre-existing on main before routeflag-1210; found by its security review of 5af9596.
