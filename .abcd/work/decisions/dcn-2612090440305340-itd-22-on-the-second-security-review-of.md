---
id: dcn-2612090440305340
slug: itd-22-on-the-second-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision naming a host's single hook entry the carrier"
on_auto: true
---
2026-12-09 — itd-22, on the second security review of the plan, the guard carries the host notice too. On an adopting host, or a supported host with an accepted degradation, the guard's pre-tool hook prints the session notice on its first call in a session, since that hook is a control and so never missing or degraded on a supported host, whereas the session-start hook is a convenience that may itself be the missing or degraded entry. The notice names every manifest entry the host's counterparts leave missing or degraded, read as the parity check reads them, not only those its emitter declares, and an adopting host's line says its controls are not proven. Where an adopting host lacks both hooks, nothing in its session can say so, and its report lists both gaps. Grounds: the review found the notice's only carrier was a convenience entry, and a control whose shim fails its conformance check named nowhere in the session. Reverse: a host that answers every event through one hook entry, and a decision naming that entry the carrier. (Amended 2026-12-09, on the third security review and the ruthless review: the notice's facts come from a table the binary embeds, never from the session's repository; it rides the first answer whether or not that call is refused; and its once-per-session mark lives in the per-session rules state, whose failed write never changes the guard's answer; dcn-2612090508450995.)
