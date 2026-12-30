---
schema_version: 1
id: "iss-2612070916380103"
slug: "fence-policy-leaves-the-persons-files"
severity: "minor"
category: "security"
source: "agent-finding"
found_during: "sandbox lab lab-261205163207-db84663, 7 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "The read scope is narrowed in the spec (spc-2610161751056096, Reads and step 3). Run what is still owed of probing it: a real harness's reads on a Mac in step 10's trials, before that step builds, with opencode's remaining trials in step 19, and the Linux probe in step 27, before step 28 admits a fence there. Close this issue when those have run."
---

The fence spec's step 1 settings deny reads only to eight credential paths and leave every other file of the person readable to a fenced agent, while the sandbox runtime it adopts can hold reads to re-allowed folders inside a denied one, which the lab confirmed on this Mac and both rival fences do by default.

Under abcd-fixes-what-it-adds this gap is abcd's own: the read scope is a policy abcd writes for the fence, so abcd closes it before the fence's first step ships.

2026-12-16: the records half is done. The spec now denies reads by default and lists what a launch may read (spc-2610161751056096, Reads and step 3), and lab-261216035315-9bbc87f built, tested and committed under such a list on macOS. It stays open for the other half of its remedy: the probe on Linux, and the live sessions that show what a real harness reads, both in the spec's step 1.

2026-12-26: step 1 has landed and holds neither half now (dcn-2612261305549895). The Linux probe is step 27's, which repeats by hand, under the step 3 policy, the probes and trials of the steps it names, and step 28 needs it, so no fence is admitted on Linux before it has run. The live sessions on a Mac are in step 10's trials (a bare claude session, a planning interview's turn and a signed-in walled launch) and, for opencode, in step 19's; a whole opencode session had already run under that policy on 2026-12-16, with a stand-in model.
