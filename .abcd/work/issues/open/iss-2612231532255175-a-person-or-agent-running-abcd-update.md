---
schema_version: 1
id: "iss-2612231532255175"
slug: "a-person-or-agent-running-abcd-update"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/update/catalogue.go"
remedy: "Give each of these two reads a limit of 30 seconds, over the client that makes it today, and keep five minutes for the binary. Beware: a new client without the forge's file hosts, which `allowAssetHosts` adds to `u.dl`, would refuse the redirect of `checksums.txt` and hold every release. Correct the comments and the `--check` help that speak of one fetch. Test, seen failing first: a local server that accepts the catalogue request and never answers gives the unreadable-catalogue hold within the limit. A second test redirects `checksums.txt` to another allowed host and still reads it."
---

A person or agent running `abcd update --check` over a connection that opens and then goes quiet can wait about five minutes for the answer, and a host that stops commands sooner shows a timeout instead of abcd's reason. Since v0.19.1, when a newer release is out or a plugin copy is behind, `catalogueHold` also reads the plugin catalogue and then `checksums.txt`, each under the five-minute limit made for the binary's download (`fetchTimeout`). The one earlier request is held to 15 seconds. A longer wait, up to about ten minutes, needs two stalls in one run. Nothing is installed or lost. Calculated from the limits and read in the code; no network call or test was made.

Added 24 December 2026: The build proof's small answers are read under the same five minutes: the tag, the attestation list and the trust root (`internal/core/update/provenance.go`). `--check` does not read them, but a plain `abcd update` does, also on a copy that is already current. An installed tool's proof is read the same way (`internal/core/tools/attest.go`). 30 seconds fits these reads too: by the code's comment a bundle is about 12 KiB. Keep each read's own hosts, and five minutes for binaries and archives.
