---
id: prn-a-page-carries-procedure
claim_type: criterion
reference: "every command page an agent loads"
comparison: "The command pages as they stood on 2026-12-18: 45 pages, 1.90 MB, about a quarter procedure by a rough sort of the six largest."
evidence: [dcn-2612181357376227]
---
# A page carries procedure; the binary carries behaviour; the record carries reasons

**The rule.** A command page holds what an agent does, never does, asks and
relays when it uses the verb, and nothing else. It ends with two kinds of
pointer: the `abcd explain` paths and `--help` an agent reads when it needs
what the binary does (its flags, exit codes, refusals and edge cases), and the
decisions or ADRs an agent reads when it needs why a rule is as it is. An agent
that needs neither stops reading at the procedure; one that does follows the
pointer.

**Why.** Every invocation loads the page whole, so everything on it is paid
for every time. On 2026-12-18 the 45 pages held 1.90 MB, growing by about 3
percent in four days, and a rough sort of the six largest found about a
quarter procedure, a quarter the binary's behaviour and half reasons and
history. Behaviour already has its home in the binary and reasons in the
record ([every claim has one home](every-claim-has-one-home.md)); copied onto
a page they cost tokens on every call and drift from their home. A page built
in this shape never needs pruning, because what it holds is exactly what every
reader needs.

**Bounds.**

- A reason stays on the page as one clause when it changes what the agent
  does at an edge, as [guidance carries its evidence and its
  purpose](guidance-carries-its-evidence-and-its-purpose.md) asks; its history
  goes behind the pointer.
- Every pointer resolves: an `abcd explain` path the binary answers, a record
  id the record holds.
- Procedure grows as a verb gains cases, so each page, and each sub-verb page,
  has a byte budget the docs check holds; crossing it means a sub-verb split
  or behaviour moved into the binary, never a page let grow.

**Promotion.** Unenforced today (principle rung). Promotes to a discipline
when the docs check holds the budget, the closing pointers and their
resolution (itd-2612181357425636).

**Where it was ruled.** The product thinker adopted it on 2026-12-18
(dcn-2612181357376227), with the closing pointers as the page's shape.
