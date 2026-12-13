---
schema_version: 1
id: "iss-2612112258395242"
slug: "the-refusal-of-a-provider-host-outside"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "connect-1211 review at 2738990"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/modelapi/base.go"
remedy: "Either word the advice as the labels' punycode without mapping, or apply UTS 46 mapping before encoding once a dependency for it is approved; add the RFC 3492 section 7.1 samples to the encoder's test."
---

The refusal of a provider host outside ASCII names its xn-- labels without IDNA mapping, so for a host with an ideographic full stop, fullwidth or decomposed letters the form it advises writing is not the one a resolver would dial; the host is refused either way, but the advice and the comment in base.go overstate it, and the punycode test holds none of RFC 3492 section 7.1's own samples. Found by the connect-1211 review pair at 2738990.
