---
id: adr-2612261157312670
slug: a-connected-review-may-send-a-change-s
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-30T09:55:07Z
date: 2026-12-26
supersedes: null
superseded_by: null
related_intents: [itd-2612241131523235]
related_rfcs: []
related_adrs: [adr-2609300107513982, adr-2612100728170293]
---

# ADR-2612261157312670: A connected review may send a change's files to a provider with a key

## Context

Ruling DR5 of 2026-09-29 lets a provider that holds a key take only the self-contained agents, four readings whose request contains all their input. The two code reviewers read files, so abcd refuses them such a provider before any call. The rule is written in the brief's [adapters chapter](../../brief/05-internals/02-adapters.md) and its configuration chapter, and enforced in `internal/core/oracle/selfcontained.go`.

A review on a connected model sends the change and the text of each touched file in one plain request. On 26 December 2026 the product thinker ruled that a connected model that another company runs may be handed such material, once the person has switched that on ([dcn-2612261027202216](../../../work/decisions/dcn-2612261027202216-itd-2612241131523235-question-1-the.md)). The person confirmed that record at their own terminal on 30 December 2026, the answer the technical facilitator owed it. An earlier lifting of DR5 ([dcn-2612162157128120](../../../work/decisions/dcn-2612162157128120-itd-2612161234177016-reversal-3-of-4-a.md)) reached only a runner that opens the files itself.

A second rule is met as well. Brief invariant 2 says that an adapter which is missing or misbehaves gives way to the native path, and that abcd never blocks on an absent tool. A connected review is such an adapter. The product thinker ruled on 26 December 2026 that a review the connected model fails to deliver stops the change until the person agrees to another way, where nothing is named to replace it and no spending limit is the cause ([dcn-2612261027243091](../../../work/decisions/dcn-2612261027243091-itd-2612241131523235-question-6-the.md)).

## Decision

We will make two exceptions, each for a lane's code review or security review that the person's own settings give to a connected model.

**Invariant 2.** Such a review does not fall back to the host when the model cannot give it. A review that something outside the change stops before anything is sent waits. One that was sent and brought nothing usable is held, and so is one that cannot be sent because of the change itself. The ruling covers the review the model fails to deliver; where an unsent one waits and where it is held are the facilitator's reading ([dcn-2612261157484685](../../../work/decisions/dcn-2612261157484685-itd-2612241131523235-decided-on-auto-by.md), [dcn-2612280908229848](../../../work/decisions/dcn-2612280908229848-itd-2612241131523235-decided-on-auto-by.md)). A change that a rule keeps from being sent still goes to the host, and every other adapter still gives way to the native path.

**Ruling DR5.** We will let one request carry the change's files to a provider with a key, the provider and the review being named in the person's own settings. All of the following bound it:

- The person's own file names the provider and the review. No repository file, flag or environment variable can.
- A provider on another computer is also one the person has listed as allowed to receive files, under the per-project list of parts and size cap of their own settings (dcn-2610020000000022, dcn-2610020000000023).
- A spending limit that abcd enforces covers the call.
- Detected secrets are blanked, and nothing a rule keeps from being sent goes, a change holding a private key among it.

Every other role that reads files stays refused under DR5.

Vertex is built first and a model on the person's own computer after it ([dcn-2612280908043090](../../../work/decisions/dcn-2612280908043090-itd-2612241131523235-decided-on-auto-by.md)). Each exception binds from the step that first needs it ([dcn-2612280940008445](../../../work/decisions/dcn-2612280940008445-itd-2612241131523235-decided-on-auto-by.md)), and neither takes effect before a step admits a provider outside tests ([dcn-2612280908277730](../../../work/decisions/dcn-2612280908277730-itd-2612241131523235-decided-on-auto-by.md)). The DR5 exception is needed by the step that switches Vertex on, which is built only once this record is accepted and the facilitator has given the answer named above. The exception to invariant 2 is needed by whichever step first admits a provider: the Vertex one, or the later local one where that lands first. The local step relies on that exception alone, since its server takes no key and DR5 does not reach it, so it waits for this record's acceptance and not for that answer.

The second exception touches brief invariant 29, under which every kind of provider is held to the same trust rules, and invariant 33, under which only the person's own layer makes a route spend. No numbered invariant states DR5's limit on what a keyed provider receives, so the change that switches Vertex on adds one that states the rule with this exception. The change that first admits a provider writes the exception to invariant 2 into that invariant.

**Acceptance.** The technical facilitator, on auto, accepted this record on 30 December 2026, after the person had confirmed dcn-2612261027202216 and after it was read against what steps 1 to 6 of the build had made. The `accepted_by` stamp above holds the fixed words abcd writes for any acceptance.

## Alternatives Considered

- **One named review, bounded as above (chosen).** It gives both rulings their effect and leaves the rest of DR5 and of invariant 2 standing.
- **Let the host take over whenever the model cannot review.** Invariant 2 would stand unchanged. Rejected: the product thinker ruled that the change is not taken over unasked.
- **Send files only through a runner that reads them.** It keeps DR5 as it is. Rejected: the ruling asks for a review with no coding tool.
- **Lift DR5 for every role on a plain request.** It would be one rule in place of an exception. Rejected: nobody ruled so, and abcd builds no request for the other roles that contains what they read.

## Consequences

- A person can have a change reviewed by another company's model with nothing else installed.
- A connected model that cannot review stops the change from landing until it can, or until the person acts.
- Private code can leave the computer on a setting of the person's, and cannot be recalled.
- abcd needs an admission for this request of its own, since the one-call path does not consult the DR5 check today.
- The adapters and configuration chapters state the DR5 exception when Vertex is switched on.
