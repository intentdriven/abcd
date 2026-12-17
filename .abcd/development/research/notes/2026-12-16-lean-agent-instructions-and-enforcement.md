# Lean agent instructions, and enforcing an agent's rules rather than prompting them

Dated 2026-12-16. A reading of primary sources for the agent roles draft
itd-2612161234177016, on two questions: how long and how precise an agent's
standing instructions should be, and whether an agent's rules belong in its
prompt or in the harness around it. VERIFIED means the page was fetched and
read on that date; UNVERIFIED means it was not.

## Result in short

- **A rule that must hold every time does not belong in prose.** Both vendors'
  documentation says so, and the measured fall in instruction following as
  rules pile up explains why. This is firm.
- **Instruction text should be short, precise and free of contradiction.** The
  evidence supports a soft bound of a few dozen precise rules, fewer for small
  or fast models. It rests on vendor guidance and one narrow study, so it is
  moderate.
- **No source fixes an exact word or token cap.** Any number is a house
  convention, to be tested locally.

## Sources

### Anthropic

- *Effective context engineering for AI agents*, 29 September 2025,
  <https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents>
  — VERIFIED. Aim for the smallest set of information that fully states the
  expected behaviour; context has diminishing returns; avoid long lists of
  edge cases and bloated tool sets. A sub-agent's returned summary is often
  1,000 to 2,000 tokens.
- *Building effective agents*, 19 December 2024,
  <https://www.anthropic.com/engineering/building-effective-agents> —
  VERIFIED. Shape tools so mistakes are hard to make, and put stopping
  conditions such as a maximum number of iterations in the harness. The page
  now marks much of its tooling advice as dated.
- *Writing effective tools for agents*, 11 September 2025,
  <https://www.anthropic.com/engineering/writing-tools-for-agents> —
  VERIFIED. More tools do not always help; an error message should name a
  specific fix.
- Claude prompting best practices,
  <https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices>
  — VERIFIED. Explain why a rule matters; replace shouted emphasis with plain
  wording; a prompt block guides the model and enforces nothing, so a tool
  that can move money needs a person's approval per call.
- Claude Code subagents, <https://code.claude.com/docs/en/sub-agents> —
  VERIFIED. A sub-agent with no `tools` field inherits every tool;
  `disallowedTools` is applied first; a read-only agent given the shell can
  still change files.
- Claude Code hooks guide, <https://code.claude.com/docs/en/hooks-guide> —
  VERIFIED. Hooks give deterministic control rather than relying on the model
  to choose; exit code 2 blocks the call. The guide notes that shell commands
  can still reach protected files, so deny rules are needed as well.
- Claude Code best practices, <https://code.claude.com/docs/en/best-practices>
  — VERIFIED. Separates what the model may follow (memory files, prompts,
  skills) from what the harness always applies (hooks, deny rules, managed
  settings); a rule that must happen every time belongs in the second. A
  prompt or model hook is not deterministic either. Past about forty enforced
  rules, most are preferences.
- Claude Code memory, <https://code.claude.com/docs/en/memory> — VERIFIED. A
  memory file is context, not enforced configuration; target under 200 lines
  per file; contradicting rules may be resolved arbitrarily.

### OpenAI

- *A practical guide to building agents*, April 2025,
  <https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf>
  — VERIFIED (pages 10 to 14 and 24 to 28). Guardrails are layered; rule-based
  ones (blocklists, length limits, patterns) are deterministic; rate each tool
  low, medium or high risk and pause before the high ones; guardrails sit
  beside access control, never instead of it. It also advises writing edge
  cases into routines as branches, which Anthropic's guidance argues against:
  contested.
- Agents SDK guardrails,
  <https://openai.github.io/openai-agents-python/guardrails/> — VERIFIED.
  Input guardrails run alongside the agent by default, so they are not a hard
  pre-check unless set to block; tool guardrails do not cover hand-offs.
- Agents SDK agents (`output_type`),
  <https://openai.github.io/openai-agents-python/agents/> — VERIFIED. An
  output type makes the model answer in structured output.
- *Introducing Structured Outputs in the API*, 6 August 2024,
  <https://openai.com/index/introducing-structured-outputs-in-the-api/> —
  VERIFIED. Strict mode scored 100 percent on complex schema following against
  under 40 percent without it; a valid shape can still carry wrong values.
- GPT-4.1 prompting guide,
  <https://developers.openai.com/cookbook/examples/gpt4-1_prompting_guide> —
  VERIFIED. Of two conflicting instructions the later tends to win; tools
  passed in the API's tools field beat tools described in the prompt.
- GPT-5 prompting guide,
  <https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_prompting_guide>
  — VERIFIED. Contradictory instructions cost GPT-5 more than earlier models;
  an emphatic "be thorough" prompt became counterproductive.

### Measured studies

- Jaroslawicz, Whiting, Shah and Maamari, *How Many Instructions Can LLMs
  Follow at Once?*, arXiv 2507.11538, July 2025,
  <https://arxiv.org/html/2507.11538v1> — VERIFIED (the venue is not
  confirmed). The best reasoning models stay near 98 percent up to about 100
  instructions and fall away after about 150; fast and small models are at 78
  to 83 percent by 50. Earlier instructions are followed more often than later
  ones. Every instruction in it is a keyword to include in one report, which
  narrows what it shows.
- Liu and others, *Lost in the Middle*, TACL volume 12, 2024,
  <https://aclanthology.org/2024.tacl-1.9/> — VERIFIED (abstract). Accuracy is
  highest when the relevant text sits at the start or the end of the input.
- Hong, Troynikov and Huber, *Context Rot*, Chroma, 14 July 2025,
  <https://www.trychroma.com/research/context-rot> — VERIFIED. Across 18
  models accuracy fell as input grew, even on simple tasks; a focused prompt of
  about 300 tokens beat the full one of about 113,000 for every model.
- Laban, Hayashi, Zhou and Neville, *LLMs Get Lost In Multi-Turn
  Conversation*, arXiv 2505.06120, May 2025, <https://arxiv.org/abs/2505.06120>
  — VERIFIED (abstract). Spreading a task over several turns lowered
  performance by 39 percent on average, mostly as unreliability.
- Geng and others, *JSONSchemaBench*, arXiv 2501.10868, February 2025,
  <https://arxiv.org/html/2501.10868v3> — VERIFIED. Constrained decoding keeps
  output valid but engines refuse many schema features; it raised downstream
  accuracy by up to 4 percent.
- Chavan, *Constrained Decoding Eliminates Structural Failures in Small LLMs
  but Reveals a Scale-Dependent Semantic Gap*, arXiv 2609.23742, September
  2026, <https://arxiv.org/abs/2609.23742> — VERIFIED (abstract only). Schema
  validity rose from 79 to 93 percent to 100 percent with constraints; errors
  of meaning stayed.
- Tam and others, *Let Me Speak Freely?*, 2024 — UNVERIFIED, not fetched. It
  argues format restrictions hurt reasoning, which JSONSchemaBench does not
  find: contested.

## What the draft takes from it

The agent roles draft bounds a role's standing instructions at 600 words and
25 directives (dcn-2612161709238800) and moves every rule a role must follow
into something abcd runs (dcn-2612161709168841). The bound is a house
convention resting on the figures above, to be moved by the tool record and
the role evals.
