---
id: dcn-2612100943229237
slug: the-connect-tests-of-a-derived-vertex
date: 2026-12-10
door: two-way
risk: low
reverse: "Replace the transport swap with a seam in oracle (a package variable for the derivation) and assert the derived address by a unit test of vertexai.BaseURL alone."
files: ["internal/core/oracle/connect_vertex_test.go", "internal/surface/cli/ahoy_connect_vertex_test.go"]
on_auto: true
---
2026-12-10 — The connect tests of a derived vertex address replace http.DefaultTransport for the test with one that dials a TLS httptest fake whatever host is named and verifies the fake's example.com certificate, so the verification call is made to the derived Google address (its Host header asserted) and the block is written with that address, with no production seam added; the swap follows the precedent of readme_derive_test.go and hook_session_start_update_news_test.go, and neither package runs tests in parallel. The keychain home is not exercised there: no fake keychain is reachable from oracle or cli, so the abcd home stands in, which shares the walkthrough (spc-2612081304326083 step 5).
