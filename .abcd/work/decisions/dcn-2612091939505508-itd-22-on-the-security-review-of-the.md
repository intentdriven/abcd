---
id: dcn-2612091939505508
slug: itd-22-on-the-security-review-of-the
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the security review of the plan at 7a10517, one allowlist binds every saved conformance report and every host's live-check note, stated once in itd-22's report clause: the harness's name and version, the commit the run read, and each check's id and result, with no home path, email address, account or project field, or token shape; each host draft's note inherits it, and one test step 5 writes, TestParityNoteAllowlist, reads every saved report and every live-check note a host record or a host intent cites against it, so no draft needs a test of its own. Grounds: the review found the rule bound the Antigravity draft alone (dcn-2612090406131297), while the secret scan and the banlist catch token shapes and listed names but not an account name, a project id or a home path, which a harness prints on a signed-in profile. Reverse: a decision naming a further field a note may hold, with the reason it carries no personal or account data.
