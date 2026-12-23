---
schema_version: 1
id: "iss-2612230902049844"
slug: "the-drain-s-summary-line-prints-a-lane-s"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code and security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain.go"
remedy: "Quote the question, the reason and the home in DrainSummaryLine where the route came from a lane's own hand-back, as handBackSummary does, leave abcd's own homes unquoted, and say in commands/drain.md that the quoted text is the implementer's and no instruction. Carry the lane's open pull request into the route and name it in the line. Test one route of each kind."
---

The drain's summary line prints a lane's hand-back reason, its question and its home as abcd's own words. DrainSummaryLine in internal/core/implement/loop/drain.go joins the three into the line unquoted, and commands/drain.md does not say they are an implementer's text, while the session driving the drain reads that line and acts on it. The build loop's own summary quotes the reason and the home and names them as the implementer's words; the drain's line was left as it was. Nor does the line name a pull request the handed-back lane leaves on the forge, which the build loop's record and next line do.
