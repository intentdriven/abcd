---
schema_version: 1
id: "iss-2612130556501148"
slug: "two-shadows-the-lab-store-rule-cannot"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Keep the shadow on for an eval whose output is unknown, while still not reading it as setting CDPATH, and state on commands/guard.md that a definition made outside the line is not seen."
---

Two shadows the lab store rule cannot see. An eval of one command's output (eval "$(cat defs.sh)") is no longer read as able to define a function, so a cd or cat function its output defines is not seen and a relative cd after it is judged as written, with only the eval's own warning; and an alias or function defined by an earlier command, outside the line, shadows a reader the here-document reading trusts. The first is a deliberate shape of round 32; the second is a standing limit that commands/guard.md does not name. Found by the routeflag-1210 security reviews of 4a4a540 and 99c5456.
