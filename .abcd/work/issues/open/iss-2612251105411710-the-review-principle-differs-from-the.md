---
schema_version: 1
id: "iss-2612251105411710"
slug: "the-review-principle-differs-from-the"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "record review of 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/principles/adversarial-review-scales-with-blast-radius.md"
remedy: "Amend the build-round half of the principle to say what a later round reads and which rounds take the pair, naming dcn-2611012113436014, dcn-2611042205556221 and dcn-2611042205556688."
---

The principle adversarial-review-scales-with-blast-radius says a later review round reads only the delta since its last clean review, and that a round outside a trust boundary gets one reviewer lens. The implement loop (`internal/core/implement/loop/validate.go`) gives every lane both reviewer roles and hands each later round the lane's diff from its base, apart from a round over the landing's records commit. The later decisions say that a delta pair serves only a wording fix after a full pair, in a closed list of places that leaves out open issues and decisions, and that everything else, code included, takes a full pair (dcn-2611042205556221, dcn-2611042205556688), and that records-only changes keep the full pair (dcn-2611012113436014). iss-2611101319307663 and iss-2612061036365952 are about which delta review `land` records, not about what the principle says.
