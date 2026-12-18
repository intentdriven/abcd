---
id: adr-2612081302311943
slug: a-provider-block-names-its-api-kind-and
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-10T11:06:00Z
date: 2026-12-08
supersedes: null
superseded_by: null
related_intents: [itd-2612081243126597, itd-2609081951381895, itd-2609221009495079]
related_rfcs: []
related_adrs: [adr-2609300107513982, adr-2609221009491186, adr-25]
---

# ADR-2612081302311943: A provider block names its API kind, and every kind is held to the allowlist, the machine layer and the pinned address, sending the key only in its own header

## Context

abcd's API adapter (itd-2609081951381895) speaks one wire protocol, the
OpenAI-compatible chat completions API, and every provider block under
`oracle.api` in the configuration is read as that protocol. The trust rules a
block is held to were written for that one kind:
[adr-2609300107513982](2609300107513982-a-provider-adapter-s-allowlist-alone.md),
which carries forward decisions 1, 3, 4 and 5 of
[adr-2609221009491186](2609221009491186-a-provider-adapter-serves-only-the.md),
makes every provider default-deny by model, with its allowlist alone deciding
which models it serves; keeps the key named, never stored; has the run record
name the provider and both models; and, from ruling AA(b), refuses a
repository's route to a provider whose block names a key, so only the person's
own machine layer spends their paid key. The adapter's own contract
(`internal/adapter/openaiapi/client.go`) adds the wire half: the key travels
only as the `Authorization` header of a request to the pinned base URL, a
redirect is refused unfollowed, and the provider's text is scrubbed of the key
before it reaches an error or a result.

itd-2612081243126597 adds a second wire protocol: Gemini on Vertex AI, reached
with a Vertex API key that an organisation hands out in place of a Gemini API
key. Vertex takes the key in its own `x-goog-api-key` header, answers on its
own endpoint shape and reports usage in its own fields. Its scope decision
(dcn-2612081252049465) puts the new adapter behind a shared seam, so a third
protocol is one package and one registry entry. That raises the question this
record settles: when a block can name its kind, which rules belong to the kind
and which to every block. Left unstated, each new adapter would re-decide where
its key may go, and the trust rules would hold only as far as the adapter
author remembered them.

## Decision

We will let a provider block name its API kind, and hold every kind to the same
trust rules.

1. **A block names its kind.** A provider block under `oracle.api` may carry an
   `api` member naming its wire protocol: `openai` (the OpenAI-compatible chat
   completions API) or `vertex` (Gemini on Vertex AI). A block without the
   member is `openai`, so every block written before this record reads as it
   did. An unknown kind is refused when the configuration is read, naming the
   member and the kinds abcd knows.
2. **The allowlist, the denylist and the layers bind every kind.**
   adr-2609300107513982's decisions 1 to 5, its consequence carried from AA(b)
   and its amendment of 2026-10-02 apply to a block of any kind, unchanged: its
   models list alone admits a model, an `oracle.denylist` entry refuses one from
   any layer, a block naming a key is the machine layer's alone, and the run
   record names the provider, the model asked for and the model the provider
   reports. A kind whose provider does not report a model is refused an answer,
   as the OpenAI-compatible kind is.
3. **The address is pinned for every kind.** A block's `base_url` passes the
   same validation whatever its kind: https, or plain http only to this
   machine; and a kind may narrow it further to the path shapes its protocol
   has. The key is sent only to that address, and a redirect is refused
   unfollowed, so the key never reaches an address the block does not name.
4. **The key goes only in the kind's own header.** Each kind sends the key in
   the one header its protocol defines (`Authorization: Bearer` for `openai`,
   `x-goog-api-key` for `vertex`), never in a query string, a body or another
   header, and the provider's text is scrubbed of every representation of the
   key on every path, through one scrub shared by every kind.
5. **A capability one kind lacks is refused, not emulated.** A block member
   that only one protocol can honour (OpenRouter's provider pins and generation
   readback, stream usage, token log probabilities, keyless model listing) is
   refused on a block of a kind that cannot honour it, naming the member and
   why, rather than accepted and silently ignored.

## Alternatives Considered

- **A separate configuration section per protocol** (`oracle.vertex` beside
  `oracle.api`). Rejected: every rule in adr-2609300107513982 reads
  `oracle.api`, so a second section would need each rule restated for it, and
  a rule restated is a rule that can drift. One block shape with a kind member
  keeps the rules stated once.
- **Infer the kind from the base URL's host.** Rejected: an organisation may
  front Google with its own gateway (dcn-2612081302171306), and a local server
  may speak either protocol, so the host does not determine the protocol; a
  guessed protocol would send the key in a header the server does not expect.
- **Let each adapter state its own trust rules.** Rejected: the allowlist, the
  machine layer and the pinned address are what keep a key and its spending
  under the person's control, and they do not depend on the wire format. Left
  per adapter, they hold only as far as each author carries them.
- **Chosen: one block shape, a kind member, the trust rules bound to every
  kind, and the key's header owned by the kind.** The protocol varies only in
  what the protocol itself fixes: the endpoint shape, the header and the usage
  fields.

## Consequences

- itd-2612081243126597 builds the `vertex` kind on this rule; a third kind is
  one adapter package and one registry entry, and inherits the trust rules
  without restating them.
- The configuration reader refuses an unknown `api` value, an address of
  neither of a kind's path shapes, and a member the kind cannot honour, each
  naming the member, before any call is made.
- A runner route (a model a runner agent such as opencode is pointed at) to a
  provider of a kind other than `openai` is refused, since runners carry their
  own harness configuration and cannot honour this rule's header and address;
  putting the drain's builder and reviewers on Gemini is a separate draft
  (itd-2612081252093459).
- The brief's adapters and configuration chapters state the kind member and the
  per-kind header, and the brief's invariants gain the rule (invariant 29),
  binding abcd as it builds itd-2612081243126597; until that intent ships,
  nothing in the binary reads the member.
- abcd's setup verb for a provider derives the vendor's own address from the
  project and location, or takes a gateway's base URL of the kind's shape in
  their place; either way the address is the person's own choice in their
  machine layer, on the same terms for every kind.
