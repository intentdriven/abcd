---
schema_version: 1
id: "iss-2612111654562810"
slug: "a-machine-config-block-written-by-a"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/kinds.go"
remedy: "Make the reader skip, with one warning naming it, a provider block whose api kind it does not know, instead of refusing the file; and have ahoy connect refuse to write a block of a kind the installed release on PATH cannot read, naming the release that can. Grounds: config readers commonly ignore unknown sections written by newer versions so one file serves mixed versions (forward compatibility), while a typo in a key the reader does know is still refused."
wontfix_reason: "A new release replaces the ones before it, and the remedy for an older abcd that stops at a block a newer one wrote is to update it. abcd does not keep older releases able to read configuration a newer release writes, so the reader keeps refusing an unknown key and connect writes the block without a warning about the abcd on PATH."
---

A machine config block written by a newer abcd makes an older abcd refuse the whole ~/.abcd.noindex/config.json. After ahoy connect --api vertex from a main build wrote oracle.api.vertex with an api member, the installed v0.18.3 refused the file (unknown key oracle.api.vertex.api), which would have stopped the person's running drive at its next config read; the person had to park the block by hand.

## Grounds

- declined: A new release replaces the ones before it, and the remedy for an older abcd that stops at a block a newer one wrote is to update it. abcd does not keep older releases able to read configuration a newer release writes, so the reader keeps refusing an unknown key and connect writes the block without a warning about the abcd on PATH.
