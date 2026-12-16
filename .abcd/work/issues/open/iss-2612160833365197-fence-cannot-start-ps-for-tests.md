---
schema_version: 1
id: "iss-2612160833365197"
slug: "fence-cannot-start-ps-for-tests"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Before step 17, read processes on macOS through the kernel's kern.proc sysctl instead of /bin/ps in gitutil's sweep and in the helpers of the three tests, with golang.org/x/sys/unix's SysctlKinfoProcSlice for kern.proc.all and SysctlKinfoProc for kern.proc.pid, tried from Go inside the fence first (the module is only an indirect dependency today). Then do the same for the other code and tests that start ps and need no more than a process's id, parent, state, owner and start time. A reader that needs a command line, lateChildAlive and the load gate's ReadArgs among them, checks other facts instead, such as the start time, or is named as having no source inside the fence; a test helper that cannot read fails its test. A test whose state no call inside the fence can read counts as not run and is named, and question (g) goes back to the product thinker. No test of a lane ever runs outside the fence."
---

On macOS /bin/ps cannot start inside the fence, since it is a setuid program, and srt 0.0.83 has no setting for it. With local ports opened, five of 436 tests in three packages failed. Three read a process's state through ps: TestADescendantThatIgnoresTheStopIsNotLeftFrozen and TestAStopOfAGitThatHasAlreadyExitedIsHarmless in internal/gitutil, and TestSignalLedStopsAndContinuesEveryTrackedGroup in internal/procgroup. The fourth, TestTheSweepStopsASurvivorBeforeKillingIt, fails in shipped code: gitutil's sweep reads the process table through ps (readProcTableBy in internal/gitutil/bounded_unix.go) and gives up without it, so a git that abcd cancels inside the fence can leave its children running. The fifth failed because the probe set GIT_CONFIG_GLOBAL.

Counting failures misses a reader that goes blind. TestAStoppedCommitLeavesNoChildGitStartsAfterTheSnapshot in internal/gitutil was counted as passing, but its helper lateChildAlive asks /bin/ps for a command line and takes a ps that cannot start as a process that is gone, so its check that the late child was stopped cannot fail inside the fence.

The preflight a drive runs inside the fence (step 17) cannot pass until this is mended. No other package was tried.

A way that works was found, under srt 0.0.79 and 0.0.83 and the same as unfenced (lab-261216075545-ba88380, P22). A small C program read its children with the kern.proc.pid sysctl: 4 for a stopped child, 2 for a running or a sleeping one, 5 for a zombie, and an empty answer for one already reaped. kern.proc.all gave the whole process table, with the parent and the start time the sweep needs, and the owner. proc_pidinfo gave the same values, but says a zombie does not exist unless its argument is 1. ps tells a sleeping process from a running one and these calls do not, so a test that waits for S has to wait for 2; waiting for not stopped would pass for a process that had died. No Go code was changed or tried.

No program name and no command line was read. The list of kernel values srt allows, read in both versions, does not name the call that gives a command line (kern.procargs2); asking for one was not tried. The load gate's ReadArgs in internal/core/machineload/read_darwin.go asks ps for each go process's arguments, so it needs another answer than this one; the gate's read of the table also takes each process's name and processor time, which were not read either.

The table holds every process on the computer, so a fenced launch on macOS can see what else is running there: each process's owner, parent, state and start time were read, and the kernel's record has a short program name too. abcd's sweep would then rest on that allowance of srt's, which the spec lists as a limit. Nothing is built yet.
