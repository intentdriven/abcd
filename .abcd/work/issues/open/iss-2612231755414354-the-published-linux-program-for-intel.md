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
---

The published Linux program for Intel computers does not start on Alpine, Ubuntu 20.04, Debian 11 or RHEL 8, so the relay that session setup writes, an Alpine image holding that program, does not start either. This follows from the program file's own header, which asks for the system C library's loader and for glibc 2.34 (seen on the v0.19.1 file); no container and none of those systems was started.

The build recipe sets no CGO_ENABLED and the release computer is Linux on Intel, so that one target is a native build with cgo on, while the other three targets are cross-compiled with cgo off. ADR 21 promises a statically linked program. The recipe has been this way since the first commit of the Go rebuild (2026-07-06).
