package refusal

// codes_drain.go — the code of a drive start that finds its checkout held by a
// drive paused by job control in another window (iss-2612080850202953).

// DrainDrivePaused is a drive's start refused because another drive holds the
// checkout's lock and that drive's process is stopped by job control: someone
// else holds what the call needs, so it leaves with exit 3. Nothing was started
// or reserved.
const DrainDrivePaused Code = "drain/drive-paused"

func init() {
	register(Entry{
		Code:    DrainDrivePaused,
		Summary: "a drive paused in another window holds this checkout; resume or stop it there",
		Explanation: "One drive runs per checkout, and the one that holds this checkout was paused\n" +
			"with Ctrl-Z in another window: its process is stopped, so it neither works nor\n" +
			"lets go. The refusal names its pid. In that window, fg resumes it and Ctrl-C\n" +
			"then stops it. Nothing was started or reserved here.",
		Next:     NoNext,
		RaisedBy: []string{"abcd drain"},
	})
}
