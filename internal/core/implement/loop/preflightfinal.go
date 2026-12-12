package loop

// PreflightFinalPrefix begins the final of every refusal that says a lane's
// preflight cannot pass at its landing head, so the lane cannot go on: a lane
// handed back on one is said and asked as a preflight's (laneBackWords in
// handback_lane.go). Every such final, landfix-1209's included (its fix rounds
// spent, or a records commit that did not pass or went to a person), must
// begin with this constant.
const PreflightFinalPrefix = "its preflight failed at "
