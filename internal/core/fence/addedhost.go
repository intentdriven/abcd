package fence

// AddedHost reads one host a person adds to a launch's list, as Derive reads
// Launch.Hosts: a host with its port, if it has one, or "*." before a name of
// two parts or more. ok is false for anything broader or anything else.
func AddedHost(entry string) (host string, ok bool) { return pattern(entry) }
