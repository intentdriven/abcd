---
schema_version: 1
id: "iss-2611301120141268"
slug: "an-approval-prompt-waited-55-minutes-for"
severity: "major"
category: "bug"
source: "agent-observation"
found_during: "away run 2026-11-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_permission_request.go"
remedy: "Ship the away refusal in the next release, then test it against a safety-check prompt under bypassed permissions; if the host does not call the PermissionRequest hook for that prompt, have the guard, while the person is away, refuse the command shapes that trip the host's removal check and tell the agent how to rewrite them."
deferred_after: v0.17.1
deferral_reason: "The remedy's first step is to ship the away refusal of the host's approval prompt in a release, and this cut is that release: the refusal (merged in b6b3849bc) and the prompt record (merged in bd593fde4) reached the main branch after v0.17.1 and ship in it. The test the remedy names next, a safety-check prompt under bypassed permissions met by the refusing hook, has not run: it needs the released hook, or the person's own dogfood-roots opt-in, which no agent may write. It can run once this release is installed, and the guard's fallback the remedy names waits on its result."
---

An approval prompt waited 55 minutes for the person on 2026-11-30 while the away mode held, the same failure iss-2611290852012305 fixed on main. A design sub-agent's shell command (an in-place sed edit and a heredoc Python script in the design lab) was asked at 10:23:28Z; the host held it for its own safety check (reason code safetyCheck, circuit breaker dangerousRemoval) even though the session runs with permissions bypassed, and the person approved it by hand at 11:18:28Z. abcd's PermissionRequest hook did not refuse it, and the waiting list records nothing for it, because the plugin's hooks run the installed release, v0.17.1 of 2026-11-24, and the away refusal and the prompt record reached main on 2026-11-29 through #1885 (b6b3849bc) and #1891 (bd593fde4) with no release since; no dogfood-roots line points the hooks at main. Two things are unproven: whether the host calls the PermissionRequest hook at all for a safety-check prompt in bypass mode, and whether the main-branch hook, which matches the shell tool only, would then refuse it.

## Deferral 2026-12-01

Deferred past v0.17.1: The remedy's first step is to ship the away refusal of the host's approval prompt in a release, and this cut is that release: the refusal (merged in b6b3849bc) and the prompt record (merged in bd593fde4) reached the main branch after v0.17.1 and ship in it. The test the remedy names next, a safety-check prompt under bypassed permissions met by the refusing hook, has not run: it needs the released hook, or the person's own dogfood-roots opt-in, which no agent may write. It can run once this release is installed, and the guard's fallback the remedy names waits on its result.
