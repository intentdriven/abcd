package loop

// terminal_disk.go is a drive's wait for free disk space
// (iss-2612231831480238). The load gate admits no test run while the disk is
// below its floor, so a drive that runs a preflight, or pays an agent whose
// work ends in one, while the disk is short loses the landing and counts the
// machine's fault against the lane. A fault of the machine is waited on and
// never counted against a lane, and a full disk is one.

// DiskShort is what a drive's reading of the disk finds short
// (TerminalOptions.Disk). The zero value is room.
type DiskShort struct {
	// Act is each short volume's free space and what is needed there, the
	// words of the act a person may take.
	Act string
	// Need is each short volume and what is needed there alone: a wait's
	// reason, which stays the same from one look to the next.
	Need string
}

// PreflightDiskLow is the error a drive's preflight returns when the preflight
// program failed and the drive's own reading, made before what the run wrote
// was removed, found the disk short. Err is the error the run would otherwise
// have returned, and Short the reading.
type PreflightDiskLow struct {
	Short DiskShort
	Err   error
}

func (e *PreflightDiskLow) Error() string { return e.Err.Error() }

func (e *PreflightDiskLow) Unwrap() error { return e.Err }
