---
schema_version: 1
id: "iss-2612241039093785"
slug: "twenty-command-pages-stay-longer-than"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "planning itd-2612241024469494"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "Once itd-2612241024469494 has shipped its topics, shorten the remaining pages the same way, most often run first by the same count, one page a change, until the test's list of longer pages is empty."
---

Twenty command pages stay longer than the 20,000 bytes a host puts back whole after a compaction. itd-2612241024469494 shortens the five pages three measured sessions had put back (capture, intent, update, ideate and lab) and holds the others to their present size; implement is the longest at 218,412 bytes, then guard, drain, ahoy, launch and build. A session that runs one of them pays for the whole page once and, after each compaction, gets back only its start. iss-2612181406377027 asks for the same pages to be rewritten in the shape dcn-2612181357376227 rules, so one change can serve both; this issue adds the limit and the order.
