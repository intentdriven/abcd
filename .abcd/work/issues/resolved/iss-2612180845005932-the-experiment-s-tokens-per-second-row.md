---
schema_version: 1
id: "iss-2612180845005932"
slug: "the-experiment-s-tokens-per-second-row"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "screen rulings lane, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/tokens.go"
remedy: "Read oMLX's status page with the key the local route already holds, sent to the loopback address alone; take tokens and generation seconds from total_completion_tokens and avg_generation_tps and use the growth between two readings; where the page is missing or refuses, say not available naming oMLX and what would fix it, never llama-server; keep the llama-server reading for servers that offer it"
resolution: "the experiment's speed row reads oMLX's status page with the route's key on this machine alone"
impact: fix
resolved_by:
  commit: "17d758b68a0dc359c92ea096f864076dad9d79c7"
---

The experiment's tokens-per-second row asks a local model server for llama-server's metrics page, so on the person's oMLX server it always reads not available and names llama-server, against the ruling dcn-2612170856193255 that the figure is read from oMLX itself.
