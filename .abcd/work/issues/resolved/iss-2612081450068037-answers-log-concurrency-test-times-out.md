---
schema_version: 1
id: "iss-2612081450068037"
slug: "answers-log-concurrency-test-times-out"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/answers_test.go"
remedy: "Make the test's lock wait robust under load: a deadline scaled for test load, or a design in which the lock wait cannot time out a correct run; never just a raised sleep."
resolution: "The answers-log concurrency test now waits for the lock until its own deadline, not the verbs' fixed 5 s: the polled lock lets a tight-looping writer re-take it before a sleeping waiter wakes, so one writer could wait out most of the run, and that wait grew past 5 s under load. The verbs keep 5 s, since each appends once."
impact: internal
---

TestAnswersLogKeepsConcurrentAnswersThroughACut failed once in make precheck at a machine load of about 80, with lock contention: could not acquire lock within 5s. It passes otherwise.
