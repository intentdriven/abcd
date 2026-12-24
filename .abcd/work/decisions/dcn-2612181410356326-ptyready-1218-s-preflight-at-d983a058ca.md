---
id: dcn-2612181410356326
slug: ptyready-1218-s-preflight-at-d983a058ca
date: 2026-12-18
on_auto: true
---
2026-12-18 — ptyready-1218's preflight at d983a058ca failed only on TestAResumeWhoseKeyWentRefusesBeforeItWritesAnything, which reached this account's opencode (iss-2612181328336209, fixed on matrixpath-1218); every other gate and package passed, loop, runner, experiment and surface/cli among them with opencode on PATH. It is re-run with opencode off PATH, extending dcn-2612180722165227's route (written for branches cut before the experiment fix 35f6c1a511, which ptyready already holds) to this matrix failure, since ptyready changes no file under internal/core/matrix, runner or experiment, and the folder taken off PATH, the account's own opencode install folder, holds only opencode. The extension covers this one run and no other branch; a later branch hitting the same test waits for matrixpath-1218 or records its own decision, confirming first that the folder it removes holds only opencode.
