---
schema_version: 1
id: "iss-2612011606520170"
slug: "lifeboat-licence-gate-not-built"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/09-provenance-substrate.md"
remedy: "Say the gate is not built yet because disembark packs no memory (iss-2609211905347458), as 04-surfaces/07-library.md:365-366 does: call the lifeboat the surface designed to publish curated memory, mark the § 4 table as the design, put the disembark bullet in the conditional, replace every future/inert at launch with not built yet, and add to the tradeoffs reconsider condition that the gate is not built yet."
resolution: "The provenance-substrate chapter, its README row, the launch chapter and the tradeoffs entry now say the lifeboat licence gate is not built yet, because disembark packs no memory (iss-2609211905347458); the launch chapter also says a commit still publishes a kept original wherever .abcd/ is committed. The memory chapter's lines stay with iss-2610241549275970 and iss-2610262032491690."
impact: fix
---

The provenance-substrate chapter speaks of the lifeboat licence gate as if it exists and stands idle. 09-provenance-substrate.md heads § 4 as future/inert at launch and says at :83 that the gate is future/inert against the lifeboat's provenance surface, its table at :88-92 and the disembark bullet at :110 describe the gate in the present tense, and :3, the acceptance bullet near :102 and ship-gate item 2 at :117 repeat future/inert at launch. 04-launch.md:569-572 says the same (At launch the gate is future and inert), 05-internals/README.md:15 summarises the chapter with the same words, and the Memory unification entry of 03-evidence/04-tradeoffs.md:40 sets licence-gate failure as a reconsider condition with no word that the gate is unbuilt. No gate exists: disembark's plan packs ADRs, the issue ledger, intents, specs, retrospectives and the graveyard, and no memory (internal/core/lifeboat/plan.go), and .abcd/development/brief/04-surfaces/07-library.md:365-366 says That gate is not built. The memory chapter's own lines on the gate, 05-internals/07-memory.md:40, :120 and :169, say the same wrong thing and are left to iss-2610241549275970 and iss-2610262032491690, both open.
