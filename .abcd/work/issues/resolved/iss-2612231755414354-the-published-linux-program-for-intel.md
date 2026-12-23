---
schema_version: 1
id: "iss-2612231755414354"
slug: "the-published-linux-program-for-intel"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Set CGO_ENABLED=0 for every target of the build recipe, and have the release guard refuse a program whose build data does not say so."
resolution: "The build recipe sets CGO_ENABLED=0 on its go build line, so all four published programs are built without the C library, and the release guard refuses a program whose build data does not say so. Whoever uses the relay updates abcd, then runs `abcd session blueprint` again and deploys what it writes, because a Dockerfile already written keeps the release it names, and `--release` with an older version (v0.17.0 to v0.19.1) keeps the old program. On Intel Linux an account that only a directory service knows (not in /etc/passwd) is now treated as on ARM Linux: the run stop finds its home through HOME, and choosing a shared stop folder for it is refused as an account that cannot be found. That the relay failed to start follows from the old program file's own header, which names a loader Alpine does not have; no container was started."
impact: fix
resolved_by:
  commit: "9f40a01489"
---

The published Linux program for Intel computers does not start on Alpine, Ubuntu 20.04, Debian 11 or RHEL 8, so the relay that session setup writes, an Alpine image holding that program, does not start either. This follows from the program file's own header, which asks for the system C library's loader and for glibc 2.34 (seen on the v0.19.1 file); no container and none of those systems was started.

The build recipe sets no CGO_ENABLED and the release computer is Linux on Intel, so that one target is a native build with cgo on, while the other three targets are cross-compiled with cgo off. ADR 21 promises a statically linked program. The recipe has been this way since the first commit of the Go rebuild (2026-07-06).
