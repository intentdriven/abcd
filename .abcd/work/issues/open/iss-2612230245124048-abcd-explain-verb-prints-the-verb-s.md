---
schema_version: 1
id: "iss-2612230245124048"
slug: "abcd-explain-verb-prints-the-verb-s"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/explain.go"
remedy: "Build dcn-2612230244353987: away from a terminal print the facts and one last line naming a call, such as a new --about flag, that prints the long help too. At a terminal keep today's answer. The facts hold a flag's help but not a verb's, so a notice that an act is the person's, or needs the person's word, has to move into the facts before the long help goes: needs add, needs register, needs waive, launch reland, implement stop, ahoy shared-folder and start have it in the long help alone, and mode autonomous has it nowhere. Check every other verb for the same. Test that the facts of each such verb hold the notice, and count the lines and the bytes of the whole answer an agent gets, not only the part above About:; the facts for drain are about 4 KB. Rewrite TestExplainOpensWithTheSentenceAndEndsWithTheLongHelp, which holds today's answer, so that it holds the new call to the whole long help. Correct commands/explain.md, the long help of explain and the brief's 04-surfaces/README.md, which say that About: follows, and the brief's 41-explain.md, which does not mention About: and still says that each answer is held to the bound."
---

abcd explain <verb> prints the verb's whole long help after the facts, so for a large verb an agent gets far more than it needs. For drain that is 445 lines and 34,417 bytes, against 36 lines and 1,345 bytes on 7 December 2026, and for build 208 lines against 17. Every usage refusal and all 45 command pages send an agent here. One host saved the drain answer to a file and showed the agent the first 2 KB, which ends at the ninth of 21 flags, before the example and the next steps. The change came with iss-2612081045144420, which moved the long help out of --help. The first criterion of itd-2610301346085246 promises at most 40 lines.
