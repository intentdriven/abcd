---
schema_version: 1
id: "iss-2612130556454445"
slug: "the-lab-store-rule-s-sourced-file-reader"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Re-measure whether USERNAME or HOSTNAME can steer a cd and drop them from dotenvForbidden if not; admit echo and printf to standard output, ${NAME:-literal} defaults and the sourcedPathNames family as PATH is; refuse a $NAME: value only where its modifier chain holds :F; each with an allow row in labmatrix_sourced_test.go."
---

The lab store rule's sourced-file reader still refuses everyday project env files, so a relative write after sourcing one is refused. A .env that sets USERNAME or HOSTNAME, one that also echoes a line (echo "env loaded"), one with a default read (export NODE_ENV=${NODE_ENV:-development}) or ROOT=$(pwd), one whose value runs a name into a colon (PYTHONPATH=$PYTHONPATH:src, IMAGE=$REPO:latest, a postgres URL holding $U:secret), and one that extends MANPATH as PATH is extended, each leaves the cd after it leading anywhere on main, while the same file setting FOO=bar is allowed. Found by the routeflag-1210 ruthless reviews of rounds 27 to 29.

## Added 2026-12-23

A .env that sets GID, TERM or PROMPT is refused in the same way, so measure those three with USERNAME and HOSTNAME. Settle in the same measurement how the same assignment is judged when the line itself makes it. Found by the review of the commits of 7 to 20 December 2026.
