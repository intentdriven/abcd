---
schema_version: 1
id: "iss-2612140939200804"
slug: "make-preflight-passed-drivestop-1213-on"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Have gittest.Env, the environment a test gives the git it starts, add user.useConfigOnly=true as a fifth GIT_CONFIG_KEY entry on its own copy (gitutil.IsolatedEnv is production and stays), so that a fixture with no author fails on every machine and in a single test. What was first proposed here is in place and does not reach those fixtures: implement.TestEnv passes the setting to every gated go test (iss-2612232316506102), but gittest.Env goes through gitutil.IsolatedEnv, which drops the inherited GIT_CONFIG_COUNT, KEY and VALUE entries, so setting the variables of the CI step locally shows nothing either. Seen again 2026-12-30: a branch passed a full run on macOS and the merge queue dropped it an hour later for 13 new tests with no author. A test resting on the made-up author would already fail on the Linux runner unless it runs on macOS alone; a search found none, and nothing was run. Not reached: git started by the code under test, or by a test that builds its environment from gitutil itself. A git first on PATH for the test programs, running the real one with -c user.useConfigOnly=true, reaches those too and is the larger change. A test that needs the guess, as one for iss-2610241212094133 would, turns the setting off itself."
---

make preflight passed drivestop-1213 on macOS while CI's ubuntu suite failed three drive tests, because a fixture clone committed with no author identity: git on macOS makes one up from the account and host name, a Linux runner refuses, so the local gate cannot see a test that relies on an ambient git identity
