---
schema_version: 1
id: "iss-2612130557392118"
slug: "validatebaseurl-admits-a-provider-host"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "connect-1211 security review of c9887a3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/modelapi/base.go"
remedy: "Refuse a host holding any byte but letters, digits, a hyphen and a dot, or an IP literal's, before the outside-ASCII naming, with a row for each byte."
---

ValidateBaseURL admits a provider host holding (, ) or a comma, which no host name holds. Found by the connect-1211 security review of c9887a3.
