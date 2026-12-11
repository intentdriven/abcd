---
id: dcn-2612112141230557
slug: a-provider-base-url-whose-host-holds-a
date: 2026-12-11
door: two-way
risk: low
reverse: "Drop the isASCII case and its encoder from base.go and the address step's call to it."
on_auto: true
---
2026-12-11 — A provider base URL whose host holds a character outside ASCII is refused in modelapi.ValidateBaseURL, which every block passes, hand-written ones included, and at the setup's address step; the refusal names the host's xn-- form, computed by a small RFC 3492 encoder in modelapi rather than by making golang.org/x/net/idna a direct dependency. Grounds: the security review of 4d5de1c, MEDIUM 1: a Cyrillic o shows the consent line a host the key would not go to; refusing beats showing the xn-- form beside the lookalike, since the person sees the form the call dials and must write it to proceed.
