---
id: dcn-2612090543301300
slug: itd-22-on-the-fourth-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision keying the marks on a host's stable session id"
on_auto: true
---
2026-12-09 — itd-22, on the fourth security review of the plan, a guarded call with no session id carries the host notice every time, and the guard sweeps the notice marks. Where the hook payload carries no session id, or the host's profile decodes none, no once-per-session mark is read or written: the notice rides every answer the guard gives, and no mark is ever shared between sessions under a default key, as the rules loader's dedup ledger keys a session with no id. The marks' seven-day sweep runs from the guard's pre-tool hook too, on a host whose notice is not empty, whenever it finds no mark for the call's session, a call with no session id included, and not only from the session-start and pre-compact shims, so a host with neither reset event still sheds old marks. A sweep that fails never changes the guard's exit code or decision. Grounds: the review found that a payload with no session id would share one mark across every session on the machine, so only the first session ever saw the notice, and that on a host lacking both reset events nothing swept the mark. Reverse: a host that sends a stable session id on every event, and a decision keying its marks on that alone.
