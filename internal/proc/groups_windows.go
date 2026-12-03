package proc

// The Job Object of remote-hands ends every descendant when remote-hands exits, and job_stop kills
// the process tree, so Windows records no groups.
const supportsGroups = false

func killGroup(int, bool) {}

func groupAlive(int, bool) bool { return false }
