---
schema_version: 1
id: "iss-2612130556496661"
slug: "a-function-defined-on-the-line-or-one-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Limit the shadow to the names the line or the sourced text defines: a source makes a cd lead anywhere only where the file defines cd or a listed command, or holds text the reader cannot read, and an absolute cd after it stays fixed."
---

A function defined on the line, or one a sourced file defines, makes every cd on the line lead anywhere, so ordinary lines are refused: f() { echo hi; }; source ./env.sh && cd build && make > b.log, where env.sh only sets FOO, and source ./env.sh && cd /tmp/x && npm test > t.log, where env.sh defines nvm() and a loop, or one alias. dcn-2612120733378479 keeps the second as a stated limit. Found by the routeflag-1210 ruthless reviews of round 27 and of 4a4a540.
