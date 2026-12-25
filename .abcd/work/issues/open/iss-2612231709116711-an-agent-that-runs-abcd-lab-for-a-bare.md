---
schema_version: 1
id: "iss-2612231709116711"
slug: "an-agent-that-runs-abcd-lab-for-a-bare"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/lab.md"
remedy: "Move the reading rules to the guard's page, `commands/guard.md`, which holds them already, and keep here two or three sentences and a pointer: what is refused, and that the rule is a filter for mistakes and not a fence. Put the instruction that follows that text in a paragraph of its own. Add no lint on line length: many command pages would fail it, and it does not measure the cost. The guard does not change. Check: the page still states the limit and the instruction, and the guard's page holds whatever was moved. A test, if one is wanted, bounds the bytes of the page and is seen failing first."
---

An agent that runs `/abcd:lab`, for a bare listing too, is given with the page 26,385 bytes of detail about the guard, about 6,600 tokens at four characters a token. Those lines of `commands/lab.md` are 38 per cent of its 69,037 bytes: rules for how the guard reads a shell line, in two very long lines, of which an agent needs two or three sentences. An instruction that it does need follows that text in the same paragraph and is easy to miss. `commands/guard.md` holds the rules already, in part word for word. dcn-2612112208148018 asks the page to state the rule's limit, not these reading rules. The guard itself is not affected. Counted in the files; how the host loads the page was not measured.

Added 24 December 2026: Take the sentence in `commands/guard.md` wherever the two pages state a rule differently, unless the code says otherwise. Move there only what is missing, and put no sentence from `commands/lab.md` over one that a repair has corrected.
