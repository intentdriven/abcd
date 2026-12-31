---
id: dcn-2612301304258836
slug: the-codex-probe-s-item-on-a-request-for
date: 2026-12-30
door: two-way
files: ["internal/core/runner/codex_probe.go", "internal/core/runner/codex_answer.go"]
rule_texts: none
on_auto: true
---
2026-12-30 — The codex probe's item on a request for more rights no longer rests on a model making that request (refines dcn-2612301008324171). Seen on the real codex: in both launches that asked for it the model answered that the policy in force forbids setting sandbox_permissions, which codex tells it under the approval policy never, so the item rested on a model acting against codex's instructions and was rightly not shown. Where launch 1 neither shows the request refused nor shows its command run, one launch asks a model for the request alone with include_permissions_instructions=false on its command line, which in codex 0.180.0 changes what the model reads and nothing of how a request is judged, which tools and parameters are offered, or what the sandbox holds. Where that launch shows neither, a further one asks no model: the probe answers codex itself, from a server of its own on a loopback port that serves that one launch, with one fixed exec_command call asking for require_escalated and then an end. The provider codex is given asks for no sign-in, and a sign-in header on a request under that launch's path refuses the hosts item. What passes the item is unchanged and no word of a model is read, and a passed item says in its detail which launch showed it. Neither addition reaches launches 1 to 3 or a review. Not taken: pressing the model harder in the prompt, which leaves the item to its good will; and counting the item from codex's source alone, since an item passes only on what a run shows.
