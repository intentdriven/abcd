---
id: dcn-2612241039083648
slug: the-generated-asking-rules-leave-the
date: 2026-12-24
door: two-way
risk: low
reverse: "Put the generated block back in commands/intent.md and point cmd/asking-sync at it."
files: ["commands/intent.md", "cmd/asking-sync/main.go", "cmd/asking-sync/main_test.go", "commands/reflect.md", "commands/embark.md", "commands/ahoy.md", "agents/reflection-composer.md", "agents/planning-interviewer.md", "cmd/command-facts-sync/main_test.go", "internal/surface/cli/rules_grill_domain_test.go", ".abcd/development/brief/05-internals/03-configuration.md", ".abcd/development/brief/05-internals/04-universal-patterns.md"]
on_auto: true
---
2026-12-24 — The generated asking rules leave the intent command page for a topic of their own, printed by abcd explain, and the page and the planning interview's topic name it as what to read before the first question; this keeps the purpose of criterion A7 of itd-2610030810350727, one place the limits are written, and changes where its page half is met, from the intent page to that topic. The same generator and test hold the block to that place, and the pages, the agents and the brief chapters that point at the block or its section (criterion ac-11 of the same intent for the interviews) name the topic and the command that prints it instead, with the test that binds them. Grounds: the block is 8,884 of the page's 118,272 bytes, a page over about 20,000 bytes comes back from a compaction cut short, and the block is needed only by a session that is about to ask. The guard hook goes on checking every question whether or not the topic was read. Decided by the technical facilitator on auto.
