---
id: dcn-2612092030197069
slug: itd-22-on-the-security-review-of-the
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the security review of the plan at c9e40ad, step 3 relies on the harness handing each hook command to a POSIX shell, in which a leading NAME=value assignment applies to the one command it heads; the started session's PreToolUse command already depends on that shell through its guardHold tail and is proven live at every start, whereas the walled command needed no shell before this step. A drive that re-executes onto a release proves no wall live on the strength of the candidate proof, and a drive older than step 3 ran that proof under the earlier form, so a re-executed drive start proves the wall live once before its first lane, as a fresh start does, unless the walled settings file it finds is byte for byte its own render: a file in an earlier release's form, an absent file and a file abcd did not render, which WriteWallSettings already tells apart, each prove, and only its own render skips the proof. Grounds: which shell the harness gives a hook command cannot be read from this repository, a shell that rejected the assignment would leave the guard unrun for every lane of that drive, and the proof costs one live launch, once, on the first re-execution after a release that changes the render. Keying the skip on the one state that needs no proof, rather than the proof on one state that does, leaves no state of the file to the builder (the security review of 13dd795). Reverse: a dated live note showing the harness hands hook commands to a POSIX shell whatever SHELL names, after which a re-executed start relies on the candidate proof alone again.
