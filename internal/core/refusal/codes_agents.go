package refusal

// codes_agents.go — the codes of `abcd agents held`, the detection half of
// iss-2612011407194598 (dcn-2612141233545122).

const (
	AgentsHeldNoSession    Code = "agents/held-no-session"
	AgentsHeldBelowFloor   Code = "agents/held-below-floor"
	AgentsHeldPollTooShort Code = "agents/held-poll-too-short"
	AgentsHeldUnreadable   Code = "agents/held-unreadable"
	AgentsHeldWatchStopped Code = "agents/held-watch-stopped"
)

// agentsHeld is the one command that raises these codes.
var agentsHeld = []string{"abcd agents held"}

func init() {
	register(
		Entry{
			Code:    AgentsHeldNoSession,
			Summary: "no session folder was named, and abcd cannot tell which host session this is from inside it",
			Explanation: "Only the host's hooks are handed a session's transcript path; a command run in\n" +
				"the session is not, so abcd reads none rather than guess. Pass --session-dir with\n" +
				"the session's transcript path less its .jsonl: the folder holding subagents/.",
			Next:     "abcd agents held --session-dir <dir>",
			RaisedBy: agentsHeld,
		},
		Entry{
			Code:    AgentsHeldBelowFloor,
			Summary: "the threshold is under the floor, so a call still running could be reported as held",
			Explanation: "The host runs a foreground shell call for up to ten minutes by default before it\n" +
				"writes the result, so --after is at least eleven minutes: the limit and a minute\n" +
				"to write the result. A machine that raises the host's limit raises --after to\n" +
				"match. Nothing was read.",
			Next:     "abcd agents held --session-dir <dir> --after 12m",
			RaisedBy: agentsHeld,
		},
		Entry{
			Code:    AgentsHeldPollTooShort,
			Summary: "the wait between two reads of the watch is under its floor",
			Explanation: "--poll is at least thirty seconds: a hold is a call waiting more than eleven\n" +
				"minutes, so a shorter wait finds it no sooner and reads every transcript more\n" +
				"often. Nothing was read.",
			Next:     "abcd agents held --session-dir <dir> --watch",
			RaisedBy: agentsHeld,
		},
		Entry{
			Code:    AgentsHeldUnreadable,
			Summary: "the session folder, or its subagents folder, could not be read",
			Explanation: "The folder named is absent or not a folder, or its subagents folder is a link,\n" +
				"which is never followed, or could not be listed. A watch stops on it rather\n" +
				"than wait on a folder it cannot read. Check the path and pass it again.",
			Next:     NoNext,
			RaisedBy: agentsHeld,
		},
		Entry{
			Code:    AgentsHeldWatchStopped,
			Summary: "the watch was stopped before any call was held",
			Explanation: "The wait between two reads ended early, as it does when the command is\n" +
				"cancelled. Nothing was held when it stopped; start the watch again to go on.",
			Next:     "abcd agents held --session-dir <dir> --watch",
			RaisedBy: agentsHeld,
		},
	)
}
