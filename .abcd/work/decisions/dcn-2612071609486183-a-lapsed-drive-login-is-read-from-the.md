---
id: dcn-2612071609486183
slug: a-lapsed-drive-login-is-read-from-the
date: 2026-12-07
on_auto: true
---
2026-12-07 — A lapsed drive login is read from the claude stream's authentication_failed alone (an assistant message or a failed result naming it), not from a 401 API status: the observed lapse of 7 Dec named no status, and a 401 is read across runners as the account's side with tests that hold it so (iss-2612071552382466). Reverse by adding the 401 status to claudeAuthFailed in internal/core/runner/claude.go.
