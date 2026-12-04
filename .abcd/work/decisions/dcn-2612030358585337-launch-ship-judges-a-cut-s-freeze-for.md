---
id: dcn-2612030358585337
slug: launch-ship-judges-a-cut-s-freeze-for
date: 2026-12-03
---
2026-12-03 — launch ship judges a cut's freeze for the release the cut derives (release.Emit, through emitCut), the derivation the ingest holds the composed payload to, never for a tag read out of the payload, whose bytes the front door does not judge. A derivation that fails, or a cut ready to roll with no vX.Y.Z tag, is refused at exit 2 with nothing written; a cut the derivation refuses, whose tag is cleared by design, is left to its own refusal at the ingest, exit 1 with its reasons, which writes no release. Grounds: a refused cut rolls nothing, so there is no freeze to hold it to, and refusing it at exit 2 would hide the cut's own reasons and break the exit-1 refusal the ship-to-tag window relies on (iss-2609252117203691). The gate and the ingest each derive the cut from HEAD, so a commit landing on HEAD between the two within one run could change the tag; one live session per checkout already rules that out. Reverse: refuse at exit 2 whenever the derived cut carries no tag, or move the freeze gate into the core ingest so one derivation serves both.
