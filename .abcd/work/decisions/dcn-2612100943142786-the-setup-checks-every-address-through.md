---
id: dcn-2612100943142786
slug: the-setup-checks-every-address-through
date: 2026-12-10
door: two-way
risk: low
reverse: "Drop the API field from GuideRequest and the kind lookup in Guide; the front door's refusal of --guide with --api vertex stays."
files: ["internal/core/oracle/connect_guide.go", "internal/core/oracle/connect.go", "internal/surface/cli/ahoy_connect.go"]
on_auto: true
---
2026-12-10 — The setup checks every address through the block's kind (kind.ValidateBase in oracle.checkConnect and in the guide), so connect and the guide apply the check the configuration read applies; the guided path walks the openai kind alone, and a vertex setup is refused both at the front door (--guide with --api vertex, --project or --location) and in oracle.Guide (GuideRequest.API), naming the command that makes one, since its address is derived from typed values and its model is required, which the command takes in one go (spc-2612081304326083 step 5).
