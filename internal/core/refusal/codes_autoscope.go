package refusal

// codes_autoscope.go — what the technical facilitator's auto covers
// (iss-2612111730242945, dcn-2612111730178396): a machine limit an agent moves
// at run time only the safer way, and a committed setting it changes only in
// the stricter direction.

const (
	ImplementLimitPastPerson Code = "implement/limit-past-person"
	ImplementLimitNotMovable Code = "implement/limit-not-movable"
	GuardSettingsPerson      Code = "guard/settings-person"
)

func init() {
	register(Entry{
		Code:    ImplementLimitPastPerson,
		Summary: "the value is past the person's own limit, or not one the limit takes",
		Explanation: "An agent moves a machine limit at run time only the safer way: a ceiling\n" +
			"lower, a floor so it shuts sooner, and back up to the person's own value in\n" +
			"~/.abcd.noindex/config.json, never past it. The value named is past theirs, or not\n" +
			"a value the limit takes; the refusal names the person's value. Only the person\n" +
			"raises their own. Nothing was written.",
		Next:     "abcd implement load limit",
		RaisedBy: []string{"abcd implement load limit"},
	}, Entry{
		Code:    ImplementLimitNotMovable,
		Summary: "the key is a choice, or not a limit abcd moves at run time",
		Explanation: "Only the load gate's limits move at run time: load.preflights, load.race_runs,\n" +
			"load.narrow_runs and the memory floors. A choice (providers, keys, oracle\n" +
			"routes, facilitator.mode, dogfood and trusted roots) is never moved, and the\n" +
			"spending cap is not movable yet. Nothing was written.",
		Next:     "abcd implement load limit",
		RaisedBy: []string{"abcd implement load limit"},
	}, Entry{
		Code:    GuardSettingsPerson,
		Summary: "the committed settings change loosens something, or its direction cannot be told, so it is the person's",
		Explanation: "Under facilitator.mode auto an agent commits a change to .abcd/config.json only\n" +
			"when every change is stricter: a check turned on, a limit lowered. A change\n" +
			"that loosens anything, touches a choice, or whose direction cannot be told\n" +
			"stays the person's, and so does every change while the mode is not auto. The\n" +
			"refusal names each change and why. Leave it to the person, or take the change\n" +
			"out.",
		Next:     NoNext,
		RaisedBy: []string{"abcd guard settings"},
	})
}
