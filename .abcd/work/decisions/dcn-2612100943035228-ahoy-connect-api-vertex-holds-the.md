---
id: dcn-2612100943035228
slug: ahoy-connect-api-vertex-holds-the
date: 2026-12-10
door: two-way
risk: low
reverse: "Return vertexai.BaseURL to (string) without checks and move the project and location rules into oracle.connectKind; widen locationRe to the spec's ^[a-z0-9-]{1,63}$ and drop the multi-region refusal."
files: ["internal/adapter/vertexai/client.go", "internal/core/oracle/connect.go"]
on_auto: true
---
2026-12-10 — ahoy connect --api vertex holds the project and location to the strict rules inside vertexai.BaseURL, which now returns an error and checks its own output against ValidateBaseURL, so no caller can derive an address without them: a project id is 6 to 30 lower case letters, digits and '-', a letter first and no '-' last (Google's rule; a project number is refused here though the read admits it, dcn-2612100802400449); a location is a letter first, no '-' last and at most 52 characters, stricter than the spec's ^[a-z0-9-]{1,63}$, because every Vertex location begins with a letter and '<location>-aiplatform' must stay within a DNS label's 63 characters; the multi-region locations us and eu are refused, since Vertex serves them on aiplatform.<loc>.rep.googleapis.com and the regional shape would derive a host that is not a documented endpoint (spc-2612081304326083 step 5).
