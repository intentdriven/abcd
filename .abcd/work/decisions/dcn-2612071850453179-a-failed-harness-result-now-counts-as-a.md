---
id: dcn-2612071850453179
slug: a-failed-harness-result-now-counts-as-a
date: 2026-12-07
on_auto: true
---
2026-12-07 — A failed harness result now counts as a lapsed login when its api_error_status, the HTTP status the API answered, is 401. That status is written as a number or a string, and is read from the result event alone with no assistant message before it. The checks on error and api_error naming authentication_failed are kept: the result events abcd has recorded do carry api_error, as the 2.1.318 outage stream shows. The review that asked for this said the result event carries api_error_status, but that field holds a status code, never the word authentication_failed, so the only login signal it can carry is 401. Two things follow. The test that a failed launch names its API status now uses a 404, because a 401 is the login. The login wording in the runner and the drive, in commands/drain.md and in the brief now names both forms. To reverse: drop the claudeAuthStatus check in claudeAuthFailed.
