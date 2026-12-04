package proc

// The Job Object of remote-hands ends every descendant when remote-hands exits, and job_stop kills
// the process tree, so Windows records no groups.
const supportsGroups = false

func killGroup(int, group) {}

func groupAlive(int, bool) bool { return false }

// elevatedKill is not used on Windows, where commands are not started through sudo.
func elevatedKill(*Elevation, int) error { return nil }
