---
schema_version: 1
id: "iss-2701011407421258"
slug: "output-refusal-names-the-wrong-checkout"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/maincheckout.go"
remedy: "Have writes hand back the root it found and let gitAct use it; test first that a diff output aimed into a second main checkout is refused naming that checkout."
---

A git command run in one main checkout that writes an output file into another is refused, but the refusal is worded for the checkout the command ran in, not the one that holds the file. gitCall.writes finds the tracked file together with its root and then drops the root (internal/core/guard/maincheckout.go:755-769), so gitAct answers with the folder of the command. The agent is pointed at the wrong checkout.
