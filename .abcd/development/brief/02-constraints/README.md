# Constraints — Hard Locked Decisions

This chapter holds the non-negotiable starting conditions any agent works inside:
where abcd runs and how it ships, what it depends on, the invariants it must hold,
and its naming convention. Agents design architecture inside these rails, not
around them.

| # | File | Role |
|---|---|---|
| 1 | [`01-platform.md`](01-platform.md) | Locked decisions about where abcd runs and how it ships |
| 2 | [`02-dependencies.md`](02-dependencies.md) | The no-required-external-tools stance: abcd ships as a single Go binary |
| 3 | [`03-invariants.md`](03-invariants.md) | The canonical register of the project's invariants, the properties the system preserves however it is built |
| 4 | [`04-naming.md`](04-naming.md) | The maritime naming convention for commands and abcd-owned directories |

For the chapters around this one, see the [brief index](../README.md).
