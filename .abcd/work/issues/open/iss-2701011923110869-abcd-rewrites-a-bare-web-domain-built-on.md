---
schema_version: 1
id: "iss-2701011923110869"
slug: "abcd-rewrites-a-bare-web-domain-built-on"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "record writing, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/scanner/identity.go"
remedy: "Spare the owner name where it is the first label of a dotted host written without a scheme, local and device host names apart, since the name is already public on the forge; test a bare domain, a bare domain with a path, a local host name and the name standing alone."
---

abcd rewrites a bare web domain built on the repository owner name as a user name

The scanner takes the owner of the GitHub remote as a user name and spares it in two places: inside an address that opens with a scheme (http, https, ftp, ssh or git@) and as the owner half of an owner/repo slug. A domain written without a scheme whose first label is that name, as the public web address of an organisation may be, is neither. `abcd decide` then writes `[redacted-user]` into the record in place of the label. The core discards the count of what it changed, so the verb gives no notice, and it has no dry run. Capture and the other writers that use the same scanner meet the same rule. Found by reading `internal/adapter/scanner/identity.go` and `internal/core/decisions/record.go`.
