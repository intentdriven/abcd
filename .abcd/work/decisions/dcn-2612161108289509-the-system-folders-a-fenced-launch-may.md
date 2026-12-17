---
id: dcn-2612161108289509
slug: the-system-folders-a-fenced-launch-may
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change systemReads in internal/core/fence and the sandbox spec's Reads with it."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md", "internal/core/fence/names.go"]
on_auto: true
---
2026-12-16 — The system folders a fenced launch may read are given by the names that tools open, and no longer whole, in three places (itd-2610161621364075). It refines rule 1 of dcn-2612160516266552. On macOS: (1) of `/private/etc`, `gitconfig`, `gitattributes`, `ssl/cert.pem`, `ssl/openssl.cnf`, `localtime`, `hosts`, `resolv.conf`, `services`, `protocols`, `profile`, `bashrc`, `zshenv`, `zprofile`, `zshrc`, `paths` and `paths.d`; (2) of `/private/var/db`, `timezone` and `xcode_select_link`; (3) of the package prefix's `etc`, `gitconfig`, `gitattributes`, `openssl@3/openssl.cnf`, `openssl@3/cert.pem` and `ca-certificates/cert.pem`. The links `/etc` and `/var` are named as links: each lets a program follow it, and gives nothing behind it. Grounds: given whole, `/private/var/db` holds the log store, the device management profiles and the network leases, `/private/etc` the settings of services, and the prefix's `etc` the passwords and keys of services a person runs from it. Seen with srt 0.0.79 on macOS with these names alone: a Go module with cgo was built, vetted and tested, also under the race detector, and fetched; git committed, and so did Apple's; Node, Python, `make`, `openssl`, `curl`, and login shells of bash and zsh ran; six files beside the named ones could not be read, and none of the folders could be listed. Without `/var` the cgo test failed and programs fell back to UTC. `gitattributes`, `hosts`, `resolv.conf`, `protocols`, `bashrc`, `zshenv` and `xcode_select_link` are named from what the tools' own sources and manuals say, since no run asked for them. Step 7 of the spec proves in its fenced lane that the names are enough, and a name a tool turns out to need is added there, one by one and never as its folder.
