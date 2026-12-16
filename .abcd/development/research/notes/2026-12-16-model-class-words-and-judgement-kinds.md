# Model class words and judgement kinds

Dated 2026-12-16. A research pass for the agent roles draft
itd-2612161234177016, asked whether the class words a role states (research,
top, default, small) are the right ones, and whether abcd should add judgement
kinds such as a selector, a classifier and a decider. It reports findings and a
proposal. Nothing here is decided: the class words and the kinds are put to the
product thinker in the draft's Open Questions, and no name is changed until
they rule. They ruled later the same day: the class words hardest, strong,
everyday and light (dcn-2612162156442887), and the judgement kinds gate,
classify, select, rate and rank as a second setting (dcn-2612162156471224).

## Findings

- **Vendors share no tier names.** Each vendor names its own models, but their
  descriptions settle on four rungs of need: the hardest work, everyday work,
  fast work, and high-volume work.
- **research** names a kind of task, not a strength. It also clashes with the
  deep-research products of Google and Perplexity and with abcd's own ideate
  leg kind (LegResearch).
- **top** is vague: it says rank, not what the role needs.
- **default** already means "used when nothing is set" almost everywhere, so
  as a class name it reads as a fallback.
- **small** describes a model's size, not what the role needs.
- **frontier**, an older tier word, is a legal compute term (California's SB
  53, the EU AI Act) and its meaning moves over time.
- **economy** names a price.
- **local** is where a model runs, a placement, not a class.
- **host-decides** marks a delegation, not a class.

## Proposal

Four classes, each named by what the role needs:

| Class | Need |
|---|---|
| hardest | the most capable reasoning; cost comes second |
| strong | reliable multi-step coding and reasoning, cheap enough to run on every change |
| everyday | competent general work |
| light | a fast, cheap answer to a bounded, high-volume task |

Around them, three separate axes rather than more class names:

- **default** becomes a pointer at a class (for example, default: strong), and
  **host** becomes a value meaning the host picks.
- **Placement** is its own axis: where a model may run (local, or any).
- **Reasoning effort** is its own axis, as `extent` already holds it. abcd
  clamps it to the levels the mapped model accepts and says when it did.

## Judgement kinds

A judgement kind is the shape of the question, a second axis beside the class,
not a class. Five kinds map onto the three question kinds the decision adapter
already has (choose one of N, score on a scale, yes or no):

| Kind | Maps to |
|---|---|
| gate | yes or no |
| classify | choose, with fixed labels |
| select | choose, with candidates taken from the state |
| rate | score |
| rank | one score per item |

A decision model is routed as the decision model at a strength, light or
strong. The word decider is avoided: it is Perplexity's model name, and every
kind decides something.

## Sources

As the research pass reported them; this note did not re-read them. Each is
UNVERIFIED here until a later reading records its address and what it says.

- OpenRouter's guides to Jev and to its Decisions API.
- Anthropic's, OpenAI's and Google's Gemini model overview and reasoning
  effort documentation.
- LiteLLM's model routing documentation.
- RouteLLM (strong and weak model routing).
- Llama Guard (a classifier model with fixed labels).
- Cohere Rerank (a ranking model scoring each candidate).

## A gap this pass raised

The logprob judge (`internal/core/decide/judge/logprob.go`) asks a provider
for a one-token chat completion with the top log-probabilities of its first
token, and abcd's tests name OpenRouter's typesafe/jev model as such a
target. The Jev documentation the pass read describes only its own Decisions
and SystemOne endpoints. Whether the chat-completions path returns
log-probabilities for that model is not confirmed; it is captured as an
observation in the issue ledger rather than asserted here.
