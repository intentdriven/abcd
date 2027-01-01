---
schema_version: 1
id: "iss-2612311753469519"
slug: "cold-reading-definitions-and-dispatch"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reading/parked.go"
remedy: "Say in the request and in the four definitions who writes each key, naming items, and refuse an output that lacks the items key; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The four cold-reading definitions and the request sent to a provider disagree on who writes the output's envelope. Each definition says the envelope is the ingest verb's to compose (agents/cold-reading-detection.md:128-130, -widening.md:129-130, -entailment.md:126-128, -comparative.md:123-125). DispatchInput (internal/core/reading/parked.go:148-150) asks a provider's reader to fill it and names neither the _type key nor the items key. The ingest requires _type, and takes a payload with no items key as a run with no items, which is committed as clean; the provider route's first check (internal/surface/cli/reading.go:780) does not look for the key either. A reply with a correct header and no items key is therefore stored as a reading that found nothing. Read from the code, not seen.
