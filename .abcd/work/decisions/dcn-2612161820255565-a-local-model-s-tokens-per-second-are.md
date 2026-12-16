---
id: dcn-2612161820255565
slug: a-local-model-s-tokens-per-second-are
date: 2026-12-16
door: two-way
risk: low
reverse: "Add the server's own counts to parseWritten in internal/core/machineload/tokens.go, or have the caller hand over a key, which the security review must see first."
files: ["internal/core/machineload/tokens.go"]
on_auto: true
---
2026-12-16 — A local model's tokens per second are read without a key and from a server's own running counts alone (spc-2612160118357936 step 17). The speed is the growth of the tokens written over the growth of the time spent writing them between two readings, which llama-server tells on its metrics page when that is switched on. abcd sends no key and asks on this machine alone, so a server that wants one is said to. oMLX gives only totals behind its key and one average over everything it has served, rounded, and Ollama and mlx_lm.server tell neither, so on those the metric is not offered, with its reason. Taking the speed from the harness's own transcript instead was set aside: a transcript counts tokens for a step, the model's reading and the tools' time included, which is another figure than the server's speed.
