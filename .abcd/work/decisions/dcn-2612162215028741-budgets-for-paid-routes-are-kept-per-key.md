---
id: dcn-2612162215028741
slug: budgets-for-paid-routes-are-kept-per-key
date: 2026-12-16
on_auto: true
---
2026-12-16 — Budgets for paid routes are kept per key, the source of the money, not per route: two routes on one key share its caps. Three refinements after a state-of-the-art check on 16 Dec (OpenRouter per-key limits with a daily, weekly, monthly or no reset; LiteLLM per-key max_budget with budget_duration and per-provider budgets; Google Cloud spend caps per project and service, which can pause Vertex): (1) beside the day, week and month caps a key may carry a total cap that never resets, as a prepaid allowance; (2) each cap is set in the currency that key is billed in and names it, never converted by abcd; (3) where the provider reports a key's own limit and what remains (OpenRouter's key endpoint), abcd reads it before a launch and takes the lower of that and its own count, narrowing the second-machine residual; the provider's own cap stays the outer fence. Refines adr-2611011231015519 for itd-2611011230226453.
