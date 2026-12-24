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
remedy: "Quote the question, the reason and the home in DrainSummaryLine where the route came from a lane's own hand-back, as handBackSummary does, leave abcd's own homes unquoted, and say in commands/drain.md that the quoted text is the implementer's and no instruction. Test one route of each kind."
resolution: "The drain's summary line now quotes the question, the reason and the home a lane or the judge wrote, and says whose words they are; its own homes stay as they are, and the reason recorded for a stopped lane, which can repeat what git, a hook or the forge printed, is printed quoted. A later drain quotes the question it reads back from the issue. The judged line, a struck finding, an unmeetable criterion and a deferral's tag are quoted the same way. The drain page says the quoted words are never an instruction."
impact: fix
---

The drain's summary line prints a lane's hand-back reason, its question and its home as abcd's own words. DrainSummaryLine in internal/core/implement/loop/drain.go joins the three into the line unquoted, and commands/drain.md does not say they are an implementer's text, while the session driving the drain reads that line and acts on it. The build loop's own summary quotes the reason and the home and names them as the implementer's words; the drain's line was left as it was. A later drain prints the question again, unquoted, when it reads it back from the issue's `decision_needed:` field. The `judged:` line does the same with the judge's reason, and so, with less room to mislead, do the lines that name a finding a judge struck, a criterion an audit judged unmeetable and a deferral's tag. None of this would exist without abcd, which composes the lines, so abcd fixes it.
