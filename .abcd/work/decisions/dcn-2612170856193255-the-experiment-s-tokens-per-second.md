---
id: dcn-2612170856193255
slug: the-experiment-s-tokens-per-second
date: 2026-12-17
on_auto: true
---
2026-12-17 — The experiment's tokens-per-second figure is read from oMLX itself rather than declared unavailable. Verified on 17 Dec against oMLX 0.8.6rc2 on this machine: GET /metrics answers 404 (that is llama-server's page), while GET /api/status, which takes the server's API key, carries total_completion_tokens and avg_generation_tps, computed in server_metrics.py as completion tokens over generation seconds. abcd recovers the generation seconds as tokens over that average and takes the growth between two readings, so the figure is the speed now, not since start; the average is rounded to one decimal, so a reading over a short window late in a long uptime may be off by about a tenth. The key abcd already holds for the route is sent to the loopback address alone. Where the page is missing or refuses, the row says not available, naming oMLX and what would fix it, never llama-server. Grounds: the product thinker asked for the claim to be verified, and the code comment saying oMLX gives no reading of now was wrong. Reverse if oMLX withdraws the fields.
