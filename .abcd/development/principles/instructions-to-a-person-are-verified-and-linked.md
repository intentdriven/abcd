# Instructions to a person are verified and linked

**The first question.** Before an agent gives a person any step, it first asks whether a session could carry that step out itself. If one could, and a ruling already permits it, the agent simply does it and the person is given nothing to do. If all that is missing is the person's approval, the agent gets everything ready, asks a single yes-or-no question that shows precisely what will happen, and acts once they agree. Only the person's own agreement counts, never one relayed by another agent. It covers just what they saw, and lapses when the act, or the thing it touches, changes. Two kinds of step remain instructions, and each says which kind it is. Some are beyond any session, such as a sign-in, spending money or using a terminal that the guard reserves for the person. Others a session might manage, but a recorded ruling, a command's page or a brief invariant leaves them to the person themselves. Among those are the settings on their machine, the file of project settings, the choice of facilitator, the lists of dogfood and trusted roots, and the reviewed mark on a decision. Raising the question permits nothing, so without a ruling that allows the act the agent asks (iss-2612251255387489).

**The rule.** When an agent tells the product thinker or the technical
facilitator to do something outside the repository (change a forge setting,
create a key, register an app, publish an advisory, start a hosted session),
it first checks the current state of that service against its own
documentation, then gives a direct link to the page where the person makes
the change. Two parts, both required:

- **Verified now.** Menu paths, page names, URLs and defaults move. An
  instruction written from memory describes the service as it was when the
  agent learned it, so the agent searches or reads the service's own
  documentation in the same session, before the instruction is given, and
  reads the live state it can reach itself (the repository's current
  rulesets, the advisory's state) so the instruction starts from what is
  there.
- **Linked.** Each step that happens on a website names the exact page as a
  full URL, filled in for this repository or organisation (for example
  `https://github.com/<owner>/<repo>/settings/rules`, not "go to Settings,
  then Rules"). A menu path may follow the link as a fallback, never replace
  it.

A link the agent could not confirm is marked as unconfirmed, beside the page
or document that names it, so the person knows which link may have moved.

**Why.** The person reads these instructions away from the session, often in a
hurry and between other work, and acts on them alone. A menu path from memory
costs them a search the agent could have done, and a stale one sends them to a
page that no longer exists. On 2026-10-17 the product thinker, given a list of
web-only steps before a week away, asked for the URLs and ruled that every
such instruction checks its facts first and links to the place the change is
made.

**Bounds.**

- Applies to instructions a person carries out. Explaining what a setting
  does, without asking anyone to change it, needs neither part.
- A link never carries a secret, a token, or a pre-filled credential.
- Composes with [prefer-sota](prefer-sota.md) (check outside practice
  against primary sources) and
  [guidance-carries-its-evidence-and-its-purpose](guidance-carries-its-evidence-and-its-purpose.md).
