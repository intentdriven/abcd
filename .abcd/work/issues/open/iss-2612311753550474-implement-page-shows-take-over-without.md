---
schema_version: 1
id: "iss-2612311753550474"
slug: "implement-page-shows-take-over-without"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "State the person's yes beside the take-over command and give it a block of its own; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The implement page shows the command that takes a run over without saying there when it may be used. The take-over stands in one block with the read-only listing (commands/implement.md:1833-1836), and the condition that it is run only when the person says yes is stated nearly 1,900 lines later (:3714). A session that has lost its context and reads that passage can take a run over without asking.
