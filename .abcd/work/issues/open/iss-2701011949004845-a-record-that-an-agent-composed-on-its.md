---
schema_version: 1
id: "iss-2701011949004845"
slug: "a-record-that-an-agent-composed-on-its"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "check of lab findings on an existing project history"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/provenance/provenance.go"
remedy: "Ask the product thinker whether the set gains a value for text an agent composed; if so, add it in internal/core/provenance, have a verb run from an agent session stamp it where no mode is passed, and backfill nothing; prove both the agent case and the terminal case by test."
---

A record that an agent composed on its own is stamped `production_mode: hand-written`. A verb that stamps the key takes the mode it is passed, else the one the repository declares, else `hand-written` (internal/core/provenance/provenance.go), and none of the three values (`hand-written`, `dictated-and-formatted`, `scribe-transcribed`) describes text an agent wrote. So the default says a hand wrote what no hand wrote, a caller that wants to be truthful has no value to pass, and a repository has none to declare. This record is a case of it: an agent wrote it. Outside the checks that a value is one of the three, nothing was found that decides anything by which one a record carries, so the harm is to whoever reads it.

How this meets iss-2609120505141653: that record was about `origin`, and the product thinker ruled that `researcher-authored` names the route the text took and says nothing about who ran the command, with no new kind and no field for who. The ruling mended what was said about `origin`. It did not settle `production_mode`, which is a claim about how the text was made, and here the claim is untrue. A value for agent-composed text would describe the making and name nobody, but the three values are the ruled set that itd-178 ships, so adding to them is for the product thinker. Stamps are written forward only: records already filed keep theirs.
